package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
)

// AdminOrderUsecase — админ-заказы (§21, API.md §6.12–6.14).
type AdminOrderUsecase struct {
	orders repository.AdminOrderRepository
	reads  repository.OrderRepository
}

// NewAdminOrderUsecase создаёт usecase админ-заказов.
func NewAdminOrderUsecase(orders repository.AdminOrderRepository, reads repository.OrderRepository) *AdminOrderUsecase {
	return &AdminOrderUsecase{orders: orders, reads: reads}
}

// List заказов с фильтром §6.12. Невалидный статус — *ValidationError (400).
func (uc *AdminOrderUsecase) List(ctx context.Context, filter repository.OrderFilter) ([]domain.OrderSummary, int, error) {
	if filter.Status != "" && !domain.OrderStatus(filter.Status).IsValid() {
		return nil, 0, &domain.ValidationError{Fields: map[string]string{
			"status": "допустимые статусы: new, confirmed, in_progress, completed, cancelled (или пусто)",
		}}
	}
	return uc.orders.List(ctx, filter)
}

// Get возвращает полный заказ (снапшот позиций §6.13); ErrOrderNotFound — если его нет.
func (uc *AdminOrderUsecase) Get(ctx context.Context, id int64) (*domain.Order, error) {
	order, err := uc.reads.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get admin order: %w", err)
	}
	if order == nil {
		return nil, repository.ErrOrderNotFound
	}
	return order, nil
}

// UpdateStatus меняет статус по переходам §7 (здесь — только правила §17):
// новый статус известен, переход допустим из текущего; иначе *ValidationError (400).
func (uc *AdminOrderUsecase) UpdateStatus(ctx context.Context, id int64, next string) (*domain.Order, error) {
	next = strings.TrimSpace(next)
	status := domain.OrderStatus(next)
	if !status.IsValid() {
		return nil, &domain.ValidationError{Fields: map[string]string{
			"status": "допустимые статусы: new, confirmed, in_progress, completed, cancelled",
		}}
	}

	order, err := uc.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !order.Status.CanTransitionTo(status) {
		return nil, &domain.ValidationError{Fields: map[string]string{
			"status": fmt.Sprintf("переход %s → %s запрещён (§17)", order.Status, status),
		}}
	}

	previous := order.Status
	updatedAt, err := uc.orders.UpdateStatus(ctx, id, status)
	if err != nil {
		return nil, err
	}
	order.Status = status
	order.UpdatedAt = updatedAt
	if status == domain.OrderStatusCancelled {
		// D-040: отмена запоминает прежнюю стадию (§6.13/§6.14.1).
		from := previous
		order.CancelledFrom = &from
	}
	return order, nil
}

// Restore возвращает отменённый заказ на прежнюю стадию (D-040, API.md §6.14.1):
// только из cancelled, цель — cancelled_from (при NULL — new), окно 30 дней от updated_at.
// Не cancelled → *ValidationError {"reason":"not_cancelled"}; окно истекло →
// *ValidationError {"reason":"restore_window_expired"}; запись при ошибке не производится.
func (uc *AdminOrderUsecase) Restore(ctx context.Context, id int64, now time.Time) (*domain.Order, error) {
	order, err := uc.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if order.Status != domain.OrderStatusCancelled {
		return nil, &domain.ValidationError{Fields: map[string]string{"reason": "not_cancelled"}}
	}
	target, ok := order.RestoreTarget(now)
	if !ok {
		return nil, &domain.ValidationError{Fields: map[string]string{"reason": "restore_window_expired"}}
	}

	updatedAt, err := uc.orders.Restore(ctx, id, target)
	if err != nil {
		return nil, err
	}
	order.Status = target
	order.CancelledFrom = nil
	order.UpdatedAt = updatedAt
	return order, nil
}
