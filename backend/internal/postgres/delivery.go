package postgres

import (
	"context"
	"fmt"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

// deliveryTariffRepository реализует repository.DeliveryTariffRepository.
type deliveryTariffRepository struct {
	pool *pgxpool.Pool
}

// NewDeliveryTariffRepository создаёт репозиторий тарифов доставки.
func NewDeliveryTariffRepository(pool *pgxpool.Pool) repository.DeliveryTariffRepository {
	return &deliveryTariffRepository{pool: pool}
}

// ListActive возвращает активные тарифы в порядке выбора транспорта (§4).
func (r *deliveryTariffRepository) ListActive(ctx context.Context) ([]domain.DeliveryTariff, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, max_weight_kg, base_rate_minor, per_km_rate_minor, is_active, sort_order
		FROM delivery_tariffs
		WHERE is_active = TRUE
		ORDER BY max_weight_kg ASC, sort_order ASC, id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list active delivery tariffs: %w", err)
	}
	defer rows.Close()

	var tariffs []domain.DeliveryTariff
	for rows.Next() {
		var t domain.DeliveryTariff
		if err := rows.Scan(
			&t.ID, &t.Name, &t.MaxWeightKg, &t.BaseRateMinor, &t.PerKmRateMinor, &t.IsActive, &t.SortOrder,
		); err != nil {
			return nil, fmt.Errorf("scan delivery tariff: %w", err)
		}
		tariffs = append(tariffs, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return tariffs, nil
}
