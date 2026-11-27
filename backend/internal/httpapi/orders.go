package httpapi

import (
	"errors"
	"net/http"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/usecase"
)

// Лимит POST /api/orders — 20/час/IP (API.md §8).
const orderRateLimitPerHour = 20

// orderCustomerDTO — поля покупателя в запросе (API.md §5.5).
type orderCustomerDTO struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

// orderRequest — тело POST /api/orders (API.md §5.5, delivery_method — D-030).
type orderRequest struct {
	Customer       orderCustomerDTO `json:"customer"`
	Address        string           `json:"address"`
	Destination    destinationDTO   `json:"destination"`
	Comment        *string          `json:"comment"`
	Items          []cartItemDTO    `json:"items"`
	DeliveryMethod string           `json:"delivery_method"` // "" = delivery (совместимость §5.5)
}

// orderLineDTO — позиция заказа в ответе (снапшот, «как в §5.4»).
type orderLineDTO struct {
	ProductID      int64   `json:"product_id"`
	Name           string  `json:"name"`
	AreaM2         float64 `json:"area_m2"`
	Quantity       int64   `json:"quantity"`
	WeightKg       float64 `json:"weight_kg"`
	UnitPriceMinor int64   `json:"unit_price_minor"`
	LineTotalMinor int64   `json:"line_total_minor"`
}

// orderResponse — ответ 201 POST /api/orders (API.md §5.5, delivery_method — D-030).
type orderResponse struct {
	OrderNumber        string         `json:"order_number"`
	Status             string         `json:"status"`
	DeliveryMethod     string         `json:"delivery_method"`
	Currency           string         `json:"currency"`
	ProductsTotalMinor int64          `json:"products_total_minor"`
	DeliveryTotalMinor int64          `json:"delivery_total_minor"`
	TotalMinor         int64          `json:"total_minor"`
	DistanceKm         float64        `json:"distance_km"`
	TotalWeightKg      float64        `json:"total_weight_kg"`
	Lines              []orderLineDTO `json:"lines"`
	CreatedAt          string         `json:"created_at"`
}

// handleCreateOrder — POST /api/orders (§16–18): сервер пересчитывает всё по БД,
// фиксирует снапшот цен и сохраняет заказ. Клиент передаёт только поля §5.5 —
// подмена цены/тарифа невозможна (§40).
func handleCreateOrder(uc *usecase.OrderUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req orderRequest
		if err := decodeJSONBody(w, r, &req); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				writeError(w, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE",
					"Тело запроса превышает допустимый размер", nil)
				return
			}
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные запроса", nil)
			return
		}

		items := make([]domain.CartItemInput, len(req.Items))
		for i, item := range req.Items {
			items[i] = domain.CartItemInput{ProductID: item.ProductID, AreaM2: item.AreaM2}
		}

		method, ok := domain.NormalizeDeliveryMethod(req.DeliveryMethod)
		if !ok {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные запроса",
				map[string]any{"delivery_method": "Способ получения: delivery или pickup"})
			return
		}

		customer := domain.OrderCustomer{
			Name:    req.Customer.Name,
			Phone:   req.Customer.Phone,
			Email:   req.Customer.Email,
			Address: req.Address,
			Comment: req.Comment,
		}

		order, err := uc.CreateWithMethod(r.Context(), customer,
			domain.Coordinates{Lat: req.Destination.Lat, Lon: req.Destination.Lon}, method, items)
		if err != nil {
			writeUsecaseError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, mapOrderToDTO(order))
	}
}

func mapOrderToDTO(order *domain.Order) orderResponse {
	lines := make([]orderLineDTO, len(order.Items))
	for i, item := range order.Items {
		lines[i] = orderLineDTO{
			ProductID:      item.ProductID,
			Name:           item.ProductName,
			AreaM2:         item.AreaM2,
			Quantity:       item.Quantity,
			WeightKg:       item.WeightKg,
			UnitPriceMinor: item.UnitPriceMinor,
			LineTotalMinor: item.LineTotalMinor,
		}
	}
	return orderResponse{
		OrderNumber:        order.Number,
		Status:             string(order.Status),
		DeliveryMethod:     string(order.DeliveryMethod),
		Currency:           order.Currency,
		ProductsTotalMinor: order.ProductsTotalMinor,
		DeliveryTotalMinor: order.DeliveryTotalMinor,
		TotalMinor:         order.TotalMinor,
		DistanceKm:         order.DistanceKm,
		TotalWeightKg:      order.TotalWeightKg,
		Lines:              lines,
		CreatedAt:          order.CreatedAt.UTC().Format(time.RFC3339),
	}
}
