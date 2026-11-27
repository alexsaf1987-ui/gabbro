package usecase

import (
	"context"
	"fmt"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform"
	"gabbro/backend/internal/repository"
)

// DeliveryUsecase — серверный расчёт доставки (§13–§14, D-004):
// пересчёт корзины по БД → выбор минимального подходящего активного тарифа →
// маршрут через platform.Router (OSRM) → стоимость доставки и итог.
// Клиент не передаёт ни тариф, ни стоимость — подмена невозможна (§40).
type DeliveryUsecase struct {
	cart      *CartUsecase
	tariffs   repository.DeliveryTariffRepository
	router    platform.Router
	warehouse domain.Coordinates
	// warehouseSettings — источник координат склада (настройки §5.9, D-005/D-052);
	// nil — используется только env-конфиг (совместимость и тесты).
	warehouseSettings WarehouseSettings
}

// NewDeliveryUsecase создаёт usecase расчёта доставки.
func NewDeliveryUsecase(
	cart *CartUsecase,
	tariffs repository.DeliveryTariffRepository,
	router platform.Router,
	warehouse domain.Coordinates,
) *DeliveryUsecase {
	return &DeliveryUsecase{cart: cart, tariffs: tariffs, router: router, warehouse: warehouse}
}

// WithWarehouseSettings подключает источник координат склада — настройки §5.9 (D-005/D-052).
// Смена координат в админке влияет на маршрут без перезапуска backend.
func (uc *DeliveryUsecase) WithWarehouseSettings(settings WarehouseSettings) *DeliveryUsecase {
	uc.warehouseSettings = settings
	return uc
}

// warehouseCoordinates — точка А маршрута: координаты из настроек §5.9 (D-052),
// fallback — env-конфиг (D-005), если источник не подключён, настройки недоступны
// или координаты невалидны (сайт продолжает считать доставку).
func (uc *DeliveryUsecase) warehouseCoordinates(ctx context.Context) domain.Coordinates {
	if uc.warehouseSettings == nil {
		return uc.warehouse
	}
	settings, err := uc.warehouseSettings.Get(ctx)
	if err != nil {
		return uc.warehouse
	}
	coords := domain.Coordinates{Lat: settings.WarehouseLat, Lon: settings.WarehouseLon}
	if !coords.IsValid() {
		return uc.warehouse
	}
	return coords
}

// CartSummary пересчитывает корзину по БД без тарифа и маршрута — для самовывоза
// (D-030): OSRM/Nominatim не вызываются, доставка не считается.
func (uc *DeliveryUsecase) CartSummary(ctx context.Context, items []domain.CartItemInput) (*domain.CartSummary, error) {
	return uc.cart.Recalculate(ctx, items)
}

// Quote считает доставку для позиций корзины и точки назначения (API.md §5.4).
// Порядок: валидация координат → пересчёт корзины → тарифы → проверка веса →
// маршрут (внешний вызов только если вес допустим) → стоимость.
func (uc *DeliveryUsecase) Quote(
	ctx context.Context,
	items []domain.CartItemInput,
	destination domain.Coordinates,
) (*domain.DeliveryQuote, error) {
	if !destination.IsValid() {
		return nil, &domain.ValidationError{
			Fields: map[string]string{"destination": "Некорректные координаты доставки"},
		}
	}

	summary, err := uc.cart.Recalculate(ctx, items)
	if err != nil {
		return nil, err
	}

	tariffs, err := uc.tariffs.ListActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("тарифы доставки: %w", err)
	}

	tariff, ok := domain.SelectTariff(tariffs, summary.TotalWeightKg)
	if !ok {
		// Перегруз: стандартный расчёт невозможен, внешний сервис не вызывается (§14).
		return nil, &domain.OverweightError{
			TotalWeightKg: summary.TotalWeightKg,
			MaxWeightKg:   domain.MaxTariffWeight(tariffs),
		}
	}

	route, err := uc.router.Route(ctx, uc.warehouseCoordinates(ctx), destination)
	if err != nil {
		return nil, err
	}
	centiKm := domain.DistanceCentiKm(route.DistanceMeters)
	if centiKm < 0 {
		return nil, &platform.UnavailableError{Service: "osrm"}
	}

	return &domain.DeliveryQuote{
		Cart:               summary,
		DistanceKm:         float64(centiKm) / 100,
		Tariff:             *tariff,
		DeliveryTotalMinor: domain.CalcDeliveryTotalMinor(tariff.BaseRateMinor, tariff.PerKmRateMinor, centiKm),
		RouteGeometry:      route.Geometry,
	}, nil
}
