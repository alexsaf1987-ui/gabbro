package postgres

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// adminOrderRepository реализует repository.AdminOrderRepository (DATABASE.md §2.5).
type adminOrderRepository struct {
	pool *pgxpool.Pool
}

// NewAdminOrderRepository создаёт админ-репозиторий заказов.
func NewAdminOrderRepository(pool *pgxpool.Pool) repository.AdminOrderRepository {
	return &adminOrderRepository{pool: pool}
}

// List возвращает краткие строки заказов: фильтр status (§7) + q
// по номеру/имени/телефону/email, сортировка created_at DESC (§6.12).
func (r *adminOrderRepository) List(ctx context.Context, filter repository.OrderFilter) ([]domain.OrderSummary, int, error) {
	where := make([]string, 0, 2)
	args := []any{}
	if filter.Status != "" {
		args = append(args, filter.Status)
		where = append(where, "o.status = $"+strconv.Itoa(len(args)))
	}
	if query := strings.TrimSpace(filter.Query); query != "" {
		args = append(args, "%"+query+"%")
		where = append(where, fmt.Sprintf(
			"(o.order_number ILIKE $%d OR o.customer_name ILIKE $%d OR o.phone ILIKE $%d OR o.email ILIKE $%d)",
			len(args), len(args), len(args), len(args)))
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = "WHERE " + strings.Join(where, " AND ")
	}

	var total int
	if err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM orders o `+whereSQL, args...,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count admin orders: %w", err)
	}

	args = append(args, filter.PerPage, (filter.Page-1)*filter.PerPage)
	rows, err := r.pool.Query(ctx, `
		SELECT o.id, o.order_number, o.customer_name, o.phone, o.total_minor, o.status, o.created_at
		FROM orders o
		`+whereSQL+`
		ORDER BY o.created_at DESC, o.id DESC
		LIMIT $`+strconv.Itoa(len(args)-1)+` OFFSET $`+strconv.Itoa(len(args)),
		args...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list admin orders: %w", err)
	}
	defer rows.Close()

	var items []domain.OrderSummary
	for rows.Next() {
		var summary domain.OrderSummary
		var status string
		if err := rows.Scan(
			&summary.ID, &summary.Number, &summary.CustomerName, &summary.Phone,
			&summary.TotalMinor, &status, &summary.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan admin order: %w", err)
		}
		summary.Status = domain.OrderStatus(status)
		items = append(items, summary)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows error: %w", err)
	}
	return items, total, nil
}

// UpdateStatus меняет статус заказа и возвращает новый updated_at (§6.14).
// Переход в cancelled запоминает прежний статус в cancelled_from (D-040);
// при прочих переходах колонка не трогается.
func (r *adminOrderRepository) UpdateStatus(ctx context.Context, id int64, status domain.OrderStatus) (time.Time, error) {
	var updatedAt time.Time
	err := r.pool.QueryRow(ctx, `
		UPDATE orders SET
			cancelled_from = CASE
				WHEN $2::varchar(20) = 'cancelled' THEN status
				ELSE cancelled_from
			END,
			status = $2::varchar(20)
		WHERE id = $1::bigint
		RETURNING updated_at
	`, id, string(status)).Scan(&updatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, repository.ErrOrderNotFound
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("update order status: %w", err)
	}
	return updatedAt, nil
}

// Restore возвращает отменённый заказ в target и очищает cancelled_from (D-040),
// возвращая новый updated_at (§6.14.1). Условие status='cancelled' в WHERE —
// защита от гонки: если заказ уже не отменён, вернётся ErrOrderNotFound.
func (r *adminOrderRepository) Restore(ctx context.Context, id int64, target domain.OrderStatus) (time.Time, error) {
	var updatedAt time.Time
	err := r.pool.QueryRow(ctx, `
		UPDATE orders SET status = $2::varchar(20), cancelled_from = NULL
		WHERE id = $1::bigint AND status = 'cancelled'
		RETURNING updated_at
	`, id, string(target)).Scan(&updatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, repository.ErrOrderNotFound
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("restore order: %w", err)
	}
	return updatedAt, nil
}
