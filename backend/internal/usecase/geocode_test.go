package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform"
)

// fakeGeocoder — управляемый Nominatim.
type fakeGeocoder struct {
	results       []domain.GeocodeResult
	err           error
	calls         int
	lastQ         string
	reverseResult domain.GeocodeResult
	reverseErr    error
	reverseCalls  int
}

func (f *fakeGeocoder) Geocode(_ context.Context, query string) ([]domain.GeocodeResult, error) {
	f.calls++
	f.lastQ = query
	if f.err != nil {
		return nil, f.err
	}
	return f.results, nil
}

func (f *fakeGeocoder) Reverse(_ context.Context, _ domain.Coordinates) (domain.GeocodeResult, error) {
	f.reverseCalls++
	if f.reverseErr != nil {
		return domain.GeocodeResult{}, f.reverseErr
	}
	return f.reverseResult, nil
}

func TestNormalizeGeocodeQuery(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"сокращения с точками", "Комсомольская 39, г. Смолевичи", "Комсомольская 39, Смолевичи"},
		{"полные служебные слова", "г. Смолевичи, ул. Комсомольская, д. 39", "Смолевичи, Комсомольская, 39"},
		{"р-н и обл.", "ул. Ленина 1, Смолевичский р-н, Минская обл.", "Ленина 1, Смолевичский Минская"},
		{"регистр и лишние пробелы", "  УЛ.   Комсомольская   39  ", "Комсомольская 39"},
		{"уже нормальный не портится", "Борисов, Комсомольская 39", "Борисов, Комсомольская 39"},
		{"одно слово", "Борисов", "Борисов"},
		{"только служебные слова → исходный", "ул. г. д.", "ул. г. д."},
		{"пусто", "   ", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := NormalizeGeocodeQuery(tc.input); got != tc.want {
				t.Fatalf("NormalizeGeocodeQuery(%q) = %q, ожидается %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestGeocodeSearchValid(t *testing.T) {
	geocoder := &fakeGeocoder{results: []domain.GeocodeResult{
		{DisplayName: "Борисов", Lat: 54.2279, Lon: 28.5050},
	}}
	uc := NewGeocodeUsecase(geocoder)

	results, err := uc.Search(context.Background(), "г. Борисов, ул. Центральная")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("results=%d", len(results))
	}
	// К геокодеру уходит нормализованная форма (D-033, TASK-150).
	if geocoder.lastQ != "Борисов, Центральная" {
		t.Fatalf("запрос передан как %q, ожидается нормализованный", geocoder.lastQ)
	}
}

func TestGeocodeSearchTrimmed(t *testing.T) {
	geocoder := &fakeGeocoder{}
	uc := NewGeocodeUsecase(geocoder)

	if _, err := uc.Search(context.Background(), "  Борисов  "); err != nil {
		t.Fatalf("Search: %v", err)
	}
	if geocoder.lastQ != "Борисов" {
		t.Fatalf("пробелы не обрезаны: %q", geocoder.lastQ)
	}

	// Только пробелы → ошибка валидации до внешнего вызова.
	_, err := uc.Search(context.Background(), "   ")
	var validationErr *domain.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("ожидался *domain.ValidationError, получено %v", err)
	}
}

func TestGeocodeSearchLengthValidation(t *testing.T) {
	geocoder := &fakeGeocoder{}
	uc := NewGeocodeUsecase(geocoder)

	for _, q := range []string{"", "аб", strings.Repeat("а", 201)} {
		_, err := uc.Search(context.Background(), q)
		var validationErr *domain.ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("q=%q: ожидался *domain.ValidationError, получено %v", q, err)
		}
		if _, ok := validationErr.Fields["q"]; !ok {
			t.Fatalf("details без ключа q: %v", validationErr.Fields)
		}
	}
	if geocoder.calls != 0 {
		t.Fatalf("геокодер вызван %d раз — валидация должна отсекать до внешнего вызова", geocoder.calls)
	}
}

func TestGeocodeSearchPropagatesExternalError(t *testing.T) {
	geocoder := &fakeGeocoder{err: &platform.UnavailableError{Service: "nominatim"}}
	uc := NewGeocodeUsecase(geocoder)

	_, err := uc.Search(context.Background(), "Борисов")
	var unavailable *platform.UnavailableError
	if !errors.As(err, &unavailable) || unavailable.Service != "nominatim" {
		t.Fatalf("ожидался *platform.UnavailableError{nominatim}, получено %v", err)
	}
}

func TestGeocodeReverseDelegatesToGeocoder(t *testing.T) {
	geocoder := &fakeGeocoder{reverseResult: domain.GeocodeResult{
		DisplayName: "39, Комсомольская улица, Смолевичи", Lat: 54.043225, Lon: 28.085944,
	}}
	uc := NewGeocodeUsecase(geocoder)

	result, err := uc.Reverse(context.Background(), 54.043225, 28.085944)
	if err != nil {
		t.Fatalf("Reverse: %v", err)
	}
	if result.DisplayName != "39, Комсомольская улица, Смолевичи" || geocoder.reverseCalls != 1 {
		t.Fatalf("result=%+v, вызовов=%d", result, geocoder.reverseCalls)
	}
}

func TestGeocodeReverseRejectsInvalidCoordinates(t *testing.T) {
	geocoder := &fakeGeocoder{}
	uc := NewGeocodeUsecase(geocoder)

	for _, coords := range [][2]float64{{999, 28.5}, {54.0, 999}, {91, 28.5}, {54.0, 181}} {
		_, err := uc.Reverse(context.Background(), coords[0], coords[1])
		var validationErr *domain.ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("coords=%v: ожидался *domain.ValidationError, получено %v", coords, err)
		}
	}
	if geocoder.reverseCalls != 0 {
		t.Fatalf("геокодер вызван %d раз — валидация должна отсекать до внешнего вызова", geocoder.reverseCalls)
	}
}

func TestGeocodeReverseWithoutSupportIsUnavailable(t *testing.T) {
	uc := NewGeocodeUsecase(geocoderWithoutReverse{})
	_, err := uc.Reverse(context.Background(), 54.1, 28.5)
	var unavailable *platform.UnavailableError
	if !errors.As(err, &unavailable) || unavailable.Service != "nominatim" {
		t.Fatalf("ожидался *platform.UnavailableError{nominatim}, получено %v", err)
	}
}

// geocoderWithoutReverse реализует только прямой геокодинг (проверка защиты в usecase).
type geocoderWithoutReverse struct{}

func (geocoderWithoutReverse) Geocode(context.Context, string) ([]domain.GeocodeResult, error) {
	return nil, nil
}
