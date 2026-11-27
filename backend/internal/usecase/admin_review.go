package usecase

import (
	"context"
	"fmt"
	"strings"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform/filestore"
	"gabbro/backend/internal/repository"
)

// AdminReviewUsecase — модерация отзывов (§21, API.md §6.15–6.17): approve/reject
// только из pending (иначе 409), удаление — с best-effort удалением файлов.
type AdminReviewUsecase struct {
	reviews repository.AdminReviewRepository
	store   *filestore.Store
}

// NewAdminReviewUsecase создаёт usecase модерации отзывов.
func NewAdminReviewUsecase(reviews repository.AdminReviewRepository, store *filestore.Store) *AdminReviewUsecase {
	return &AdminReviewUsecase{reviews: reviews, store: store}
}

// List отзывов с фильтром по статусу (§6.15): "pending" (default) | "approved" |
// "rejected" | "all" (без фильтра) | "". Неизвестный статус → *ValidationError (400).
func (uc *AdminReviewUsecase) List(
	ctx context.Context,
	status string,
	page, perPage int,
) ([]domain.Review, int, error) {
	status = strings.TrimSpace(status)
	switch status {
	case "", "all":
		status = ""
	case "pending", "approved", "rejected":
	default:
		return nil, 0, &domain.ValidationError{Fields: map[string]string{
			"status": "допустимые значения: pending, approved, rejected, all",
		}}
	}
	return uc.reviews.List(ctx, status, page, perPage)
}

// Moderate применяет действие approve|reject к отзыву (§6.16). Только из pending:
// иначе repository.ErrReviewAlreadyModerated (409); отсутствует → 404.
func (uc *AdminReviewUsecase) Moderate(ctx context.Context, id int64, action string) (*domain.Review, error) {
	var status domain.ReviewStatus
	switch strings.TrimSpace(action) {
	case "approve":
		status = domain.ReviewStatusApproved
	case "reject":
		status = domain.ReviewStatusRejected
	default:
		return nil, &domain.ValidationError{Fields: map[string]string{
			"action": "допустимые значения: approve, reject",
		}}
	}

	review, err := uc.reviews.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get review for moderation: %w", err)
	}
	if review == nil {
		return nil, repository.ErrReviewNotFound
	}
	if review.Status != domain.ReviewStatusPending {
		return nil, repository.ErrReviewAlreadyModerated
	}

	moderatedAt, err := uc.reviews.Moderate(ctx, id, status)
	if err != nil {
		return nil, err
	}
	review.Status = status
	review.ModeratedAt = &moderatedAt
	return review, nil
}

// Delete удаляет отзыв и его фотографии (записи — каскадно, файлы — best-effort §6.17).
func (uc *AdminReviewUsecase) Delete(ctx context.Context, id int64) error {
	review, err := uc.reviews.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if review == nil {
		return repository.ErrReviewNotFound
	}
	if err := uc.reviews.Delete(ctx, id); err != nil {
		return err
	}
	for _, photo := range review.Photos {
		_ = uc.store.Delete(photo.FilePath) // best-effort (§6.17)
	}
	return nil
}
