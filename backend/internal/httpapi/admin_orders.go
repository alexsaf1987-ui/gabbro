package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"gabbro/backend/internal/usecase"
)

// adminOrderSummaryDTO — строка списка заказов (API.md §6.12).
type adminOrderSummaryDTO struct {
	ID           int64  `json:"id"`
	OrderNumber  string `json:"order_number"`
	CustomerName string `json:"customer_name"`
	Phone        string `json:"phone"`
	TotalMinor   int64  `json:"total_minor"`
	Status       string `json:"status"`
	CreatedAt    string `json:"created_at"`
}

func mapOrderSummaryToDTO(o domain.OrderSummary) adminOrderSummaryDTO {
	return adminOrderSummaryDTO{
		ID:           o.ID,
		OrderNumber:  o.Number,
		CustomerName: o.CustomerName,
		Phone:        o.Phone,
		TotalMinor:   o.TotalMinor,
		Status:       string(o.Status),
		CreatedAt:    o.CreatedAt.UTC().Format(time.RFC3339),
	}
}

// adminOrderItemDTO — позиция заказа (снапшот, API.md §6.13).
type adminOrderItemDTO struct {
	ProductID      int64   `json:"product_id"`
	ProductName    string  `json:"product_name"`
	SizeMM         string  `json:"size_mm"`
	PcsPerM2       int     `json:"pcs_per_m2"`
	WeightPerM2    float64 `json:"weight_per_m2"`
	AreaM2         float64 `json:"area_m2"`
	Quantity       int64   `json:"quantity"`
	UnitPriceMinor int64   `json:"unit_price_minor"`
	LineTotalMinor int64   `json:"line_total_minor"`
	WeightKg       float64 `json:"weight_kg"`
}

// adminOrderDTO — полный заказ (API.md §6.13).
type adminOrderDTO struct {
	ID                 int64               `json:"id"`
	OrderNumber        string              `json:"order_number"`
	Customer           adminOrderCustomer  `json:"customer"`
	Address            string              `json:"address"`
	Delivery           adminOrderDelivery  `json:"delivery"`
	TotalWeightKg      float64             `json:"total_weight_kg"`
	ProductsTotalMinor int64               `json:"products_total_minor"`
	DeliveryTotalMinor int64               `json:"delivery_total_minor"`
	TotalMinor         int64               `json:"total_minor"`
	Currency           string              `json:"currency"`
	Comment            *string             `json:"comment"`
	Status             string              `json:"status"`
	DeliveryMethod     string              `json:"delivery_method"` // delivery | pickup (D-030)
	CancelledFrom      *string             `json:"cancelled_from"`  // из какого статуса отменён (D-040); null — не отменён/старый заказ
	CreatedAt          string              `json:"created_at"`
	UpdatedAt          string              `json:"updated_at"`
	Items              []adminOrderItemDTO `json:"items"`
}

type adminOrderCustomer struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

type adminOrderDelivery struct {
	Lat        float64 `json:"lat"`
	Lon        float64 `json:"lon"`
	DistanceKm float64 `json:"distance_km"`
}

// cancelledFromDTO — nullable-поле cancelled_from (D-040): nil → JSON null.
func cancelledFromDTO(status *domain.OrderStatus) *string {
	if status == nil {
		return nil
	}
	value := string(*status)
	return &value
}

func mapAdminOrderToDTO(o *domain.Order) adminOrderDTO {
	items := make([]adminOrderItemDTO, len(o.Items))
	for i, item := range o.Items {
		items[i] = adminOrderItemDTO{
			ProductID: item.ProductID, ProductName: item.ProductName, SizeMM: item.SizeMM,
			PcsPerM2: item.PcsPerM2, WeightPerM2: item.WeightPerM2, AreaM2: item.AreaM2,
			Quantity: item.Quantity, UnitPriceMinor: item.UnitPriceMinor,
			LineTotalMinor: item.LineTotalMinor, WeightKg: item.WeightKg,
		}
	}
	return adminOrderDTO{
		ID:                 o.ID,
		OrderNumber:        o.Number,
		Customer:           adminOrderCustomer{Name: o.CustomerName, Phone: o.Phone, Email: o.Email},
		Address:            o.Address,
		Delivery:           adminOrderDelivery{Lat: o.DeliveryLat, Lon: o.DeliveryLon, DistanceKm: o.DistanceKm},
		TotalWeightKg:      o.TotalWeightKg,
		ProductsTotalMinor: o.ProductsTotalMinor,
		DeliveryTotalMinor: o.DeliveryTotalMinor,
		TotalMinor:         o.TotalMinor,
		Currency:           o.Currency,
		Comment:            o.Comment,
		Status:             string(o.Status),
		DeliveryMethod:     string(o.DeliveryMethod),
		CancelledFrom:      cancelledFromDTO(o.CancelledFrom),
		CreatedAt:          o.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:          o.UpdatedAt.UTC().Format(time.RFC3339),
		Items:              items,
	}
}

// handleAdminOrdersList — GET /api/admin/orders?status=&q=&page=&per_page= (§6.12).
func handleAdminOrdersList(uc *usecase.AdminOrderUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, perPage, ok := parsePagination(w, r)
		if !ok {
			return
		}
		status := strings.TrimSpace(r.URL.Query().Get("status"))
		query := strings.TrimSpace(r.URL.Query().Get("q"))
		if len(query) > 200 {
			query = query[:200]
		}

		orders, total, err := uc.List(r.Context(), repository.OrderFilter{
			Status: status, Query: query, Page: page, PerPage: perPage,
		})
		if err != nil {
			writeAdminOrderError(w, err)
			return
		}
		items := make([]adminOrderSummaryDTO, len(orders))
		for i, o := range orders {
			items[i] = mapOrderSummaryToDTO(o)
		}
		writeJSON(w, http.StatusOK, paginatedResponse(items, total, page, perPage))
	}
}

// handleAdminOrderGet — GET /api/admin/orders/{id} (§6.13).
func handleAdminOrderGet(uc *usecase.AdminOrderUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		order, err := uc.Get(r.Context(), id)
		if err != nil {
			writeAdminOrderError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, mapAdminOrderToDTO(order))
	}
}

// adminOrderStatusRequest — тело PATCH status (§6.14).
type adminOrderStatusRequest struct {
	Status string `json:"status"`
}

// handleAdminOrderStatus — PATCH /api/admin/orders/{id}/status (§6.14).
func handleAdminOrderStatus(uc *usecase.AdminOrderUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		var req adminOrderStatusRequest
		if err := decodeJSONBody(w, r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные запроса", nil)
			return
		}
		order, err := uc.UpdateStatus(r.Context(), id, req.Status)
		if err != nil {
			writeAdminOrderError(w, err)
			return
		}
		slog.Info("статус заказа изменён", "order_id", order.ID, "order_number", order.Number,
			"status", order.Status, "admin_id", adminID(r))
		writeJSON(w, http.StatusOK, map[string]any{
			"id": order.ID, "status": string(order.Status),
			"updated_at": order.UpdatedAt.UTC().Format(time.RFC3339),
		})
	}
}

// handleAdminOrderRestore — POST /api/admin/orders/{id}/restore (§6.14.1, D-040):
// возвращает отменённый заказ на прежнюю стадию (cancelled_from, при NULL — new),
// окно 30 дней; не cancelled → 400 {"reason":"not_cancelled"}, окно истекло → 400.
func handleAdminOrderRestore(uc *usecase.AdminOrderUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		order, err := uc.Restore(r.Context(), id, time.Now())
		if err != nil {
			writeAdminOrderError(w, err)
			return
		}
		slog.Info("отмена заказа снята", "order_id", order.ID, "order_number", order.Number,
			"status", order.Status, "admin_id", adminID(r))
		writeJSON(w, http.StatusOK, map[string]any{
			"id": order.ID, "status": string(order.Status),
			"cancelled_from": nil,
			"updated_at":     order.UpdatedAt.UTC().Format(time.RFC3339),
		})
	}
}

func writeAdminOrderError(w http.ResponseWriter, err error) {
	var validationErr *domain.ValidationError
	if errors.As(err, &validationErr) {
		details := make(map[string]any, len(validationErr.Fields))
		for field, message := range validationErr.Fields {
			details[field] = message
		}
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные", details)
		return
	}
	if errors.Is(err, repository.ErrOrderNotFound) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Заказ не найден", nil)
		return
	}
	slog.Error("admin orders", "error", err)
	writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
}
