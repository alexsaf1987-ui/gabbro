package usecase

import (
	"context"
	"errors"
	"fmt"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform/filestore"
	"gabbro/backend/internal/repository"
)

// ReviewUsecase — публичные сценарии отзывов (§19, API.md §5.6–5.7): создание
// всегда даёт pending (премодерация), файлы — только по сигнатуре через filestore.
type ReviewUsecase struct {
	reviews repository.ReviewRepository
	store   *filestore.Store
}

// NewReviewUsecase создаёт usecase отзывов.
func NewReviewUsecase(reviews repository.ReviewRepository, store *filestore.Store) *ReviewUsecase {
	return &ReviewUsecase{reviews: reviews, store: store}
}

// Create сохраняет отзыв (status=pending) и фотографии (§5.7). photos — файлы из
// multipart; каждый ≤5 MiB и jpeg/png/webp по сигнатуре (проверка выше, в handler,
// здесь — только сохранение). При ошибке БД сохранённые файлы удаляются best-effort.
func (uc *ReviewUsecase) Create(
	ctx context.Context,
	input domain.ReviewInput,
	photos [][]byte,
) (*domain.Review, error) {
	normalized, validationErr := domain.ValidateReviewInput(input)
	if validationErr != nil {
		return nil, validationErr
	}

	if len(photos) > domain.MaxReviewPhotos {
		return nil, &domain.ValidationError{Fields: map[string]string{
			"photos": fmt.Sprintf("Фотографий: не более %d", domain.MaxReviewPhotos),
		}}
	}

	// Сначала сохраняем файлы (имена uuid.ext в subdir "reviews"), потом пишем в БД.
	saved := make([]filestoreSave, 0, len(photos))
	for _, data := range photos {
		relPath, mimeType, err := uc.store.Save("reviews", data)
		if err != nil {
			uc.cleanupFiles(saved)
			return nil, uc.classifySaveError(err)
		}
		saved = append(saved, filestoreSave{relPath: relPath, mimeType: mimeType, sizeBytes: len(data)})
	}

	review := &domain.Review{
		Name:   normalized.Name,
		Phone:  normalized.Phone,
		Rating: normalized.Rating,
		Text:   normalized.Text,
	}
	if err := uc.reviews.Create(ctx, review); err != nil {
		uc.cleanupFiles(saved)
		return nil, fmt.Errorf("create review: %w", err)
	}

	photoRows := make([]domain.ReviewPhoto, len(saved))
	for i, s := range saved {
		photoRows[i] = domain.ReviewPhoto{FilePath: s.relPath, MimeType: s.mimeType, SizeBytes: s.sizeBytes}
	}
	if err := uc.reviews.AddPhotos(ctx, review.ID, photoRows); err != nil {
		uc.cleanupFiles(saved)
		return nil, fmt.Errorf("add review photos: %w", err)
	}
	return review, nil
}

// ListApproved — страница approved-отзывов для публичного сайта (§5.6).
func (uc *ReviewUsecase) ListApproved(ctx context.Context, page, perPage int) ([]domain.Review, int, error) {
	return uc.reviews.ListApproved(ctx, page, perPage)
}

// filestoreSave — промежуточное описание сохранённого файла (для отката при ошибке).
type filestoreSave struct {
	relPath   string
	mimeType  string
	sizeBytes int
}

func (uc *ReviewUsecase) cleanupFiles(saved []filestoreSave) {
	for _, s := range saved {
		_ = uc.store.Delete(s.relPath) // best-effort (§5.7, §32)
	}
}

// ErrUnsupportedReviewPhoto — проброс из filestore для 415 в httpapi.
var ErrUnsupportedReviewPhoto = errors.New("файл не является изображением")

func (uc *ReviewUsecase) classifySaveError(err error) error {
	if errors.Is(err, filestore.ErrUnsupportedType) {
		return ErrUnsupportedReviewPhoto
	}
	return err
}
