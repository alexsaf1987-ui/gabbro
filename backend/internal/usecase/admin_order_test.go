package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
)

// Restore — заглушка AdminOrderRepository для fakeAdminOrderRepo (TASK-180):
// записывает цель восстановления в общую карту updated; missing → ErrOrderNotFound.
func (f *fakeAdminOrderRepo) Restore(_ context.Context, id int64, target domain.OrderStatus) (time.Time, error) {
	if f.missing {
		return time.Time{}, repository.ErrOrderNotFound
	}
	if f.updated == nil {
		f.updated = map[int64]domain.OrderStatus{}
	}
	f.updated[id] = target
	return time.Date(2026, 9, 14, 13, 0, 0, 0, time.UTC), nil
}

// TestAdminOrderUsecaseRestore — снятие отмены заказа (D-040, API.md §6.14.1):
// только из cancelled, цель — cancelled_from (NULL → new), окно 30 дней от updated_at;
// при ошибке запись в репозиторий не производится.
func TestAdminOrderUsecaseRestore(t *testing.T) {
	now := time.Date(2026, 9, 18, 12, 0, 0, 0, time.UTC)
	from := func(status domain.OrderStatus) *domain.OrderStatus { return &status }

	cancelledOrder := func(updatedAt time.Time, cancelledFrom *domain.OrderStatus) *domain.Order {
		return &domain.Order{
			ID: 1, Number: "GBR-20260914-AAAAAA", Status: domain.OrderStatusCancelled,
			UpdatedAt: updatedAt, CancelledFrom: cancelledFrom,
		}
	}

	t.Run("cancelled_from=confirmed → возврат в confirmed, поле очищено", func(t *testing.T) {
		repo := &fakeAdminOrderRepo{}
		uc := NewAdminOrderUsecase(repo, &fakeOrderReads{order: cancelledOrder(now.Add(-24*time.Hour), from(domain.OrderStatusConfirmed))})

		order, err := uc.Restore(context.Background(), 1, now)
		if err != nil {
			t.Fatalf("Restore: %v", err)
		}
		if order.Status != domain.OrderStatusConfirmed || order.CancelledFrom != nil {
			t.Fatalf("order=%+v", order)
		}
		if repo.updated[1] != domain.OrderStatusConfirmed {
			t.Fatalf("репозиторий: %v", repo.updated)
		}
	})

	t.Run("cancelled_from=NULL (старый заказ) → new", func(t *testing.T) {
		repo := &fakeAdminOrderRepo{}
		uc := NewAdminOrderUsecase(repo, &fakeOrderReads{order: cancelledOrder(now.Add(-24*time.Hour), nil)})

		order, err := uc.Restore(context.Background(), 1, now)
		if err != nil {
			t.Fatalf("Restore: %v", err)
		}
		if order.Status != domain.OrderStatusNew || order.CancelledFrom != nil {
			t.Fatalf("order=%+v", order)
		}
		if repo.updated[1] != domain.OrderStatusNew {
			t.Fatalf("репозиторий: %v", repo.updated)
		}
	})

	t.Run("не cancelled → ValidationError reason=not_cancelled, без записи", func(t *testing.T) {
		for _, status := range []domain.OrderStatus{
			domain.OrderStatusNew, domain.OrderStatusConfirmed, domain.OrderStatusInProgress, domain.OrderStatusCompleted,
		} {
			repo := &fakeAdminOrderRepo{}
			order := cancelledOrder(now.Add(-time.Hour), from(domain.OrderStatusConfirmed))
			order.Status = status
			uc := NewAdminOrderUsecase(repo, &fakeOrderReads{order: order})

			_, err := uc.Restore(context.Background(), 1, now)
			var validationErr *domain.ValidationError
			if !errors.As(err, &validationErr) || validationErr.Fields["reason"] != "not_cancelled" {
				t.Fatalf("статус %s: err=%v, ожидается ValidationError{reason:not_cancelled}", status, err)
			}
			if len(repo.updated) != 0 {
				t.Fatalf("статус %s: запись произведена: %v", status, repo.updated)
			}
		}
	})

	t.Run("окно истекло → ValidationError reason=restore_window_expired, без записи", func(t *testing.T) {
		repo := &fakeAdminOrderRepo{}
		uc := NewAdminOrderUsecase(repo, &fakeOrderReads{
			order: cancelledOrder(now.Add(-(30*24*time.Hour + time.Second)), from(domain.OrderStatusConfirmed)),
		})

		_, err := uc.Restore(context.Background(), 1, now)
		var validationErr *domain.ValidationError
		if !errors.As(err, &validationErr) || validationErr.Fields["reason"] != "restore_window_expired" {
			t.Fatalf("err=%v, ожидается ValidationError{reason:restore_window_expired}", err)
		}
		if len(repo.updated) != 0 {
			t.Fatalf("запись произведена: %v", repo.updated)
		}
	})

	t.Run("ровно 30 дней → ещё можно", func(t *testing.T) {
		repo := &fakeAdminOrderRepo{}
		uc := NewAdminOrderUsecase(repo, &fakeOrderReads{
			order: cancelledOrder(now.Add(-30*24*time.Hour), from(domain.OrderStatusInProgress)),
		})

		order, err := uc.Restore(context.Background(), 1, now)
		if err != nil || order.Status != domain.OrderStatusInProgress {
			t.Fatalf("order=%+v err=%v", order, err)
		}
	})

	t.Run("заказ не найден → ErrOrderNotFound", func(t *testing.T) {
		uc := NewAdminOrderUsecase(&fakeAdminOrderRepo{}, &fakeOrderReads{order: nil})
		if _, err := uc.Restore(context.Background(), 1, now); !errors.Is(err, repository.ErrOrderNotFound) {
			t.Fatalf("err=%v, ожидается ErrOrderNotFound", err)
		}
	})
}

// TestAdminOrderUsecaseUpdateStatusCancelledFrom — отмена запоминает прежний статус (D-040).
func TestAdminOrderUsecaseUpdateStatusCancelledFrom(t *testing.T) {
	repo := &fakeAdminOrderRepo{}
	uc := NewAdminOrderUsecase(repo, &fakeOrderReads{order: &domain.Order{
		ID: 1, Number: "GBR-20260914-AAAAAA", Status: domain.OrderStatusConfirmed,
	}})

	order, err := uc.UpdateStatus(context.Background(), 1, "cancelled")
	if err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}
	if order.Status != domain.OrderStatusCancelled {
		t.Fatalf("status=%s", order.Status)
	}
	if order.CancelledFrom == nil || *order.CancelledFrom != domain.OrderStatusConfirmed {
		t.Fatalf("cancelled_from=%v, ожидается confirmed", order.CancelledFrom)
	}

	// Обычный переход cancelled_from не заполняет.
	repo2 := &fakeAdminOrderRepo{}
	uc2 := NewAdminOrderUsecase(repo2, &fakeOrderReads{order: &domain.Order{
		ID: 1, Number: "GBR-20260914-AAAAAA", Status: domain.OrderStatusNew,
	}})
	next, err := uc2.UpdateStatus(context.Background(), 1, "confirmed")
	if err != nil || next.CancelledFrom != nil {
		t.Fatalf("next=%+v err=%v", next, err)
	}
}
