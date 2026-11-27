package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"gabbro/backend/internal/config"
	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform"
	"gabbro/backend/internal/repository"
	"gabbro/backend/internal/usecase"
)

// fakeOrderRepo — заглушка репозитория заказов для HTTP-тестов.
type fakeOrderRepo struct {
	created []*domain.Order
	err     error
}

func (f *fakeOrderRepo) Create(_ context.Context, order *domain.Order) error {
	if f.err != nil {
		return f.err
	}
	order.ID = int64(len(f.created) + 1)
	now := time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC)
	order.CreatedAt, order.UpdatedAt = now, now
	f.created = append(f.created, order)
	return nil
}

func (f *fakeOrderRepo) GetByID(context.Context, int64) (*domain.Order, error) { return nil, nil }
func (f *fakeOrderRepo) GetByNumber(context.Context, string) (*domain.Order, error) {
	return nil, nil
}

// silentNotifier — асинхронное уведомление без побочных эффектов.
type silentNotifier struct{}

func (silentNotifier) SendOrderNotification(*domain.Order) error { return nil }

// stubWarehouse — настройки склада для самовывоза (D-030).
type stubWarehouse struct {
	settings domain.Settings
	err      error
}

func (s stubWarehouse) Get(context.Context) (domain.Settings, error) {
	if s.err != nil {
		return domain.Settings{}, s.err
	}
	return s.settings, nil
}

// defaultWarehouse — адрес/координаты склада из seed (§5.9).
func defaultWarehouse() stubWarehouse {
	return stubWarehouse{settings: domain.Settings{
		WarehouseLat: 54.2279, WarehouseLon: 28.5050, WarehouseAddress: "г. Борисов, ул. Складская, 1",
	}}
}

func buildOrdersRouter(
	product *mockProductRepo,
	tariffs *stubTariffRepo,
	router *stubRouter,
	orders repository.OrderRepository,
) http.Handler {
	productUC := usecase.NewProductUsecase(product, seedVAT())
	cartUC := usecase.NewCartUsecase(product, seedVAT())
	deliveryUC := usecase.NewDeliveryUsecase(
		cartUC, tariffs, router, domain.Coordinates{Lat: 54.2279, Lon: 28.5050},
	)
	orderUC := usecase.NewOrderUsecase(deliveryUC, orders, silentNotifier{}).WithWarehouseSettings(defaultWarehouse())
	return NewRouter(config.Config{}, Dependencies{ProductUC: productUC, DeliveryUC: deliveryUC, OrderUC: orderUC})
}

func postOrder(t *testing.T, router http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/orders", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

const validOrderBody = `{
  "customer": { "name": "Иван Петров", "phone": "+375 (29) 123-45-67", "email": "ivan@example.com" },
  "address": "г. Минск, ул. Примерная, 10",
  "destination": { "lat": 54.123456, "lon": 28.654321 },
  "comment": "Позвонить за час",
  "items": [ { "product_id": 1, "area_m2": 12.5 } ]
}`

// TestOrderCreateContract — 201 по контракту API.md §5.5 (пример §5.4 с НДС: 3036563).
func TestOrderCreateContract(t *testing.T) {
	router := buildOrdersRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()},
		&stubRouter{distanceMeters: 10420}, &fakeOrderRepo{})

	rec := postOrder(t, router, validOrderBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
	}

	var body orderResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("ответ не JSON: %v", err)
	}
	// Дата в номере — текущая (usecase берёт time.Now); формат проверяется без привязки к дате.
	if !regexp.MustCompile(`^GBR-[0-9]{8}-[A-Z0-9]{6}$`).MatchString(body.OrderNumber) {
		t.Fatalf("order_number=%q", body.OrderNumber)
	}
	if body.Status != "new" || body.Currency != "BYN" {
		t.Fatalf("status=%q currency=%q", body.Status, body.Currency)
	}
	if body.ProductsTotalMinor != 3025000 || body.DeliveryTotalMinor != 11563 || body.TotalMinor != 3036563 {
		t.Fatalf("суммы: %d/%d/%d (ожидается 3025000/11563/3036563)", body.ProductsTotalMinor, body.DeliveryTotalMinor, body.TotalMinor)
	}
	if body.DistanceKm != 10.42 || body.TotalWeightKg != 1537.5 {
		t.Fatalf("distance=%v weight=%v", body.DistanceKm, body.TotalWeightKg)
	}
	if len(body.Lines) != 1 || body.Lines[0].ProductID != 1 || body.Lines[0].Quantity != 1513 {
		t.Fatalf("lines=%+v", body.Lines)
	}
	if !strings.HasSuffix(body.CreatedAt, "Z") {
		t.Fatalf("created_at=%q (ожидается RFC3339 UTC)", body.CreatedAt)
	}
}

func TestOrderCreateValidation(t *testing.T) {
	router := buildOrdersRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()},
		&stubRouter{distanceMeters: 10420}, &fakeOrderRepo{})

	t.Run("невалидные поля покупателя → 400 с details", func(t *testing.T) {
		body := strings.Replace(validOrderBody, "ivan@example.com", "no-at", 1)
		rec := postOrder(t, router, body)
		details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		if _, ok := details["customer.email"]; !ok {
			t.Fatalf("details без customer.email: %v", details)
		}
	})

	t.Run("короткий адрес → 400", func(t *testing.T) {
		body := strings.Replace(validOrderBody, "г. Минск, ул. Примерная, 10", "дом", 1)
		rec := postOrder(t, router, body)
		details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		if _, ok := details["address"]; !ok {
			t.Fatalf("details без address: %v", details)
		}
	})

	t.Run("невалидная площадь → 400", func(t *testing.T) {
		body := strings.Replace(validOrderBody, `"area_m2": 12.5`, `"area_m2": -1`, 1)
		rec := postOrder(t, router, body)
		details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		if _, ok := details["items.0.area_m2"]; !ok {
			t.Fatalf("details без items.0.area_m2: %v", details)
		}
	})

	t.Run("битый JSON → 400", func(t *testing.T) {
		rec := postOrder(t, router, `{not json`)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})
}

func TestOrderCreateOverweight(t *testing.T) {
	router := buildOrdersRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()},
		&stubRouter{distanceMeters: 10420}, &fakeOrderRepo{})

	body := strings.Replace(validOrderBody, `"area_m2": 12.5`, `"area_m2": 100000`, 1)
	rec := postOrder(t, router, body)
	details := assertAPIError(t, rec, http.StatusUnprocessableEntity, "OVERWEIGHT")
	if _, ok := details["total_weight_kg"]; !ok {
		t.Fatalf("details без total_weight_kg: %v", details)
	}
}

func TestOrderCreateExternalUnavailable(t *testing.T) {
	orders := &fakeOrderRepo{}
	router := buildOrdersRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()},
		&stubRouter{err: &platform.UnavailableError{Service: "osrm", Cause: context.DeadlineExceeded}}, orders)

	rec := postOrder(t, router, validOrderBody)
	details := assertAPIError(t, rec, http.StatusBadGateway, "EXTERNAL_SERVICE_UNAVAILABLE")
	if details["service"] != "osrm" {
		t.Fatalf("details.service=%v", details["service"])
	}
	if strings.Contains(rec.Body.String(), "total_minor") {
		t.Fatal("при 502 не должно быть цены")
	}
	if len(orders.created) != 0 {
		t.Fatal("заказ не должен сохраняться при 502")
	}
}

func TestOrderCreatePayloadTooLarge(t *testing.T) {
	router := buildOrdersRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()},
		&stubRouter{distanceMeters: 10420}, &fakeOrderRepo{})

	huge := `"comment": "` + strings.Repeat("к", maxJSONBodyBytes+1) + `"`
	body := strings.Replace(validOrderBody, `"comment": "Позвонить за час"`, huge, 1)
	rec := postOrder(t, router, body)
	assertAPIError(t, rec, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE")
}

func TestOrderCreateRateLimit(t *testing.T) {
	limit := orderRateLimitPerHour
	router := buildOrdersRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()},
		&stubRouter{distanceMeters: 10420}, &fakeOrderRepo{})

	for i := 0; i < limit; i++ {
		rec := postOrder(t, router, validOrderBody)
		if rec.Code != http.StatusCreated {
			t.Fatalf("запрос %d: status=%d, ожидается 201", i+1, rec.Code)
		}
	}
	rec := postOrder(t, router, validOrderBody)
	details := assertAPIError(t, rec, http.StatusTooManyRequests, "RATE_LIMITED")
	if _, ok := details["retry_after_sec"]; !ok {
		t.Fatalf("details без retry_after_sec: %v", details)
	}
}

func TestOrderCreatePickup(t *testing.T) {
	orders := &fakeOrderRepo{}
	// OSRM намеренно недоступен: при самовывозе он не должен вызываться (D-030).
	router := buildOrdersRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()},
		&stubRouter{err: &platform.UnavailableError{Service: "osrm"}}, orders)

	// address/destination не передаются — контракт §5.5 по D-030 их не требует для pickup.
	body := `{
	  "customer": { "name": "Иван Петров", "phone": "+375 (29) 123-45-67", "email": "ivan@example.com" },
	  "delivery_method": "pickup",
	  "items": [ { "product_id": 1, "area_m2": 12.5 } ]
	}`
	rec := postOrder(t, router, body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
	}

	var resp orderResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("ответ не JSON: %v", err)
	}
	if resp.DeliveryMethod != "pickup" || resp.DistanceKm != 0 || resp.DeliveryTotalMinor != 0 {
		t.Fatalf("pickup-ответ: method=%q distance=%v delivery=%d", resp.DeliveryMethod, resp.DistanceKm, resp.DeliveryTotalMinor)
	}
	if resp.ProductsTotalMinor != 3025000 || resp.TotalMinor != 3025000 {
		t.Fatalf("суммы pickup (с НДС 10 %%): %d/%d", resp.ProductsTotalMinor, resp.TotalMinor)
	}
	if len(orders.created) != 1 {
		t.Fatalf("сохранено заказов=%d", len(orders.created))
	}
	saved := orders.created[0]
	if saved.DeliveryMethod != domain.DeliveryMethodPickup || saved.Address != "Самовывоз: г. Борисов, ул. Складская, 1" {
		t.Fatalf("заказ в БД: method=%q address=%q", saved.DeliveryMethod, saved.Address)
	}
	if saved.DeliveryLat != 54.2279 || saved.DeliveryLon != 28.5050 || saved.DistanceKm != 0 {
		t.Fatalf("координаты склада: %v/%v/%v", saved.DeliveryLat, saved.DeliveryLon, saved.DistanceKm)
	}
}

func TestOrderCreateDeliveryMethodValidation(t *testing.T) {
	orders := &fakeOrderRepo{}
	router := buildOrdersRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()},
		&stubRouter{distanceMeters: 10420}, orders)

	t.Run("без delivery_method — прежняя доставка (совместимость §5.5)", func(t *testing.T) {
		rec := postOrder(t, router, validOrderBody)
		if rec.Code != http.StatusCreated {
			t.Fatalf("status=%d", rec.Code)
		}
		var resp orderResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("ответ не JSON: %v", err)
		}
		if resp.DeliveryMethod != "delivery" || resp.DeliveryTotalMinor != 11563 {
			t.Fatalf("method=%q delivery=%d", resp.DeliveryMethod, resp.DeliveryTotalMinor)
		}
	})

	t.Run("delivery + пустой адрес → 400 (регресс §9)", func(t *testing.T) {
		body := strings.Replace(validOrderBody, `"address": "г. Минск, ул. Примерная, 10"`, `"address": ""`, 1)
		rec := postOrder(t, router, body)
		details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		if _, ok := details["address"]; !ok {
			t.Fatalf("details без address: %v", details)
		}
	})

	t.Run("неизвестный способ → 400 delivery_method", func(t *testing.T) {
		body := strings.Replace(validOrderBody, `"address":`, `"delivery_method": "courier", "address":`, 1)
		rec := postOrder(t, router, body)
		details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		if _, ok := details["delivery_method"]; !ok {
			t.Fatalf("details без delivery_method: %v", details)
		}
	})
}

// TestCreateOrderCollisionSurfaced — коллизия вне retry (после исчерпания попыток) → 500,
// клиент не получает битый номер.
func TestCreateOrderCollisionSurfaced(t *testing.T) {
	orderRepo := &collidingOrderRepo{n: 100}
	router := buildOrdersRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()},
		&stubRouter{distanceMeters: 10420}, orderRepo)

	rec := postOrder(t, router, validOrderBody)
	assertAPIError(t, rec, http.StatusInternalServerError, "INTERNAL_ERROR")
}

type collidingOrderRepo struct {
	n int
}

func (c *collidingOrderRepo) Create(context.Context, *domain.Order) error {
	c.n--
	if c.n > 0 {
		return repository.ErrOrderNumberCollision
	}
	return nil
}

func (c *collidingOrderRepo) GetByID(context.Context, int64) (*domain.Order, error) { return nil, nil }
func (c *collidingOrderRepo) GetByNumber(context.Context, string) (*domain.Order, error) {
	return nil, nil
}
