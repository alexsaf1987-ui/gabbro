package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/usecase"
)

// geocodeRateLimitPerHour — лимит GET /api/delivery/geocode (API.md §8, 60/час/IP).
const geocodeRateLimitPerHour = 60

// geocodeResultDTO — элемент ответа GET /api/delivery/geocode (API.md §5.10).
type geocodeResultDTO struct {
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	DisplayName string  `json:"display_name"`
}

// handleGeocode — GET /api/delivery/geocode?q=<адрес> (API.md §5.10, D-014).
func handleGeocode(uc *usecase.GeocodeUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		results, err := uc.Search(r.Context(), r.URL.Query().Get("q"))
		if err != nil {
			writeUsecaseError(w, err)
			return
		}
		items := make([]geocodeResultDTO, len(results))
		for i, res := range results {
			items[i] = geocodeResultDTO{Lat: res.Lat, Lon: res.Lon, DisplayName: res.DisplayName}
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	}
}

// handleReverse — GET /api/delivery/reverse?lat=&lon= (API.md §5.11, D-034).
// Невалидные/вне диапазона координаты → 422 VALIDATION_ERROR (до обращения к Nominatim).
func handleReverse(uc *usecase.GeocodeUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lat, latErr := strconv.ParseFloat(strings.TrimSpace(r.URL.Query().Get("lat")), 64)
		lon, lonErr := strconv.ParseFloat(strings.TrimSpace(r.URL.Query().Get("lon")), 64)
		coords := domain.Coordinates{Lat: lat, Lon: lon}
		if latErr != nil || lonErr != nil || !coords.IsValid() {
			writeError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Некорректные координаты",
				map[string]any{"lat": "lat: число −90…90", "lon": "lon: число −180…180"})
			return
		}
		result, err := uc.Reverse(r.Context(), lat, lon)
		if err != nil {
			writeUsecaseError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, geocodeResultDTO{Lat: result.Lat, Lon: result.Lon, DisplayName: result.DisplayName})
	}
}
