package usecase

import (
	"context"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
)

// AdminDashboardUsecase — статистика admin-dashboard (API.md §6.4).
type AdminDashboardUsecase struct {
	repo repository.DashboardRepository
}

// NewAdminDashboardUsecase создаёт usecase dashboard.
func NewAdminDashboardUsecase(repo repository.DashboardRepository) *AdminDashboardUsecase {
	return &AdminDashboardUsecase{repo: repo}
}

// Stats возвращает счётчики и 5 последних заказов (§6.4).
func (uc *AdminDashboardUsecase) Stats(ctx context.Context) (*domain.DashboardStats, error) {
	return uc.repo.Stats(ctx)
}
