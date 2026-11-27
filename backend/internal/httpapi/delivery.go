package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform"
	"gabbro/backend/internal/usecase"
)

// maxJSONBodyBytes — лимит тела JSON: 256 KiB (API.md §1).
const maxJSONBodyBytes = 256 << 10

// Лимит POST /api/delivery/quote — 60/час/IP (API.md §8).
const quoteRateLimitPerHour = 60

// cartItemDTO — позиция корзины в запросе quote/orders (API.md §5.4): только id и площадь.
type cartItemDTO struct {
	ProductID int64   `json:"product_id"`
	AreaM2    float64 `json:"area_m2"`
}

type destinationDTO struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type quoteRequest struct {
	Items       []cartItemDTO  `json:"items"`
	Destination destinationDTO `json:"destination"`
}

type cartLineDTO struct {
	ProductID      int64   `json:"product_id"`
	Name           string  `json:"name"`
	AreaM2         float64 `json:"area_m2"`
	Quantity       int64   `json:"quantity"`
	WeightKg       float64 `json:"weight_kg"`
	UnitPriceMinor int64   `json:"unit_price_minor"`
	LineTotalMinor int64   `json:"line_total_minor"`
}

type transportDTO struct {
	TariffID    int64   `json:"tariff_id"`
	Name        string  `json:"name"`
	MaxWeightKg float64 `json:"max_weight_kg"`
}

// quoteResponse — ответ POST /api/delivery/quote (API.md §5.4).
type quoteResponse struct {
	Currency           string        `json:"currency"`
	Lines              []cartLineDTO `json:"lines"`
	ProductsTotalMinor int64         `json:"products_total_minor"`
	TotalWeightKg      float64       `json:"total_weight_kg"`
	DistanceKm         float64       `json:"distance_km"`
	// RouteGeometry — encoded polyline склад → точка Б (аддитивное поле §5.4, D-035).
	RouteGeometry      string       `json:"route_geometry"`
	Transport          transportDTO `json:"transport"`
	DeliveryTotalMinor int64        `json:"delivery_total_minor"`
	TotalMinor         int64        `json:"total_minor"`
}

// handleDeliveryQuote — POST /api/delivery/quote: серверный расчёт корзины и доставки.
// Стоимость приходит только с сервера (§13.4, D-004); при сбое внешнего API — 502 без цены (§15).
func handleDeliveryQuote(uc *usecase.DeliveryUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req quoteRequest
		if err := decodeJSONBody(w, r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные запроса", nil)
			return
		}

		items := make([]domain.CartItemInput, len(req.Items))
		for i, item := range req.Items {
			items[i] = domain.CartItemInput{ProductID: item.ProductID, AreaM2: item.AreaM2}
		}

		quote, err := uc.Quote(r.Context(), items, domain.Coordinates{Lat: req.Destination.Lat, Lon: req.Destination.Lon})
		if err != nil {
			writeUsecaseError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, mapQuoteToDTO(quote))
	}
}

func mapQuoteToDTO(q *domain.DeliveryQuote) quoteResponse {
	lines := make([]cartLineDTO, len(q.Cart.Lines))
	for i, line := range q.Cart.Lines {
		lines[i] = cartLineDTO{
			ProductID:      line.ProductID,
			Name:           line.Name,
			AreaM2:         line.AreaM2,
			Quantity:       line.Quantity,
			WeightKg:       line.WeightKg,
			UnitPriceMinor: line.UnitPriceMinor,
			LineTotalMinor: line.LineTotalMinor,
		}
	}
	return quoteResponse{
		Currency:           "BYN",
		Lines:              lines,
		ProductsTotalMinor: q.Cart.ProductsTotalMinor,
		TotalWeightKg:      q.Cart.TotalWeightKg,
		DistanceKm:         q.DistanceKm,
		RouteGeometry:      q.RouteGeometry,
		Transport:          transportDTO{TariffID: q.Tariff.ID, Name: q.Tariff.Name, MaxWeightKg: q.Tariff.MaxWeightKg},
		DeliveryTotalMinor: q.DeliveryTotalMinor,
		TotalMinor:         q.TotalMinor(),
	}
}

// decodeJSONBody читает JSON-тело с лимитом размера (API.md §1, 413 — для uploads; тело → 400).
func decodeJSONBody(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	return json.NewDecoder(r.Body).Decode(dst)
}

// writeUsecaseError маппит доменные/платформенные ошибки в единый формат §26.
func writeUsecaseError(w http.ResponseWriter, err error) {
	var validationErr *domain.ValidationError
	if errors.As(err, &validationErr) {
		details := make(map[string]any, len(validationErr.Fields))
		for field, message := range validationErr.Fields {
			details[field] = message
		}
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные", details)
		return
	}

	var overweight *domain.OverweightError
	if errors.As(err, &overweight) {
		writeError(w, http.StatusUnprocessableEntity, "OVERWEIGHT",
			"Вес заказа превышает грузоподъёмность доступного транспорта",
			map[string]any{
				"total_weight_kg": overweight.TotalWeightKg,
				"max_weight_kg":   overweight.MaxWeightKg,
			})
		return
	}

	var unavailable *platform.UnavailableError
	if errors.As(err, &unavailable) {
		slog.Warn("внешний сервис недоступен", "service", unavailable.Service, "error", unavailable.Cause)
		writeError(w, http.StatusBadGateway, "EXTERNAL_SERVICE_UNAVAILABLE",
			"Сервис расчёта временно недоступен, попробуйте позже",
			map[string]any{"service": unavailable.Service})
		return
	}

	slog.Error("ошибка обработки запроса", "error", err)
	writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
}
