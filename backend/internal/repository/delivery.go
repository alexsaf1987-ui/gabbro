package repository

import (
	"context"
	"errors"

	"gabbro/backend/internal/domain"
)

// ErrTariffNotFound — тариф не существует (404, API.md §6.20/§6.21).
var ErrTariffNotFound = errors.New("тариф не найден")

// DeliveryTariffRepository — порт доступа к тарифам доставки (§14, D-005).
type DeliveryTariffRepository interface {
	// ListActive возвращает только активные тарифы (is_active = TRUE),
	// отсортированные по max_weight_kg, sort_order, id.
	ListActive(ctx context.Context) ([]domain.DeliveryTariff, error)
}

// AdminDeliveryTariffRepository — порт админ-CRUD тарифов (§21, API.md §6.18–6.21).
type AdminDeliveryTariffRepository interface {
	// List возвращает все тарифы, сортировка sort_order ASC, id ASC (§6.18).
	List(ctx context.Context) ([]domain.DeliveryTariff, error)
	// GetByID возвращает тариф; nil — если его нет.
	GetByID(ctx context.Context, id int64) (*domain.DeliveryTariff, error)
	// Create создаёт тариф, заполняет ID.
	Create(ctx context.Context, tariff *domain.DeliveryTariff) error
	// Update обновляет тариф; ErrTariffNotFound — если его нет.
	Update(ctx context.Context, tariff *domain.DeliveryTariff) error
	// Delete удаляет тариф; ErrTariffNotFound — если его нет.
	Delete(ctx context.Context, id int64) error
}
