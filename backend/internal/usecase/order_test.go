package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform"
	"gabbro/backend/internal/repository"
)

// fakeOrderRepo — управляемый репозиторий заказов для unit-тестов.
type fakeOrderRepo struct {
	created      []*domain.Order
	collideTimes int // сколько первых Create закончить коллизией
	calls        int
	err          error
}

func (f *fakeOrderRepo) Create(_ context.Context, order *domain.Order) error {
	f.calls++
	if f.collideTimes > 0 {
		f.collideTimes--
		return repository.ErrOrderNumberCollision
	}
	if f.err != nil {
		return f.err
	}
	if order.ID == 0 {
		order.ID = int64(len(f.created) + 1)
	}
	now := time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC)
	order.CreatedAt, order.UpdatedAt = now, now
	// Эмуляция constraints БД: коллизия номера.
	for _, existing := range f.created {
		if existing.Number == order.Number {
			return repository.ErrOrderNumberCollision
		}
	}
	f.created = append(f.created, order)
	return nil
}

func (f *fakeOrderRepo) GetByID(context.Context, int64) (*domain.Order, error) { return nil, nil }
func (f *fakeOrderRepo) GetByNumber(context.Context, string) (*domain.Order, error) {
	return nil, nil
}

// chanNotifier — собирает уведомления в канал (проверка асинхронности).
type chanNotifier struct {
	ch     chan string
	err    error
	delay  time.Duration
	notify func(*domain.Order) error
}

func (n *chanNotifier) SendOrderNotification(order *domain.Order) error {
	if n.delay > 0 {
		time.Sleep(n.delay)
	}
	if n.err != nil {
		return n.err
	}
	if n.notify != nil {
		return n.notify(order)
	}
	n.ch <- order.Number
	return nil
}

// buildOrderUC — usecase с фиксированным таймером и стабами доставки.
func buildOrderUC(t *testing.T, orders *fakeOrderRepo, notifier platform.Notifier) *OrderUsecase {
	t.Helper()
	product := &mockProductRepo2{byID: map[int64]domain.Product{
		1: {ID: 1, Name: "Плитка 80x80x50", SizeMM: "80x80x50", PcsPerM2: 121,
			WeightPerM2: 123, PriceBYNMinor: 220000, IsActive: true},
	}}
	cartUC := NewCartUsecase(product, seedVAT())
	deliveryUC := NewDeliveryUsecase(cartUC, &stubTariffRepo2{
		tariffs: []domain.DeliveryTariff{
			{ID: 2, Name: "До 5 т", MaxWeightKg: 5000, BaseRateMinor: 10000, PerKmRateMinor: 150, IsActive: true, SortOrder: 20},
		},
	}, &stubRouter2{distanceMeters: 10420}, domain.Coordinates{Lat: 54.2279, Lon: 28.5050})

	uc := NewOrderUsecase(deliveryUC, orders, notifier)
	uc.now = func() time.Time { return time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC) }
	return uc
}

type mockProductRepo2 struct {
	byID map[int64]domain.Product
}

func (m *mockProductRepo2) ListActive(context.Context) ([]domain.Product, error) {
	out := make([]domain.Product, 0, len(m.byID))
	for _, p := range m.byID {
		out = append(out, p)
	}
	return out, nil
}
func (m *mockProductRepo2) GetByID(_ context.Context, id int64) (*domain.Product, error) {
	if p, ok := m.byID[id]; ok {
		return &p, nil
	}
	return nil, nil
}
func (m *mockProductRepo2) GetByIDs(_ context.Context, ids []int64) ([]domain.Product, error) {
	out := make([]domain.Product, 0, len(ids))
	for _, id := range ids {
		if p, ok := m.byID[id]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

type stubTariffRepo2 struct {
	tariffs []domain.DeliveryTariff
}

func (s *stubTariffRepo2) ListActive(context.Context) ([]domain.DeliveryTariff, error) {
	return s.tariffs, nil
}

type stubRouter2 struct {
	distanceMeters float64
	err            error
}

func (s *stubRouter2) Route(context.Context, domain.Coordinates, domain.Coordinates) (domain.RouteResult, error) {
	if s.err != nil {
		return domain.RouteResult{}, s.err
	}
	return domain.RouteResult{DistanceMeters: s.distanceMeters}, nil
}

func validCustomer() domain.OrderCustomer {
	return domain.OrderCustomer{
		Name:    "Иван Петров",
		Phone:   "+375 (29) 123-45-67",
		Email:   "ivan@example.com",
		Address: "г. Минск, ул. Примерная, 10",
	}
}

func validItems() []domain.CartItemInput {
	return []domain.CartItemInput{{ProductID: 1, AreaM2: 12.5}}
}

func TestOrderCreateExample(t *testing.T) {
	orders := &fakeOrderRepo{}
	notifier := &chanNotifier{ch: make(chan string, 1)}
	uc := buildOrderUC(t, orders, notifier)

	order, err := uc.Create(context.Background(), validCustomer(),
		domain.Coordinates{Lat: 54.123456, Lon: 28.654321}, validItems())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if !domain.IsValidOrderNumber(order.Number) || !strings.HasPrefix(order.Number, "GBR-20260914-") {
		t.Fatalf("номер заказа: %q", order.Number)
	}
	if order.Status != domain.OrderStatusNew || order.Currency != "BYN" {
		t.Fatalf("status=%q currency=%q", order.Status, order.Currency)
	}
	// Пример API.md §5.4/§5.5 с НДС 10 % (D-039): товары 3025000 + доставка 11563 = 3036563.
	if order.ProductsTotalMinor != 3025000 || order.DeliveryTotalMinor != 11563 || order.TotalMinor != 3036563 {
		t.Fatalf("суммы: %d/%d/%d", order.ProductsTotalMinor, order.DeliveryTotalMinor, order.TotalMinor)
	}
	if order.DistanceKm != 10.42 || order.TotalWeightKg != 1537.5 {
		t.Fatalf("distance=%v weight=%v", order.DistanceKm, order.TotalWeightKg)
	}
	if len(order.Items) != 1 {
		t.Fatalf("items=%d", len(order.Items))
	}
	item := order.Items[0]
	if item.ProductID != 1 || item.Quantity != 1513 || item.UnitPriceMinor != 242000 || item.LineTotalMinor != 3025000 {
		t.Fatalf("позиция должна быть с НДС: %+v", item)
	}
	if order.Phone != "+375291234567" {
		t.Fatalf("телефон не нормализован: %q", order.Phone)
	}

	select {
	case number := <-notifier.ch:
		if number != order.Number {
			t.Fatalf("уведомление о %q, ожидался %q", number, order.Number)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("уведомление не отправлено")
	}
}

func TestOrderCreateCollisionRetry(t *testing.T) {
	orders := &fakeOrderRepo{collideTimes: 2}
	uc := buildOrderUC(t, orders, nil)

	order, err := uc.Create(context.Background(), validCustomer(),
		domain.Coordinates{Lat: 54.1, Lon: 28.1}, validItems())
	if err != nil {
		t.Fatalf("Create c retry: %v", err)
	}
	if orders.calls != 3 {
		t.Fatalf("вызовов Create=%d, ожидается 3 (2 коллизии + успех)", orders.calls)
	}
	if len(orders.created) != 1 || orders.created[0].Number != order.Number {
		t.Fatalf("сохранён только успешный заказ: %+v", orders.created)
	}
}

func TestOrderCreateValidation(t *testing.T) {
	orders := &fakeOrderRepo{}
	uc := buildOrderUC(t, orders, nil)

	customer := validCustomer()
	customer.Email = "no-at"

	_, err := uc.Create(context.Background(), customer,
		domain.Coordinates{Lat: 54.1, Lon: 28.1}, validItems())
	var validationErr *domain.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("ожидался *domain.ValidationError, получено %v", err)
	}
	if _, ok := validationErr.Fields["customer.email"]; !ok {
		t.Fatalf("details без customer.email: %v", validationErr.Fields)
	}
	if orders.calls != 0 {
		t.Fatal("заказ не должен сохраняться при ошибке валидации")
	}
}

func TestOrderCreateNoOrderWithoutRoute(t *testing.T) {
	// Ошибка внешнего API → заказ не создаётся, «ложной» цены нет (§15, §40).
	orders := &fakeOrderRepo{}
	product := &mockProductRepo2{byID: map[int64]domain.Product{
		1: {ID: 1, Name: "Плитка", SizeMM: "80x80x50", PcsPerM2: 121,
			WeightPerM2: 123, PriceBYNMinor: 220000, IsActive: true},
	}}
	cartUC := NewCartUsecase(product, seedVAT())
	deliveryUC := NewDeliveryUsecase(cartUC, &stubTariffRepo2{
		tariffs: []domain.DeliveryTariff{
			{ID: 2, Name: "До 5 т", MaxWeightKg: 5000, BaseRateMinor: 10000, PerKmRateMinor: 150, IsActive: true},
		},
	}, &stubRouter2{err: &platform.UnavailableError{Service: "osrm"}}, domain.Coordinates{Lat: 54.2279, Lon: 28.5050})
	uc := NewOrderUsecase(deliveryUC, orders, nil)

	_, err := uc.Create(context.Background(), validCustomer(),
		domain.Coordinates{Lat: 54.1, Lon: 28.1}, validItems())
	var unavailable *platform.UnavailableError
	if !errors.As(err, &unavailable) || unavailable.Service != "osrm" {
		t.Fatalf("ожидался UnavailableError(osrm), получено %v", err)
	}
	if orders.calls != 0 {
		t.Fatal("заказ не должен сохраняться при недоступности маршрута")
	}
}

func TestOrderNotifyErrorDoesNotBlockCreate(t *testing.T) {
	orders := &fakeOrderRepo{}
	notifier := &chanNotifier{err: errors.New("smtp down"), delay: 300 * time.Millisecond}
	uc := buildOrderUC(t, orders, notifier)

	start := time.Now()
	_, err := uc.Create(context.Background(), validCustomer(),
		domain.Coordinates{Lat: 54.1, Lon: 28.1}, validItems())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("ответ завис на уведомлении: %v", elapsed)
	}
}

// stubWarehouseSettingsUC — настройки склада для самовывоза (D-030).
type stubWarehouseSettingsUC struct {
	settings domain.Settings
	err      error
}

func (s *stubWarehouseSettingsUC) Get(context.Context) (domain.Settings, error) {
	if s.err != nil {
		return domain.Settings{}, s.err
	}
	return s.settings, nil
}

// buildPickupUC — usecase с подключёнными настройками склада; router управляет «доступностью OSRM».
func buildPickupUC(t *testing.T, orders *fakeOrderRepo, router *stubRouter2) *OrderUsecase {
	t.Helper()
	product := &mockProductRepo2{byID: map[int64]domain.Product{
		1: {ID: 1, Name: "Плитка 80x80x50", SizeMM: "80x80x50", PcsPerM2: 121,
			WeightPerM2: 123, PriceBYNMinor: 220000, IsActive: true},
	}}
	cartUC := NewCartUsecase(product, seedVAT())
	deliveryUC := NewDeliveryUsecase(cartUC, &stubTariffRepo2{
		tariffs: []domain.DeliveryTariff{
			{ID: 2, Name: "До 5 т", MaxWeightKg: 5000, BaseRateMinor: 10000, PerKmRateMinor: 150, IsActive: true, SortOrder: 20},
		},
	}, router, domain.Coordinates{Lat: 54.2279, Lon: 28.5050})
	uc := NewOrderUsecase(deliveryUC, orders, nil)
	uc.now = func() time.Time { return time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC) }
	return uc.WithWarehouseSettings(&stubWarehouseSettingsUC{settings: domain.Settings{
		WarehouseLat: 54.2279, WarehouseLon: 28.5050, WarehouseAddress: "г. Борисов, ул. Складская, 1",
	}})
}

// TestOrderCreatePickupWithoutOSRM — самовывоз (D-030): адрес/координаты не нужны, OSRM
// не вызывается (даже при его недоступности), доставка 0, адрес/координаты — склада.
func TestOrderCreatePickupWithoutOSRM(t *testing.T) {
	orders := &fakeOrderRepo{}
	uc := buildPickupUC(t, orders, &stubRouter2{err: &platform.UnavailableError{Service: "osrm"}})

	customer := validCustomer()
	customer.Address = "" // для pickup адрес не требуется и игнорируется (D-030)
	order, err := uc.CreateWithMethod(context.Background(), customer,
		domain.Coordinates{}, domain.DeliveryMethodPickup, validItems())
	if err != nil {
		t.Fatalf("CreateWithMethod(pickup): %v", err)
	}

	if order.DeliveryMethod != domain.DeliveryMethodPickup {
		t.Fatalf("delivery_method=%q", order.DeliveryMethod)
	}
	if order.Address != "Самовывоз: г. Борисов, ул. Складская, 1" {
		t.Fatalf("address=%q", order.Address)
	}
	if order.DeliveryLat != 54.2279 || order.DeliveryLon != 28.5050 || order.DistanceKm != 0 {
		t.Fatalf("координаты/дистанция: %v/%v/%v", order.DeliveryLat, order.DeliveryLon, order.DistanceKm)
	}
	if order.ProductsTotalMinor != 3025000 || order.DeliveryTotalMinor != 0 || order.TotalMinor != 3025000 {
		t.Fatalf("суммы pickup (с НДС 10 %%): %d/%d/%d", order.ProductsTotalMinor, order.DeliveryTotalMinor, order.TotalMinor)
	}
	if order.TotalWeightKg != 1537.5 || len(order.Items) != 1 || order.Items[0].Quantity != 1513 {
		t.Fatalf("вес/снапшот: %v %+v", order.TotalWeightKg, order.Items)
	}
	if len(orders.created) != 1 {
		t.Fatalf("сохранено заказов=%d", len(orders.created))
	}
}

// TestOrderCreateInvalidDeliveryMethod — неизвестный способ → 400 без обращения к БД (D-030).
func TestOrderCreateInvalidDeliveryMethod(t *testing.T) {
	orders := &fakeOrderRepo{}
	uc := buildPickupUC(t, orders, &stubRouter2{distanceMeters: 10420})

	_, err := uc.CreateWithMethod(context.Background(), validCustomer(),
		domain.Coordinates{Lat: 54.1, Lon: 28.1}, domain.DeliveryMethod("courier"), validItems())
	var validationErr *domain.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("ожидался *domain.ValidationError, получено %v", err)
	}
	if _, ok := validationErr.Fields["delivery_method"]; !ok {
		t.Fatalf("details без delivery_method: %v", validationErr.Fields)
	}
	if orders.calls != 0 {
		t.Fatal("заказ не должен сохраняться при неверном способе получения")
	}
}

// TestOrderCreatePickupWithoutSettings — без источника настроек склада самовывоз невозможен (500).
func TestOrderCreatePickupWithoutSettings(t *testing.T) {
	orders := &fakeOrderRepo{}
	uc := buildPickupUC(t, orders, &stubRouter2{distanceMeters: 10420})
	uc.warehouseSettings = nil

	customer := validCustomer()
	customer.Address = ""
	_, err := uc.CreateWithMethod(context.Background(), customer,
		domain.Coordinates{}, domain.DeliveryMethodPickup, validItems())
	if err == nil {
		t.Fatal("ожидалась ошибка конфигурации (500)")
	}
	if orders.calls != 0 {
		t.Fatal("заказ не должен сохраняться без настроек склада")
	}
}

// TestOrderCreateDeliveryAddressRequired — доставка без адреса → 400 (регресс §9/D-030).
func TestOrderCreateDeliveryAddressRequired(t *testing.T) {
	orders := &fakeOrderRepo{}
	uc := buildPickupUC(t, orders, &stubRouter2{distanceMeters: 10420})

	customer := validCustomer()
	customer.Address = ""
	_, err := uc.CreateWithMethod(context.Background(), customer,
		domain.Coordinates{Lat: 54.1, Lon: 28.1}, domain.DeliveryMethodDelivery, validItems())
	var validationErr *domain.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("ожидался *domain.ValidationError, получено %v", err)
	}
	if _, ok := validationErr.Fields["address"]; !ok {
		t.Fatalf("details без address: %v", validationErr.Fields)
	}
	if orders.calls != 0 {
		t.Fatal("заказ не должен сохраняться без адреса доставки")
	}
}
