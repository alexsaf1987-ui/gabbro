package postgres

import (
	"context"
	"fmt"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

// dashboardRepository реализует repository.DashboardRepository (API.md §6.4).
type dashboardRepository struct {
	pool *pgxpool.Pool
}

// NewDashboardRepository создаёт репозиторий статистики dashboard.
func NewDashboardRepository(pool *pgxpool.Pool) repository.DashboardRepository {
	return &dashboardRepository{pool: pool}
}

// Stats возвращает счётчики dashboard и 5 последних заказов (§6.4).
func (r *dashboardRepository) Stats(ctx context.Context) (*domain.DashboardStats, error) {
	stats := &domain.DashboardStats{}
	if err := r.pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM orders WHERE status = 'new'),
			(SELECT count(*) FROM reviews WHERE status = 'pending'),
			(SELECT count(*) FROM products WHERE is_active = TRUE),
			(SELECT count(*) FROM orders)
	`).Scan(&stats.NewOrders, &stats.PendingReviews, &stats.ActiveProducts, &stats.TotalOrders); err != nil {
		return nil, fmt.Errorf("dashboard counts: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, order_number, customer_name, phone, total_minor, status, created_at
		FROM orders
		ORDER BY created_at DESC, id DESC
		LIMIT 5
	`)
	if err != nil {
		return nil, fmt.Errorf("dashboard recent orders: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var summary domain.OrderSummary
		var status string
		if err := rows.Scan(
			&summary.ID, &summary.Number, &summary.CustomerName, &summary.Phone,
			&summary.TotalMinor, &status, &summary.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan recent order: %w", err)
		}
		summary.Status = domain.OrderStatus(status)
		stats.RecentOrders = append(stats.RecentOrders, summary)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return stats, nil
}
