package repository

import (
	"context"

	"gabbro/backend/internal/domain"
)

// DashboardRepository — порт статистики admin-dashboard (API.md §6.4).
type DashboardRepository interface {
	// Stats возвращает счётчики и 5 последних заказов.
	Stats(ctx context.Context) (*domain.DashboardStats, error)
}
