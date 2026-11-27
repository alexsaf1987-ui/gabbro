package postgres

import (
	"context"
	"errors"
	"fmt"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// adminDeliveryTariffRepository реализует repository.AdminDeliveryTariffRepository (§2.9).
type adminDeliveryTariffRepository struct {
	pool *pgxpool.Pool
}

// NewAdminDeliveryTariffRepository создаёт админ-репозиторий тарифов.
func NewAdminDeliveryTariffRepository(pool *pgxpool.Pool) repository.AdminDeliveryTariffRepository {
	return &adminDeliveryTariffRepository{pool: pool}
}

// List возвращает все тарифы (включая неактивные), сортировка sort_order, id (§6.18).
func (r *adminDeliveryTariffRepository) List(ctx context.Context) ([]domain.DeliveryTariff, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, max_weight_kg, base_rate_minor, per_km_rate_minor, is_active, sort_order
		FROM delivery_tariffs
		ORDER BY sort_order ASC, id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list admin delivery tariffs: %w", err)
	}
	defer rows.Close()

	var tariffs []domain.DeliveryTariff
	for rows.Next() {
		var t domain.DeliveryTariff
		if err := rows.Scan(
			&t.ID, &t.Name, &t.MaxWeightKg, &t.BaseRateMinor, &t.PerKmRateMinor, &t.IsActive, &t.SortOrder,
		); err != nil {
			return nil, fmt.Errorf("scan admin delivery tariff: %w", err)
		}
		tariffs = append(tariffs, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return tariffs, nil
}

// GetByID возвращает тариф; nil — если его нет.
func (r *adminDeliveryTariffRepository) GetByID(ctx context.Context, id int64) (*domain.DeliveryTariff, error) {
	var t domain.DeliveryTariff
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, max_weight_kg, base_rate_minor, per_km_rate_minor, is_active, sort_order
		FROM delivery_tariffs WHERE id = $1::bigint
	`, id).Scan(&t.ID, &t.Name, &t.MaxWeightKg, &t.BaseRateMinor, &t.PerKmRateMinor, &t.IsActive, &t.SortOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get admin delivery tariff: %w", err)
	}
	return &t, nil
}

// Create создаёт тариф и заполняет ID.
func (r *adminDeliveryTariffRepository) Create(ctx context.Context, tariff *domain.DeliveryTariff) error {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO delivery_tariffs (name, max_weight_kg, base_rate_minor, per_km_rate_minor, is_active, sort_order)
		VALUES ($1::varchar(100), $2::numeric(10,1), $3::bigint, $4::bigint, $5::boolean, $6::integer)
		RETURNING id
	`, tariff.Name, tariff.MaxWeightKg, tariff.BaseRateMinor, tariff.PerKmRateMinor,
		tariff.IsActive, tariff.SortOrder).Scan(&tariff.ID)
	if err != nil {
		return fmt.Errorf("create delivery tariff: %w", err)
	}
	return nil
}

// Update обновляет тариф; ErrTariffNotFound — если его нет.
func (r *adminDeliveryTariffRepository) Update(ctx context.Context, tariff *domain.DeliveryTariff) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE delivery_tariffs SET
			name = $1::varchar(100), max_weight_kg = $2::numeric(10,1),
			base_rate_minor = $3::bigint, per_km_rate_minor = $4::bigint,
			is_active = $5::boolean, sort_order = $6::integer
		WHERE id = $7::bigint
	`, tariff.Name, tariff.MaxWeightKg, tariff.BaseRateMinor, tariff.PerKmRateMinor,
		tariff.IsActive, tariff.SortOrder, tariff.ID)
	if err != nil {
		return fmt.Errorf("update delivery tariff: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return repository.ErrTariffNotFound
	}
	return nil
}

// Delete удаляет тариф; ErrTariffNotFound — если его нет.
// Исторические заказы не затрагиваются: тарифы в них не хранятся (снапшоты, §6.21).
func (r *adminDeliveryTariffRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM delivery_tariffs WHERE id = $1::bigint`, id)
	if err != nil {
		return fmt.Errorf("delete delivery tariff: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return repository.ErrTariffNotFound
	}
	return nil
}
