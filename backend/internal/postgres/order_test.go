package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"gabbro/backend/internal/testhelper"
	"gabbro/backend/internal/usecase"
)

// orderStubRouter — управляемый маршрут (OSRM) для интеграционного оформления заказа.
type orderStubRouter struct {
	distanceMeters float64
}

func (s *orderStubRouter) Route(context.Context, domain.Coordinates, domain.Coordinates) (domain.RouteResult, error) {
	return domain.RouteResult{DistanceMeters: s.distanceMeters}, nil
}

// TestOrderRepositoryIntegration — создание/чтение заказа, снапшот цен, коллизия
// номера, каскад — против реальной PostgreSQL (§39 Integration, §40).
func TestOrderRepositoryIntegration(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)
	testhelper.TruncateTables(ctx, t, pool, "delivery_tariffs", "orders", "product_images", "products")

	if _, err := pool.Exec(ctx, `
		INSERT INTO products (id, name, size_mm, pcs_per_m2, weight_per_m2, price_byn_minor, description, is_active)
		VALUES (1, 'Плитка 80x80x50', '80x80x50', 121, 123.000, 220000, 'Пример §5.4', true)
	`); err != nil {
		t.Fatalf("insert product: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO delivery_tariffs (id, name, max_weight_kg, base_rate_minor, per_km_rate_minor, is_active, sort_order)
		VALUES (2, 'До 5 т', 5000.0, 10000, 150, true, 20)
	`); err != nil {
		t.Fatalf("insert tariff: %v", err)
	}

	tariffRepo := NewDeliveryTariffRepository(pool)
	// Самовывоз (D-030) и ставка НДС (D-039) читаются из настроек — заполняем 9 ключей.
	settingsRepo := NewSettingsRepository(pool)
	for key, value := range map[string]any{
		"company_name":      "Габбро-диабаз",
		"contact_phone":     "+375 (29) 123-45-67",
		"contact_email":     "sales@gabbro.by",
		"contact_address":   "г. Борисов, ул. Складская, 1",
		"messengers":        []any{},
		"warehouse_lat":     54.2279,
		"warehouse_lon":     28.5050,
		"warehouse_address": "г. Борисов, ул. Складская, 1",
		"vat_rate_percent":  10,
	} {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("json %s: %v", key, err)
		}
		if err := settingsRepo.Upsert(ctx, key, raw); err != nil {
			t.Fatalf("upsert %s: %v", key, err)
		}
	}
	settingsUC := usecase.NewAdminSettingsUsecase(settingsRepo)
	cartUC := usecase.NewCartUsecase(NewProductRepository(pool), settingsUC)
	deliveryUC := usecase.NewDeliveryUsecase(
		cartUC, tariffRepo, &orderStubRouter{distanceMeters: 10420},
		domain.Coordinates{Lat: 54.2279, Lon: 28.5050},
	)
	repo := NewOrderRepository(pool)
	orderUC := usecase.NewOrderUsecase(deliveryUC, repo, nil).WithWarehouseSettings(settingsUC)

	customer := domain.OrderCustomer{
		Name:    "Иван Петров",
		Phone:   "+375 (29) 123-45-67",
		Email:   "ivan@example.com",
		Address: "г. Минск, ул. Примерная, 10",
		Comment: strPtr("Позвонить за час"),
	}
	destination := domain.Coordinates{Lat: 54.123456, Lon: 28.654321}
	items := []domain.CartItemInput{{ProductID: 1, AreaM2: 12.5}}

	createOrder := func(t *testing.T) *domain.Order {
		t.Helper()
		order, err := orderUC.Create(ctx, customer, destination, items)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		return order
	}

	t.Run("создание и чтение по номеру/id (пример §5.4/§5.5)", func(t *testing.T) {
		order := createOrder(t)
		if !domain.IsValidOrderNumber(order.Number) {
			t.Fatalf("номер: %q", order.Number)
		}
		if order.ID == 0 || order.CreatedAt.IsZero() || order.UpdatedAt.IsZero() {
			t.Fatalf("id/таймстампы не заполнены: %+v", order)
		}

		got, err := repo.GetByNumber(ctx, order.Number)
		if err != nil || got == nil {
			t.Fatalf("GetByNumber: %v (nil=%v)", err, got == nil)
		}
		assertOrder(t, got, order)

		byID, err := repo.GetByID(ctx, order.ID)
		if err != nil || byID == nil {
			t.Fatalf("GetByID: %v (nil=%v)", err, byID == nil)
		}
		assertOrder(t, byID, order)
	})

	t.Run("снапшот: изменение цены не меняет оформленный заказ (§17, §40)", func(t *testing.T) {
		order := createOrder(t)

		if _, err := pool.Exec(ctx, `UPDATE products SET price_byn_minor = 9999 WHERE id = 1`); err != nil {
			t.Fatalf("update price: %v", err)
		}
		t.Cleanup(func() {
			_, _ = pool.Exec(ctx, `UPDATE products SET price_byn_minor = 220000 WHERE id = 1`)
		})

		got, err := repo.GetByNumber(ctx, order.Number)
		if err != nil {
			t.Fatalf("GetByNumber: %v", err)
		}
		if got.Items[0].UnitPriceMinor != 242000 || got.Items[0].LineTotalMinor != 3025000 {
			t.Fatalf("снапшот цены изменился: %+v", got.Items[0])
		}

		// Новый заказ — уже по актуальной цене из БД (§16): 9999 + 10 %% = 10999 за м².
		next := createOrder(t)
		if next.Items[0].UnitPriceMinor != 10999 || next.Items[0].LineTotalMinor != 137488 {
			t.Fatalf("новый заказ по актуальной цене: %+v", next.Items[0])
		}
	})

	t.Run("коллизия order_number → ErrOrderNumberCollision, транзакция откатывается", func(t *testing.T) {
		first := &domain.Order{
			Number: "GBR-20260914-ABC123", CustomerName: "А", Phone: "+375291234567",
			Email: "a@b.c", Address: "г. Минск, ул. А, 1", DeliveryLat: 54, DeliveryLon: 28,
			DistanceKm: 1, TotalWeightKg: 1, ProductsTotalMinor: 1, DeliveryTotalMinor: 1,
			TotalMinor: 2, Currency: "BYN", Status: domain.OrderStatusNew,
			DeliveryMethod: domain.DeliveryMethodDelivery,
		}
		if err := repo.Create(ctx, first); err != nil {
			t.Fatalf("Create: %v", err)
		}

		again := *first
		err := repo.Create(ctx, &again)
		if !errors.Is(err, repository.ErrOrderNumberCollision) {
			t.Fatalf("ожидался ErrOrderNumberCollision, получено %v", err)
		}
		var count int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM orders WHERE order_number = $1`, first.Number).Scan(&count); err != nil {
			t.Fatalf("count: %v", err)
		}
		if count != 1 {
			t.Fatalf("записей с номером %d, ожидается 1 (транзакция откатилась)", count)
		}
	})

	t.Run("каскад: удаление заказа удаляет позиции", func(t *testing.T) {
		order := createOrder(t)
		if _, err := pool.Exec(ctx, `DELETE FROM orders WHERE id = $1`, order.ID); err != nil {
			t.Fatalf("delete order: %v", err)
		}
		var count int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM order_items WHERE order_id = $1`, order.ID).Scan(&count); err != nil {
			t.Fatalf("count items: %v", err)
		}
		if count != 0 {
			t.Fatalf("order_items=%d, ожидается 0 (ON DELETE CASCADE)", count)
		}
	})

	t.Run("самовывоз (D-030): delivery_method, нулевая доставка, адрес/координаты склада", func(t *testing.T) {
		customer := domain.OrderCustomer{
			Name: "Иван Петров", Phone: "+375 (29) 123-45-67", Email: "ivan@example.com",
		}
		order, err := orderUC.CreateWithMethod(ctx, customer, domain.Coordinates{},
			domain.DeliveryMethodPickup, items)
		if err != nil {
			t.Fatalf("CreateWithMethod(pickup): %v", err)
		}

		stored, err := repo.GetByID(ctx, order.ID)
		if err != nil || stored == nil {
			t.Fatalf("GetByID: %v (nil=%v)", err, stored == nil)
		}
		if stored.DeliveryMethod != domain.DeliveryMethodPickup {
			t.Fatalf("delivery_method=%q", stored.DeliveryMethod)
		}
		if stored.Address != "Самовывоз: г. Борисов, ул. Складская, 1" {
			t.Fatalf("address=%q", stored.Address)
		}
		if stored.DistanceKm != 0 || stored.DeliveryTotalMinor != 0 || stored.TotalMinor != stored.ProductsTotalMinor {
			t.Fatalf("суммы pickup: distance=%v delivery=%d total=%d products=%d",
				stored.DistanceKm, stored.DeliveryTotalMinor, stored.TotalMinor, stored.ProductsTotalMinor)
		}
		if stored.DeliveryLat != 54.2279 || stored.DeliveryLon != 28.5050 {
			t.Fatalf("координаты склада: %v/%v", stored.DeliveryLat, stored.DeliveryLon)
		}
		if len(stored.Items) != 1 || stored.Items[0].Quantity != 1513 || stored.Items[0].LineTotalMinor != 3025000 {
			t.Fatalf("снапшот позиции: %+v", stored.Items)
		}
	})
}

func strPtr(s string) *string { return &s }

func assertOrder(t *testing.T, got, want *domain.Order) {
	t.Helper()
	if got.Number != want.Number || got.ID != want.ID {
		t.Fatalf("ид/номер: %+v / %+v", got, want)
	}
	if got.CustomerName != want.CustomerName || got.Phone != want.Phone ||
		got.Email != want.Email || got.Address != want.Address {
		t.Fatalf("покупатель: %+v / %+v", got, want)
	}
	if got.DeliveryLat != want.DeliveryLat || got.DeliveryLon != want.DeliveryLon {
		t.Fatalf("координаты: %+v / %+v", got, want)
	}
	if got.DistanceKm != want.DistanceKm || got.TotalWeightKg != want.TotalWeightKg {
		t.Fatalf("маршрут/вес: %+v / %+v", got, want)
	}
	if got.DeliveryMethod != want.DeliveryMethod {
		t.Fatalf("способ получения: %q / %q", got.DeliveryMethod, want.DeliveryMethod)
	}
	if got.ProductsTotalMinor != want.ProductsTotalMinor ||
		got.DeliveryTotalMinor != want.DeliveryTotalMinor || got.TotalMinor != want.TotalMinor {
		t.Fatalf("суммы: %+v / %+v", got, want)
	}
	if got.Currency != "BYN" || got.Status != domain.OrderStatusNew {
		t.Fatalf("валюта/статус: %+v", got)
	}
	if got.Comment == nil || *got.Comment != "Позвонить за час" {
		t.Fatalf("комментарий: %v", got.Comment)
	}
	if len(got.Items) != 1 {
		t.Fatalf("items=%d", len(got.Items))
	}
	item := got.Items[0]
	if item.ProductID != 1 || item.Quantity != 1513 || item.WeightKg != 1537.5 ||
		item.UnitPriceMinor != 242000 || item.LineTotalMinor != 3025000 {
		t.Fatalf("позиция-снапшот (с НДС): %+v", item)
	}
	if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Fatal("таймстампы пустые")
	}
}
