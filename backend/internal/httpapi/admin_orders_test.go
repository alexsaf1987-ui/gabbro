package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gabbro/backend/internal/config"
	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"gabbro/backend/internal/usecase"
)

// stubAdminOrderRepo — in-memory AdminOrderRepository.
type stubAdminOrderRepo struct {
	items   []domain.OrderSummary
	updated map[int64]domain.OrderStatus
	restore map[int64]domain.OrderStatus
}

func (s *stubAdminOrderRepo) List(_ context.Context, filter repository.OrderFilter) ([]domain.OrderSummary, int, error) {
	var out []domain.OrderSummary
	for _, item := range s.items {
		if filter.Status != "" && string(item.Status) != filter.Status {
			continue
		}
		out = append(out, item)
	}
	return out, len(out), nil
}

func (s *stubAdminOrderRepo) UpdateStatus(_ context.Context, id int64, status domain.OrderStatus) (time.Time, error) {
	if s.updated == nil {
		s.updated = map[int64]domain.OrderStatus{}
	}
	s.updated[id] = status
	return time.Date(2026, 9, 14, 13, 30, 0, 0, time.UTC), nil
}

func (s *stubAdminOrderRepo) Restore(_ context.Context, id int64, target domain.OrderStatus) (time.Time, error) {
	if s.restore == nil {
		s.restore = map[int64]domain.OrderStatus{}
	}
	s.restore[id] = target
	return time.Date(2026, 9, 14, 14, 0, 0, 0, time.UTC), nil
}

// stubOrderReads — in-memory OrderRepository (для get).
type stubOrderReads struct {
	order *domain.Order
}

func (s *stubOrderReads) Create(context.Context, *domain.Order) error { return nil }
func (s *stubOrderReads) GetByID(context.Context, int64) (*domain.Order, error) {
	return s.order, nil
}
func (s *stubOrderReads) GetByNumber(context.Context, string) (*domain.Order, error) {
	return s.order, nil
}

func buildAdminOrdersRouter(t *testing.T, order *domain.Order) (http.Handler, *stubAdminOrderRepo) {
	t.Helper()
	authUC := usecase.NewAdminAuthUsecase(newStubAdminRepo(t))
	repo := &stubAdminOrderRepo{items: []domain.OrderSummary{
		{ID: 1, Number: "GBR-20260914-AAAAAA", CustomerName: "Иван", Phone: "+375291234567",
			TotalMinor: 2761563, Status: domain.OrderStatusNew, CreatedAt: time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC)},
		{ID: 2, Number: "GBR-20260914-BBBBBB", CustomerName: "Пётр", Phone: "+375297654321",
			TotalMinor: 100, Status: domain.OrderStatusConfirmed, CreatedAt: time.Date(2026, 9, 13, 12, 0, 0, 0, time.UTC)},
	}}
	uc := usecase.NewAdminOrderUsecase(repo, &stubOrderReads{order: order})
	router := NewRouter(config.Config{AppEnv: "development"}, Dependencies{
		AdminAuthUC: authUC, AdminOrderUC: uc,
	})
	return router, repo
}

func sampleOrder() *domain.Order {
	comment := "Позвонить за час"
	return &domain.Order{
		ID: 1, Number: "GBR-20260914-AAAAAA",
		CustomerName: "Иван Петров", Phone: "+375291234567", Email: "ivan@example.com",
		Address:     "г. Минск, ул. Примерная, 10",
		DeliveryLat: 54.123456, DeliveryLon: 28.654321, DistanceKm: 10.42,
		TotalWeightKg: 1537.5, ProductsTotalMinor: 2750000, DeliveryTotalMinor: 11563,
		TotalMinor: 2761563, Currency: "BYN", Comment: &comment, Status: domain.OrderStatusNew,
		CreatedAt: time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC),
		Items: []domain.OrderItem{{
			ProductID: 1, ProductName: "Плитка", SizeMM: "80x80x50", PcsPerM2: 121, WeightPerM2: 123,
			AreaM2: 12.5, Quantity: 1513, UnitPriceMinor: 220000, LineTotalMinor: 2750000, WeightKg: 1537.5,
		}},
	}
}

// cancelledOrder — отменённый заказ для проверок §6.13/§6.14.1 (D-040).
func cancelledOrder(cancelledFrom *domain.OrderStatus, updatedAt time.Time) *domain.Order {
	order := sampleOrder()
	order.Status = domain.OrderStatusCancelled
	order.CancelledFrom = cancelledFrom
	order.UpdatedAt = updatedAt
	return order
}

func TestAdminOrdersListHandler(t *testing.T) {
	router, _ := buildAdminOrdersRouter(t, sampleOrder())
	cookie := loginAdmin(t, router)

	t.Run("без cookie → 401", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/orders", "", nil)
		assertAPIError(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")
	})

	t.Run("список §6.12", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/orders", "", cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var body struct {
			Items []adminOrderSummaryDTO `json:"items"`
			Total int                    `json:"total"`
			Page  int                    `json:"page"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if body.Total != 2 || len(body.Items) != 2 || body.Page != 1 {
			t.Fatalf("body=%+v", body)
		}
		if body.Items[0].OrderNumber != "GBR-20260914-AAAAAA" || body.Items[0].Status != "new" {
			t.Fatalf("items[0]=%+v", body.Items[0])
		}
		if !strings.HasSuffix(body.Items[0].CreatedAt, "Z") {
			t.Fatalf("created_at=%q", body.Items[0].CreatedAt)
		}
	})

	t.Run("фильтр status + невалидный статус → 400", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/orders?status=confirmed", "", cookie)
		var body struct {
			Total int `json:"total"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if rec.Code != http.StatusOK || body.Total != 1 {
			t.Fatalf("status=%d total=%d", rec.Code, body.Total)
		}

		rec = adminProductsRequest(t, router, http.MethodGet, "/api/admin/orders?status=shipped", "", cookie)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})
}

func TestAdminOrderGetHandler(t *testing.T) {
	router, _ := buildAdminOrdersRouter(t, sampleOrder())
	cookie := loginAdmin(t, router)

	t.Run("полный заказ §6.13", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/orders/1", "", cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var dto adminOrderDTO
		if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if dto.OrderNumber != "GBR-20260914-AAAAAA" || dto.Customer.Name != "Иван Петров" ||
			dto.Delivery.DistanceKm != 10.42 || dto.TotalMinor != 2761563 {
			t.Fatalf("dto=%+v", dto)
		}
		if len(dto.Items) != 1 || dto.Items[0].Quantity != 1513 || dto.Items[0].LineTotalMinor != 2750000 {
			t.Fatalf("items=%+v", dto.Items)
		}
		// D-040: не отменённый заказ → cancelled_from = null.
		if dto.CancelledFrom != nil {
			t.Fatalf("cancelled_from=%v, ожидается null", *dto.CancelledFrom)
		}
	})

	t.Run("cancelled_from для отменённого заказа §6.13", func(t *testing.T) {
		from := domain.OrderStatusConfirmed
		cancelledRouter, _ := buildAdminOrdersRouter(t, cancelledOrder(&from, time.Now().Add(-time.Hour)))
		cancelledCookie := loginAdmin(t, cancelledRouter)

		rec := adminProductsRequest(t, cancelledRouter, http.MethodGet, "/api/admin/orders/1", "", cancelledCookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if body["cancelled_from"] != "confirmed" {
			t.Fatalf("cancelled_from=%v, ожидается confirmed", body["cancelled_from"])
		}
	})

	t.Run("404 и 400", func(t *testing.T) {
		notFoundRouter, _ := buildAdminOrdersRouter(t, nil)
		notFoundCookie := loginAdmin(t, notFoundRouter)
		rec := adminProductsRequest(t, notFoundRouter, http.MethodGet, "/api/admin/orders/1", "", notFoundCookie)
		assertAPIError(t, rec, http.StatusNotFound, "NOT_FOUND")

		rec = adminProductsRequest(t, router, http.MethodGet, "/api/admin/orders/abc", "", cookie)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})
}

func TestAdminOrderStatusHandler(t *testing.T) {
	router, repo := buildAdminOrdersRouter(t, sampleOrder())
	cookie := loginAdmin(t, router)

	t.Run("new → confirmed по §6.14", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodPatch, "/api/admin/orders/1/status",
			`{"status":"confirmed"}`, cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var body struct {
			ID        int64  `json:"id"`
			Status    string `json:"status"`
			UpdatedAt string `json:"updated_at"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if body.ID != 1 || body.Status != "confirmed" || !strings.HasSuffix(body.UpdatedAt, "Z") {
			t.Fatalf("body=%+v", body)
		}
		if repo.updated[1] != domain.OrderStatusConfirmed {
			t.Fatalf("repo=%v", repo.updated)
		}
	})

	t.Run("запрещённый переход → 400 c details.status", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodPatch, "/api/admin/orders/1/status",
			`{"status":"completed"}`, cookie)
		details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		if details["status"] == nil {
			t.Fatalf("details=%v", details)
		}
	})

	t.Run("неизвестный статус → 400", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodPatch, "/api/admin/orders/1/status",
			`{"status":"shipped"}`, cookie)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("404", func(t *testing.T) {
		notFoundRouter, _ := buildAdminOrdersRouter(t, nil)
		notFoundCookie := loginAdmin(t, notFoundRouter)
		rec := adminProductsRequest(t, notFoundRouter, http.MethodPatch, "/api/admin/orders/1/status",
			`{"status":"confirmed"}`, notFoundCookie)
		assertAPIError(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("мутация без Origin → 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPatch, "/api/admin/orders/1/status",
			strings.NewReader(`{"status":"confirmed"}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertAPIError(t, rec, http.StatusForbidden, "FORBIDDEN")
	})
}

// TestAdminOrderRestoreHandler — POST /api/admin/orders/{id}/restore (§6.14.1, D-040).
func TestAdminOrderRestoreHandler(t *testing.T) {
	t.Run("успех: cancelled → прежняя стадия, cancelled_from=null", func(t *testing.T) {
		from := domain.OrderStatusConfirmed
		router, repo := buildAdminOrdersRouter(t, cancelledOrder(&from, time.Now().Add(-time.Hour)))
		cookie := loginAdmin(t, router)

		rec := adminProductsRequest(t, router, http.MethodPost, "/api/admin/orders/1/restore", "", cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var body struct {
			ID            int64   `json:"id"`
			Status        string  `json:"status"`
			CancelledFrom *string `json:"cancelled_from"`
			UpdatedAt     string  `json:"updated_at"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if body.ID != 1 || body.Status != "confirmed" || body.CancelledFrom != nil {
			t.Fatalf("body=%+v", body)
		}
		if !strings.HasSuffix(body.UpdatedAt, "Z") {
			t.Fatalf("updated_at=%q", body.UpdatedAt)
		}
		if repo.restore[1] != domain.OrderStatusConfirmed {
			t.Fatalf("repo.restore=%v", repo.restore)
		}
	})

	t.Run("старый отменённый (cancelled_from=NULL) → new", func(t *testing.T) {
		router, repo := buildAdminOrdersRouter(t, cancelledOrder(nil, time.Now().Add(-time.Hour)))
		cookie := loginAdmin(t, router)

		rec := adminProductsRequest(t, router, http.MethodPost, "/api/admin/orders/1/restore", "", cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var body struct {
			Status string `json:"status"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body.Status != "new" || repo.restore[1] != domain.OrderStatusNew {
			t.Fatalf("body=%+v repo=%v", body, repo.restore)
		}
	})

	t.Run("не cancelled → 400 VALIDATION_ERROR reason=not_cancelled", func(t *testing.T) {
		router, repo := buildAdminOrdersRouter(t, sampleOrder())
		cookie := loginAdmin(t, router)

		rec := adminProductsRequest(t, router, http.MethodPost, "/api/admin/orders/1/restore", "", cookie)
		details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		if details["reason"] != "not_cancelled" {
			t.Fatalf("details=%v", details)
		}
		if len(repo.restore) != 0 {
			t.Fatalf("запись произведена: %v", repo.restore)
		}
	})

	t.Run("окно истекло → 400 VALIDATION_ERROR reason=restore_window_expired", func(t *testing.T) {
		from := domain.OrderStatusConfirmed
		router, repo := buildAdminOrdersRouter(t, cancelledOrder(&from, time.Now().Add(-31*24*time.Hour)))
		cookie := loginAdmin(t, router)

		rec := adminProductsRequest(t, router, http.MethodPost, "/api/admin/orders/1/restore", "", cookie)
		details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		if details["reason"] != "restore_window_expired" {
			t.Fatalf("details=%v", details)
		}
		if len(repo.restore) != 0 {
			t.Fatalf("запись произведена: %v", repo.restore)
		}
	})

	t.Run("нет заказа → 404", func(t *testing.T) {
		router, _ := buildAdminOrdersRouter(t, nil)
		cookie := loginAdmin(t, router)
		rec := adminProductsRequest(t, router, http.MethodPost, "/api/admin/orders/1/restore", "", cookie)
		assertAPIError(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("без сессии → 401", func(t *testing.T) {
		router, _ := buildAdminOrdersRouter(t, sampleOrder())
		rec := adminProductsRequest(t, router, http.MethodPost, "/api/admin/orders/1/restore", "", nil)
		assertAPIError(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")
	})

	t.Run("мутация без Origin → 403", func(t *testing.T) {
		from := domain.OrderStatusConfirmed
		router, _ := buildAdminOrdersRouter(t, cancelledOrder(&from, time.Now().Add(-time.Hour)))
		cookie := loginAdmin(t, router)

		req := httptest.NewRequest(http.MethodPost, "/api/admin/orders/1/restore", nil)
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertAPIError(t, rec, http.StatusForbidden, "FORBIDDEN")
	})
}
