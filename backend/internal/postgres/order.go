package postgres

import (
	"context"
	"errors"
	"fmt"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// orderRepository реализует repository.OrderRepository (DATABASE.md §2.5/§2.6).
type orderRepository struct {
	pool *pgxpool.Pool
}

// NewOrderRepository создаёт репозиторий заказов.
func NewOrderRepository(pool *pgxpool.Pool) repository.OrderRepository {
	return &orderRepository{pool: pool}
}

// Create сохраняет заказ и позиции (снапшот) в одной транзакции (API.md §5.5, §17).
// Коллизия order_number → repository.ErrOrderNumberCollision (retry в usecase).
func (r *orderRepository) Create(ctx context.Context, order *domain.Order) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin order tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	comment := order.Comment
	err = tx.QueryRow(ctx, `
		INSERT INTO orders (
			order_number, customer_name, phone, email, address,
			delivery_lat, delivery_lon, distance_km, total_weight_kg,
			products_total_minor, delivery_total_minor, total_minor, currency,
			comment, status, delivery_method
		)
		VALUES (
			$1::varchar(32), $2::varchar(100), $3::varchar(20), $4::varchar(254), $5::varchar(500),
			$6::numeric(9,6), $7::numeric(9,6), $8::numeric(10,2), $9::numeric(12,3),
			$10::bigint, $11::bigint, $12::bigint, $13::char(3),
			$14::text, $15::varchar(20), $16::varchar(20)
		)
		RETURNING id, created_at, updated_at
	`,
		order.Number, order.CustomerName, order.Phone, order.Email, order.Address,
		order.DeliveryLat, order.DeliveryLon, order.DistanceKm, order.TotalWeightKg,
		order.ProductsTotalMinor, order.DeliveryTotalMinor, order.TotalMinor, order.Currency,
		comment, string(order.Status), string(order.DeliveryMethod),
	).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		if isOrderNumberCollision(err) {
			return repository.ErrOrderNumberCollision
		}
		return fmt.Errorf("insert order: %w", err)
	}

	for _, item := range order.Items {
		if _, err := tx.Exec(ctx, `
			INSERT INTO order_items (
				order_id, product_id, product_name, size_mm, pcs_per_m2, weight_per_m2,
				area_m2, quantity, unit_price_minor, line_total_minor, weight_kg
			)
			VALUES (
				$1::bigint, $2::bigint, $3::varchar(200), $4::varchar(50), $5::integer, $6::numeric(12,3),
				$7::numeric(12,3), $8::integer, $9::bigint, $10::bigint, $11::numeric(12,3)
			)
		`,
			order.ID, item.ProductID, item.ProductName, item.SizeMM, item.PcsPerM2, item.WeightPerM2,
			item.AreaM2, item.Quantity, item.UnitPriceMinor, item.LineTotalMinor, item.WeightKg,
		); err != nil {
			return fmt.Errorf("insert order item: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit order tx: %w", err)
	}
	return nil
}

// GetByID возвращает заказ с позициями; nil, nil — если не найден.
func (r *orderRepository) GetByID(ctx context.Context, id int64) (*domain.Order, error) {
	return r.getOne(ctx, `WHERE o.id = $1`, id)
}

// GetByNumber возвращает заказ с позициями по номеру; nil, nil — если не найден.
func (r *orderRepository) GetByNumber(ctx context.Context, number string) (*domain.Order, error) {
	return r.getOne(ctx, `WHERE o.order_number = $1`, number)
}

func (r *orderRepository) getOne(ctx context.Context, where string, arg any) (*domain.Order, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT
			o.id, o.order_number, o.customer_name, o.phone, o.email, o.address,
			o.delivery_lat, o.delivery_lon, o.distance_km, o.total_weight_kg,
			o.products_total_minor, o.delivery_total_minor, o.total_minor, o.currency,
			o.comment, o.status, o.delivery_method, o.cancelled_from, o.created_at, o.updated_at
		FROM orders o
		`+where, arg)

	var order domain.Order
	var comment *string
	var status string
	var deliveryMethod string
	var cancelledFrom *string
	err := row.Scan(
		&order.ID, &order.Number, &order.CustomerName, &order.Phone, &order.Email, &order.Address,
		&order.DeliveryLat, &order.DeliveryLon, &order.DistanceKm, &order.TotalWeightKg,
		&order.ProductsTotalMinor, &order.DeliveryTotalMinor, &order.TotalMinor, &order.Currency,
		&comment, &status, &deliveryMethod, &cancelledFrom, &order.CreatedAt, &order.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan order: %w", err)
	}
	order.Comment = comment
	order.Status = domain.OrderStatus(status)
	order.DeliveryMethod = domain.DeliveryMethod(deliveryMethod)
	if cancelledFrom != nil {
		from := domain.OrderStatus(*cancelledFrom)
		order.CancelledFrom = &from
	}

	order.Items, err = r.listItems(ctx, order.ID)
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) listItems(ctx context.Context, orderID int64) ([]domain.OrderItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT product_id, product_name, size_mm, pcs_per_m2, weight_per_m2,
		       area_m2, quantity, unit_price_minor, line_total_minor, weight_kg
		FROM order_items
		WHERE order_id = $1
		ORDER BY id ASC
	`, orderID)
	if err != nil {
		return nil, fmt.Errorf("list order items: %w", err)
	}
	defer rows.Close()

	var items []domain.OrderItem
	for rows.Next() {
		var item domain.OrderItem
		if err := rows.Scan(
			&item.ProductID, &item.ProductName, &item.SizeMM, &item.PcsPerM2, &item.WeightPerM2,
			&item.AreaM2, &item.Quantity, &item.UnitPriceMinor, &item.LineTotalMinor, &item.WeightKg,
		); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return items, nil
}

// isOrderNumberCollision — ошибка Postgres 23505 по уникальному индексу order_number.
func isOrderNumberCollision(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "orders_order_number_key"
}
