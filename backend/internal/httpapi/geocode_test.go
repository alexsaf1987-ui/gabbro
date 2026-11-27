package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gabbro/backend/internal/config"
	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform"
	"gabbro/backend/internal/usecase"
)

// stubGeocoder — управляемый Nominatim.
type stubGeocoder struct {
	results    []domain.GeocodeResult
	err        error
	reverse    domain.GeocodeResult
	reverseErr error
}

func (s *stubGeocoder) Geocode(context.Context, string) ([]domain.GeocodeResult, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.results, nil
}

func (s *stubGeocoder) Reverse(context.Context, domain.Coordinates) (domain.GeocodeResult, error) {
	if s.reverseErr != nil {
		return domain.GeocodeResult{}, s.reverseErr
	}
	return s.reverse, nil
}

func buildGeocodeRouter(geocoder *stubGeocoder) http.Handler {
	uc := usecase.NewGeocodeUsecase(geocoder)
	return NewRouter(config.Config{}, Dependencies{GeocodeUC: uc})
}

func getGeocode(t *testing.T, router http.Handler, query string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/delivery/geocode?q="+query, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestGeocodeEndpointSuccess(t *testing.T) {
	router := buildGeocodeRouter(&stubGeocoder{results: []domain.GeocodeResult{
		{DisplayName: "Борисов, Минская область, Беларусь", Lat: 54.2279, Lon: 28.5050},
	}})

	rec := getGeocode(t, router, "Борисов")
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Items []struct {
			Lat         float64 `json:"lat"`
			Lon         float64 `json:"lon"`
			DisplayName string  `json:"display_name"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("ответ не JSON: %v", err)
	}
	if len(body.Items) != 1 || body.Items[0].DisplayName != "Борисов, Минская область, Беларусь" {
		t.Fatalf("items=%+v", body.Items)
	}
}

func TestGeocodeEndpointEmpty(t *testing.T) {
	router := buildGeocodeRouter(&stubGeocoder{results: []domain.GeocodeResult{}})

	rec := getGeocode(t, router, "ничего")
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, ожидается 200 (пустой результат — не ошибка)", rec.Code)
	}
	var body struct {
		Items []any `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("ответ не JSON: %v", err)
	}
	if body.Items == nil || len(body.Items) != 0 {
		t.Fatalf("items должно быть пустым массивом, получено %v", body.Items)
	}
}

func TestGeocodeEndpointValidation(t *testing.T) {
	router := buildGeocodeRouter(&stubGeocoder{})

	for _, query := range []string{"", "ab"} {
		rec := getGeocode(t, router, query)
		details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		if _, ok := details["q"]; !ok {
			t.Fatalf("q=%q: details без ключа q: %v", query, details)
		}
	}
}

func TestGeocodeEndpointExternalUnavailable(t *testing.T) {
	router := buildGeocodeRouter(&stubGeocoder{err: &platform.UnavailableError{Service: "nominatim", Cause: context.DeadlineExceeded}})

	rec := getGeocode(t, router, "Борисов")
	details := assertAPIError(t, rec, http.StatusBadGateway, "EXTERNAL_SERVICE_UNAVAILABLE")
	if details["service"] != "nominatim" {
		t.Fatalf("details.service=%v, ожидается nominatim", details["service"])
	}
}

func TestGeocodeEndpointRateLimit(t *testing.T) {
	router := buildGeocodeRouter(&stubGeocoder{results: []domain.GeocodeResult{}})

	for i := 0; i < geocodeRateLimitPerHour; i++ {
		if rec := getGeocode(t, router, "Борисов"); rec.Code != http.StatusOK {
			t.Fatalf("запрос %d: status=%d", i+1, rec.Code)
		}
	}
	rec := getGeocode(t, router, "Борисов")
	assertAPIError(t, rec, http.StatusTooManyRequests, "RATE_LIMITED")
}

func getReverse(t *testing.T, router http.Handler, query string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/delivery/reverse?"+query, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestReverseEndpointSuccess(t *testing.T) {
	router := buildGeocodeRouter(&stubGeocoder{reverse: domain.GeocodeResult{
		DisplayName: "39, Комсомольская улица, Смолевичи, Беларусь", Lat: 54.043225, Lon: 28.085944,
	}})

	rec := getReverse(t, router, "lat=54.043225&lon=28.085944")
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Lat         float64 `json:"lat"`
		Lon         float64 `json:"lon"`
		DisplayName string  `json:"display_name"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("ответ не JSON: %v", err)
	}
	if body.DisplayName != "39, Комсомольская улица, Смолевичи, Беларусь" || body.Lat != 54.043225 {
		t.Fatalf("body=%+v", body)
	}
}

func TestReverseEndpointInvalidCoordinates(t *testing.T) {
	router := buildGeocodeRouter(&stubGeocoder{})

	for _, query := range []string{"", "lat=abc&lon=28.5", "lat=54.0&lon=999", "lat=91&lon=28.5"} {
		rec := getReverse(t, router, query)
		assertAPIError(t, rec, http.StatusUnprocessableEntity, "VALIDATION_ERROR")
	}
}

func TestReverseEndpointExternalUnavailable(t *testing.T) {
	router := buildGeocodeRouter(&stubGeocoder{reverseErr: &platform.UnavailableError{Service: "nominatim"}})

	rec := getReverse(t, router, "lat=54.1&lon=28.5")
	details := assertAPIError(t, rec, http.StatusBadGateway, "EXTERNAL_SERVICE_UNAVAILABLE")
	if details["service"] != "nominatim" {
		t.Fatalf("details.service=%v, ожидается nominatim", details["service"])
	}
}
