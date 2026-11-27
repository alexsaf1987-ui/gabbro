package repository

import (
	"context"
	"errors"
	"time"

	"gabbro/backend/internal/domain"
)

// ErrReviewNotFound — отзыв не существует (404).
var ErrReviewNotFound = errors.New("отзыв не найден")

// ErrReviewAlreadyModerated — отзыв уже проверен (pending-only, 409 CONFLICT §6.16).
var ErrReviewAlreadyModerated = errors.New("отзыв уже промодерирован")

// ReviewRepository — порт публичных сценариев отзывов (API.md §5.6–5.7).
type ReviewRepository interface {
	// ListApproved возвращает только approved, created_at DESC, с фотографиями; total — число approved.
	ListApproved(ctx context.Context, page, perPage int) ([]domain.Review, int, error)
	// Create создаёт отзыв (status=pending) и заполняет ID/created_at.
	Create(ctx context.Context, review *domain.Review) error
	// AddPhotos привязывает фотографии к отзыву (review_photos, DATABASE.md §2.8).
	AddPhotos(ctx context.Context, reviewID int64, photos []domain.ReviewPhoto) error
}

// AdminReviewRepository — порт модерации (API.md §6.15–6.17).
type AdminReviewRepository interface {
	// GetByID возвращает отзыв с фотографиями; ErrReviewNotFound — если его нет.
	GetByID(ctx context.Context, id int64) (*domain.Review, error)
	// List возвращает отзывы по статусу ("" — без фильтра) с фотографиями, created_at DESC;
	// status — одно из pending/approved/rejected/all (нормализуется в usecase).
	List(ctx context.Context, status string, page, perPage int) ([]domain.Review, int, error)
	// Moderate переводит отзыв pending → approved/rejected и возвращает moderated_at.
	// ErrReviewAlreadyModerated — статус уже не pending; ErrReviewNotFound — отзыва нет.
	Moderate(ctx context.Context, id int64, status domain.ReviewStatus) (time.Time, error)
	// Delete удаляет отзыв (каскадно review_photos); ErrReviewNotFound — если его нет.
	Delete(ctx context.Context, id int64) error
}
