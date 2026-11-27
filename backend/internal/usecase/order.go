package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform"
	"gabbro/backend/internal/repository"
)

// maxOrderNumberAttempts — попытки генерации order_number при коллизии (API.md §5.5).
const maxOrderNumberAttempts = 5

// OrderUsecase — оформление заказа (§16–18, API.md §5.5): валидация полей §9 →
// серверный пересчёт корзины и доставки (D-004) → снапшот цен (§17) → персистенция
// orders+order_items одной транзакцией → асинхронное уведомление админу (§18).
type OrderUsecase struct {
	delivery          *DeliveryUsecase
	orders            repository.OrderRepository
	notifier          platform.Notifier
	warehouseSettings WarehouseSettings
	now               func() time.Time
	maxTries          int
}

// WarehouseSettings — источник адреса/координат склада для самовывоза (D-030);
// реализуется usecase.AdminSettingsUsecase (те же данные, что отдаёт GET /api/settings/public §5.9).
type WarehouseSettings interface {
	Get(ctx context.Context) (domain.Settings, error)
}

// NewOrderUsecase создаёт usecase оформления заказа. notifier может быть nil (тесты).
func NewOrderUsecase(
	delivery *DeliveryUsecase,
	orders repository.OrderRepository,
	notifier platform.Notifier,
) *OrderUsecase {
	return &OrderUsecase{
		delivery: delivery,
		orders:   orders,
		notifier: notifier,
		now:      time.Now,
		maxTries: maxOrderNumberAttempts,
	}
}

// WithWarehouseSettings подключает источник настроек склада — нужен для `delivery_method= "pickup"` (D-030).
func (uc *OrderUsecase) WithWarehouseSettings(settings WarehouseSettings) *OrderUsecase {
	uc.warehouseSettings = settings
	return uc
}

// Create оформляет заказ способом «доставка» (совместимость с §5.5 без `delivery_method`).
func (uc *OrderUsecase) Create(
	ctx context.Context,
	customer domain.OrderCustomer,
	destination domain.Coordinates,
	items []domain.CartItemInput,
) (*domain.Order, error) {
	return uc.CreateWithMethod(ctx, customer, destination, domain.DeliveryMethodDelivery, items)
}

// CreateWithMethod оформляет заказ с выбором способа получения (API.md §5.5, D-030).
// delivery: `address` 5…500 и `destination` обязательны, OSRM вызывается, суммы как раньше.
// pickup: адрес/координаты не требуются и игнорируются; OSRM/Nominatim не вызываются;
// адрес и координаты склада — из настроек (§5.9), `distance_km=0`, доставка 0.
// Ошибки внешнего API доходят до клиента как 502 — заказ не создаётся (§15, §40).
func (uc *OrderUsecase) CreateWithMethod(
	ctx context.Context,
	customer domain.OrderCustomer,
	destination domain.Coordinates,
	method domain.DeliveryMethod,
	items []domain.CartItemInput,
) (*domain.Order, error) {
	if !method.IsValid() {
		return nil, &domain.ValidationError{
			Fields: map[string]string{"delivery_method": "Способ получения: delivery или pickup"},
		}
	}

	var order *domain.Order
	switch method {
	case domain.DeliveryMethodPickup:
		validated, validationErr := domain.ValidateCustomerFor(customer, false)
		if validationErr != nil {
			return nil, validationErr
		}
		summary, err := uc.delivery.CartSummary(ctx, items)
		if err != nil {
			return nil, err
		}
		warehouse, err := uc.pickupWarehouse(ctx)
		if err != nil {
			return nil, err
		}

		order = &domain.Order{
			CustomerName:       validated.Name,
			Phone:              validated.Phone,
			Email:              validated.Email,
			Address:            "Самовывоз: " + warehouse.WarehouseAddress,
			DeliveryLat:        warehouse.WarehouseLat,
			DeliveryLon:        warehouse.WarehouseLon,
			DistanceKm:         0,
			TotalWeightKg:      summary.TotalWeightKg,
			ProductsTotalMinor: summary.ProductsTotalMinor,
			DeliveryTotalMinor: 0,
			TotalMinor:         summary.ProductsTotalMinor,
			Currency:           "BYN",
			Comment:            validated.Comment,
			Status:             domain.OrderStatusNew,
			DeliveryMethod:     domain.DeliveryMethodPickup,
		}
		for _, line := range summary.Lines {
			order.Items = append(order.Items, domain.OrderItemFromCartLine(line))
		}

	default: // domain.DeliveryMethodDelivery
		validated, validationErr := domain.ValidateCustomer(customer)
		if validationErr != nil {
			return nil, validationErr
		}
		quote, err := uc.delivery.Quote(ctx, items, destination)
		if err != nil {
			return nil, err
		}

		order = &domain.Order{
			CustomerName:       validated.Name,
			Phone:              validated.Phone,
			Email:              validated.Email,
			Address:            validated.Address,
			DeliveryLat:        destination.Lat,
			DeliveryLon:        destination.Lon,
			DistanceKm:         quote.DistanceKm,
			TotalWeightKg:      quote.Cart.TotalWeightKg,
			ProductsTotalMinor: quote.Cart.ProductsTotalMinor,
			DeliveryTotalMinor: quote.DeliveryTotalMinor,
			TotalMinor:         quote.TotalMinor(),
			Currency:           "BYN",
			Comment:            validated.Comment,
			Status:             domain.OrderStatusNew,
			DeliveryMethod:     domain.DeliveryMethodDelivery,
		}
		for _, line := range quote.Cart.Lines {
			order.Items = append(order.Items, domain.OrderItemFromCartLine(line))
		}
	}

	var lastErr error
	for attempt := 0; attempt < uc.maxTries; attempt++ {
		number, err := domain.GenerateOrderNumber(uc.now())
		if err != nil {
			return nil, fmt.Errorf("генерация номера заказа: %w", err)
		}
		order.Number = number

		if err := uc.orders.Create(ctx, order); err != nil {
			lastErr = err
			if errors.Is(err, repository.ErrOrderNumberCollision) {
				slog.Warn("коллизия номера заказа, повтор", "order_number", number, "attempt", attempt+1)
				continue
			}
			return nil, fmt.Errorf("создание заказа: %w", err)
		}
		uc.notify(order)
		return order, nil
	}
	return nil, fmt.Errorf("не удалось сгенерировать уникальный номер заказа: %w", lastErr)
}

// pickupWarehouse возвращает адрес/координаты склада для самовывоза (D-030):
// источник — настройки (§5.9), без них самовывоз невозможен (500, конфигурационная ошибка).
func (uc *OrderUsecase) pickupWarehouse(ctx context.Context) (domain.Settings, error) {
	if uc.warehouseSettings == nil {
		return domain.Settings{}, fmt.Errorf("самовывоз: источник настроек склада не сконфигурирован (D-030)")
	}
	settings, err := uc.warehouseSettings.Get(ctx)
	if err != nil {
		return domain.Settings{}, fmt.Errorf("самовывоз: настройки склада: %w", err)
	}
	if settings.WarehouseAddress == "" {
		return domain.Settings{}, fmt.Errorf("самовывоз: адрес склада не задан в настройках")
	}
	return settings, nil
}

// notify отправляет уведомление администратору асинхронно (§18): временная ошибка почты
// не должна блокировать сохранение заказа и ответ клиенту; ошибки логируются.
func (uc *OrderUsecase) notify(order *domain.Order) {
	if uc.notifier == nil {
		return
	}
	go func() {
		defer func() {
			if v := recover(); v != nil {
				slog.Error("паника в уведомлении о заказе", "order_number", order.Number, "panic", v)
			}
		}()
		if err := uc.notifier.SendOrderNotification(order); err != nil {
			slog.Error("уведомление о заказе не отправлено", "order_number", order.Number, "error", err)
		}
	}()
}
