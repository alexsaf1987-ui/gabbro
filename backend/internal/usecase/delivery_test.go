package usecase

import (
	"context"
	"errors"
	"math"
	"testing"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform"
)

// fakeTariffRepository — управляемая «БД» тарифов.
type fakeTariffRepository struct {
	tariffs []domain.DeliveryTariff
	err     error
	calls   int
}

func (f *fakeTariffRepository) ListActive(context.Context) ([]domain.DeliveryTariff, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.tariffs, nil
}

// fakeRouter — управляемый OSRM.
type fakeRouter struct {
	distanceMeters float64
	geometry       string
	err            error
	calls          int
	from           domain.Coordinates
	to             domain.Coordinates
}

func (f *fakeRouter) Route(_ context.Context, from, to domain.Coordinates) (domain.RouteResult, error) {
	f.calls++
	f.from, f.to = from, to
	if f.err != nil {
		return domain.RouteResult{}, f.err
	}
	return domain.RouteResult{DistanceMeters: f.distanceMeters, Geometry: f.geometry}, nil
}

var testWarehouse = domain.Coordinates{Lat: 54.2279, Lon: 28.5050}

func seededTariffs() []domain.DeliveryTariff {
	return []domain.DeliveryTariff{
		{ID: 1, Name: "До 1.5 т", MaxWeightKg: 1500, BaseRateMinor: 5000, PerKmRateMinor: 100, IsActive: true, SortOrder: 10},
		{ID: 2, Name: "До 5 т", MaxWeightKg: 5000, BaseRateMinor: 10000, PerKmRateMinor: 150, IsActive: true, SortOrder: 20},
		{ID: 3, Name: "До 20 т", MaxWeightKg: 20000, BaseRateMinor: 20000, PerKmRateMinor: 250, IsActive: true, SortOrder: 30},
	}
}

func newDeliveryUsecase(
	products *fakeProductRepository,
	tariffs *fakeTariffRepository,
	router *fakeRouter,
) *DeliveryUsecase {
	cart := NewCartUsecase(products, seedVAT())
	return NewDeliveryUsecase(cart, tariffs, router, testWarehouse)
}

func TestDeliveryQuoteExample(t *testing.T) {
	ctx := context.Background()
	products := &fakeProductRepository{products: map[int64]domain.Product{1: seedProduct()}}
	tariffs := &fakeTariffRepository{tariffs: seededTariffs()}
	router := &fakeRouter{distanceMeters: 10420, geometry: "_p~iF~ps|U_ulLnnqC"}

	quote, err := newDeliveryUsecase(products, tariffs, router).Quote(
		ctx,
		[]domain.CartItemInput{{ProductID: 1, AreaM2: 12.5}},
		domain.Coordinates{Lat: 54.123456, Lon: 28.654321},
	)
	if err != nil {
		t.Fatalf("Quote: %v", err)
	}

	// D-039: товары 3025000 (с НДС 10 %) + доставка 11563 = 3036563.
	if quote.Cart.ProductsTotalMinor != 3025000 || quote.Cart.TotalWeightKg != 1537.5 {
		t.Fatalf("корзина пересчитана неверно: %+v", quote.Cart)
	}
	if quote.Tariff.ID != 2 || quote.Tariff.Name != "До 5 т" {
		t.Fatalf("тариф=%+v, ожидается id 2 «До 5 т»", quote.Tariff)
	}
	if quote.DistanceKm != 10.42 {
		t.Fatalf("distance_km=%v, ожидается 10.42", quote.DistanceKm)
	}
	if quote.RouteGeometry != "_p~iF~ps|U_ulLnnqC" {
		t.Fatalf("route_geometry=%q, ожидается геометрия из роутера (D-035)", quote.RouteGeometry)
	}
	if quote.DeliveryTotalMinor != 11563 || quote.TotalMinor() != 3036563 {
		t.Fatalf("delivery=%d total=%d, ожидается 11563/3036563 (пример §5.4 с НДС)",
			quote.DeliveryTotalMinor, quote.TotalMinor())
	}
	if router.from != testWarehouse {
		t.Fatalf("точка А=%+v, ожидается склад из конфигурации %+v", router.from, testWarehouse)
	}
	if router.to != (domain.Coordinates{Lat: 54.123456, Lon: 28.654321}) {
		t.Fatalf("точка Б=%+v", router.to)
	}
}

// TestDeliveryQuoteUsesWarehouseFromSettings — точка А маршрута берётся из настроек §5.9 (D-052):
// на демо-профиле «Москва» маршрут считается от московского склада, а не от env-конфига.
func TestDeliveryQuoteUsesWarehouseFromSettings(t *testing.T) {
	ctx := context.Background()
	products := &fakeProductRepository{products: map[int64]domain.Product{1: seedProduct()}}
	tariffs := &fakeTariffRepository{tariffs: seededTariffs()}
	router := &fakeRouter{distanceMeters: 10420}

	uc := newDeliveryUsecase(products, tariffs, router).WithWarehouseSettings(&stubWarehouseSettingsUC{
		settings: domain.Settings{WarehouseLat: 55.7558, WarehouseLon: 37.6173},
	})
	if _, err := uc.Quote(ctx, []domain.CartItemInput{{ProductID: 1, AreaM2: 12.5}},
		domain.Coordinates{Lat: 55.9095, Lon: 37.7339}); err != nil {
		t.Fatalf("Quote: %v", err)
	}
	want := domain.Coordinates{Lat: 55.7558, Lon: 37.6173}
	if router.from != want {
		t.Fatalf("точка А=%+v, ожидается склад из настроек %+v", router.from, want)
	}
}

// TestDeliveryQuoteFallsBackToConfigWarehouse — настройки недоступны или координаты невалидны →
// env-конфиг (D-005/D-052): доставка продолжает считаться, запрос не падает.
func TestDeliveryQuoteFallsBackToConfigWarehouse(t *testing.T) {
	ctx := context.Background()
	products := &fakeProductRepository{products: map[int64]domain.Product{1: seedProduct()}}
	tariffs := &fakeTariffRepository{tariffs: seededTariffs()}

	cases := []struct {
		name     string
		settings *stubWarehouseSettingsUC
	}{
		{"ошибка настроек", &stubWarehouseSettingsUC{err: errors.New("db down")}},
		{"невалидные координаты", &stubWarehouseSettingsUC{settings: domain.Settings{WarehouseLat: 999, WarehouseLon: 999}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router := &fakeRouter{distanceMeters: 10420}
			uc := newDeliveryUsecase(products, tariffs, router).WithWarehouseSettings(tc.settings)
			if _, err := uc.Quote(ctx, []domain.CartItemInput{{ProductID: 1, AreaM2: 12.5}},
				domain.Coordinates{Lat: 54.123456, Lon: 28.654321}); err != nil {
				t.Fatalf("Quote: %v", err)
			}
			if router.from != testWarehouse {
				t.Fatalf("точка А=%+v, ожидается fallback-конфиг %+v", router.from, testWarehouse)
			}
		})
	}
}

func TestDeliveryQuoteRejectsInvalidDestinationBeforeRepository(t *testing.T) {
	ctx := context.Background()
	products := &fakeProductRepository{products: map[int64]domain.Product{1: seedProduct()}}
	tariffs := &fakeTariffRepository{tariffs: seededTariffs()}
	router := &fakeRouter{distanceMeters: 10420}

	invalid := []domain.Coordinates{
		{Lat: math.NaN(), Lon: 0},
		{Lat: 91, Lon: 28},
		{Lat: 54, Lon: 181},
	}
	for _, destination := range invalid {
		_, err := newDeliveryUsecase(products, tariffs, router).Quote(
			ctx, []domain.CartItemInput{{ProductID: 1, AreaM2: 1}}, destination)
		var validationErr *domain.ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("координаты %+v: ожидался *domain.ValidationError, получено %v", destination, err)
		}
		if _, ok := validationErr.Fields["destination"]; !ok {
			t.Fatalf("details без ключа destination: %v", validationErr.Fields)
		}
	}
	if tariffs.calls != 0 || router.calls != 0 {
		t.Fatal("невалидные координаты должны отсекаться до тарифов и внешнего API")
	}
}

func TestDeliveryQuoteOverweightDoesNotCallRouter(t *testing.T) {
	ctx := context.Background()
	products := &fakeProductRepository{products: map[int64]domain.Product{1: seedProduct()}}
	tariffs := &fakeTariffRepository{tariffs: seededTariffs()}
	router := &fakeRouter{distanceMeters: 10420}

	// 100000 м² × 123 кг/м² = 12 300 000 кг — больше самого тяжёлого тарифа (20 т).
	_, err := newDeliveryUsecase(products, tariffs, router).Quote(
		ctx,
		[]domain.CartItemInput{{ProductID: 1, AreaM2: 100000}},
		domain.Coordinates{Lat: 54.123456, Lon: 28.654321},
	)
	var overweight *domain.OverweightError
	if !errors.As(err, &overweight) {
		t.Fatalf("ожидался *domain.OverweightError, получено %v", err)
	}
	if overweight.MaxWeightKg != 20000 {
		t.Fatalf("max_weight_kg=%v, ожидается 20000", overweight.MaxWeightKg)
	}
	if router.calls != 0 {
		t.Fatal("при перегрузе внешний сервис не должен вызываться (§14)")
	}
}

func TestDeliveryQuotePropagatesExternalErrorWithoutPrice(t *testing.T) {
	ctx := context.Background()
	products := &fakeProductRepository{products: map[int64]domain.Product{1: seedProduct()}}
	tariffs := &fakeTariffRepository{tariffs: seededTariffs()}
	router := &fakeRouter{err: &platform.UnavailableError{Service: "osrm"}}

	quote, err := newDeliveryUsecase(products, tariffs, router).Quote(
		ctx,
		[]domain.CartItemInput{{ProductID: 1, AreaM2: 12.5}},
		domain.Coordinates{Lat: 54.123456, Lon: 28.654321},
	)
	if err == nil || quote != nil {
		t.Fatalf("при ошибке OSRM цена не должна возвращаться (quote=%v, err=%v)", quote, err)
	}
	var unavailable *platform.UnavailableError
	if !errors.As(err, &unavailable) || unavailable.Service != "osrm" {
		t.Fatalf("ожидался *platform.UnavailableError{osrm}, получено %v", err)
	}
}

func TestDeliveryQuoteRejectsInvalidRouterDistance(t *testing.T) {
	ctx := context.Background()
	products := &fakeProductRepository{products: map[int64]domain.Product{1: seedProduct()}}
	tariffs := &fakeTariffRepository{tariffs: seededTariffs()}

	for _, distance := range []float64{-1, math.NaN(), math.Inf(1)} {
		router := &fakeRouter{distanceMeters: distance}
		_, err := newDeliveryUsecase(products, tariffs, router).Quote(
			ctx,
			[]domain.CartItemInput{{ProductID: 1, AreaM2: 12.5}},
			domain.Coordinates{Lat: 54.123456, Lon: 28.654321},
		)
		var unavailable *platform.UnavailableError
		if !errors.As(err, &unavailable) || unavailable.Service != "osrm" {
			t.Fatalf("дистанция %v: ожидался *platform.UnavailableError{osrm}, получено %v", distance, err)
		}
	}
}

func TestDeliveryQuoteTariffRepositoryError(t *testing.T) {
	ctx := context.Background()
	products := &fakeProductRepository{products: map[int64]domain.Product{1: seedProduct()}}
	tariffs := &fakeTariffRepository{err: errors.New("db down")}
	router := &fakeRouter{distanceMeters: 10420}

	_, err := newDeliveryUsecase(products, tariffs, router).Quote(
		ctx,
		[]domain.CartItemInput{{ProductID: 1, AreaM2: 12.5}},
		domain.Coordinates{Lat: 54.123456, Lon: 28.654321},
	)
	if err == nil {
		t.Fatal("ожидалась ошибка репозитория тарифов")
	}
	var validationErr *domain.ValidationError
	if errors.As(err, &validationErr) {
		t.Fatal("ошибка БД не должна маскироваться под ошибку валидации")
	}
	if router.calls != 0 {
		t.Fatal("при ошибке тарифов внешний сервис не должен вызываться")
	}
}
