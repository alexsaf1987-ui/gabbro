package usecase

import (
	"context"
	"strings"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform"
)

// geocodeStopWords — служебные слова, которые Nominatim плохо переносит в свободном запросе
// (D-033, TASK-150): «Комсомольская 39, г. Смолевичи» → 0 результатов, без «г.» — находится.
var geocodeStopWords = map[string]struct{}{
	"ул":      {},
	"улица":   {},
	"г":       {},
	"город":   {},
	"д":       {},
	"дом":     {},
	"обл":     {},
	"область": {},
	"р-н":     {},
	"район":   {},
	"кв":      {},
	"стр":     {},
}

// NormalizeGeocodeQuery приводит «человеческий» адрес к виду, который понимает Nominatim:
// убирает точки (сокращения «г.», «ул.», «д.») и служебные слова, схлопывает пробелы.
// Если после нормализации не осталось значимых слов — возвращает исходный (обрезанный) запрос,
// чтобы не отправить пустую строку во внешний сервис.
func NormalizeGeocodeQuery(query string) string {
	original := strings.TrimSpace(query)
	if original == "" {
		return ""
	}

	fields := strings.Fields(strings.ReplaceAll(original, ".", " "))
	kept := make([]string, 0, len(fields))
	for _, field := range fields {
		token := strings.ToLower(strings.Trim(field, ".,;:-"))
		if token == "" {
			continue
		}
		if _, stop := geocodeStopWords[token]; stop {
			continue
		}
		kept = append(kept, field)
	}
	if len(kept) == 0 {
		return original
	}
	return strings.Join(kept, " ")
}

// ReverseGeocoder — порт обратного геокодинга (Nominatim /reverse, D-034).
// Отделён от platform.Geocoder, чтобы не менять замороженный порт прямого геокодинга.
type ReverseGeocoder interface {
	Reverse(ctx context.Context, coords domain.Coordinates) (domain.GeocodeResult, error)
}

// GeocodeUsecase — серверный геокодинг текстового адреса (§13.3, D-006):
// фронтенд не обращается к Nominatim напрямую.
type GeocodeUsecase struct {
	geocoder platform.Geocoder
	reverse  ReverseGeocoder
}

// NewGeocodeUsecase создаёт usecase геокодинга. Если геокодер умеет обратный геокодинг
// (Nominatim), становится доступен и метод Reverse (D-034).
func NewGeocodeUsecase(geocoder platform.Geocoder) *GeocodeUsecase {
	reverse, _ := geocoder.(ReverseGeocoder)
	return &GeocodeUsecase{geocoder: geocoder, reverse: reverse}
}

// Search ищет кандидатов по адресу. Валидация длины — по исходному запросу (API.md §5.10,
// q 3…200), к Nominatim уходит нормализованная форма (D-033, TASK-150).
func (uc *GeocodeUsecase) Search(ctx context.Context, query string) ([]domain.GeocodeResult, error) {
	query = strings.TrimSpace(query)
	length := len([]rune(query))
	if length < 3 || length > 200 {
		return nil, &domain.ValidationError{
			Fields: map[string]string{"q": "Укажите адрес от 3 до 200 символов"},
		}
	}
	return uc.geocoder.Geocode(ctx, NormalizeGeocodeQuery(query))
}

// Reverse возвращает адрес для точки (D-034, API.md §5.11). Некорректные координаты —
// ValidationError (httpapi отдаёт для reverse 422); без поддержки reverse — недоступность сервиса.
func (uc *GeocodeUsecase) Reverse(ctx context.Context, lat, lon float64) (domain.GeocodeResult, error) {
	coords := domain.Coordinates{Lat: lat, Lon: lon}
	if !coords.IsValid() {
		return domain.GeocodeResult{}, &domain.ValidationError{
			Fields: map[string]string{"lat": "Укажите корректные координаты (lat −90…90, lon −180…180)"},
		}
	}
	if uc.reverse == nil {
		return domain.GeocodeResult{}, &platform.UnavailableError{Service: "nominatim"}
	}
	return uc.reverse.Reverse(ctx, coords)
}
