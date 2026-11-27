package postgres

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// reviewRepository реализует repository.ReviewRepository и AdminReviewRepository
// (DATABASE.md §2.7/§2.8).
type reviewRepository struct {
	pool *pgxpool.Pool
}

// NewReviewRepository создаёт репозиторий отзывов.
func NewReviewRepository(pool *pgxpool.Pool) *reviewRepository {
	return &reviewRepository{pool: pool}
}

// ListApproved — только approved, created_at DESC (§5.6), с фотографиями и общим числом.
func (r *reviewRepository) ListApproved(ctx context.Context, page, perPage int) ([]domain.Review, int, error) {
	return r.list(ctx, "approved", page, perPage)
}

// List — отзывы по статусу ("" — без фильтра), created_at DESC (§6.15); status пусто → все.
func (r *reviewRepository) List(ctx context.Context, status string, page, perPage int) ([]domain.Review, int, error) {
	return r.list(ctx, status, page, perPage)
}

const reviewSelect = `
	SELECT
		r.id, r.name, r.phone, r.rating, r.text, r.status, r.created_at, r.moderated_at,
		rp.id, rp.file_path, rp.mime_type, rp.size_bytes
	FROM reviews r
	LEFT JOIN review_photos rp ON rp.review_id = r.id
`

// list — общий запрос списка: фильтр по status (px), пагинация LIMIT/OFFSET, сортировка
// created_at DESC, id DESC (стабильность при одинаковых created_at).
func (r *reviewRepository) list(ctx context.Context, status string, page, perPage int) ([]domain.Review, int, error) {
	where := ""
	args := make([]any, 0, 1)
	if status != "" {
		args = append(args, status)
		where = "WHERE r.status = $1"
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM reviews r `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count reviews: %w", err)
	}

	limitArgs := append(args, perPage, (page-1)*perPage)
	offset := strconv.Itoa(len(args) + 2)
	rows, err := r.pool.Query(ctx, reviewSelect+where+`
		ORDER BY r.created_at DESC, r.id DESC
		LIMIT $`+strconv.Itoa(len(args)+1)+` OFFSET $`+offset,
		limitArgs...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list reviews: %w", err)
	}
	defer rows.Close()

	reviews, err := scanReviews(rows)
	if err != nil {
		return nil, 0, err
	}
	return reviews, total, nil
}

// GetByID возвращает отзыв с фотографиями; nil — отзыва нет.
func (r *reviewRepository) GetByID(ctx context.Context, id int64) (*domain.Review, error) {
	rows, err := r.pool.Query(ctx, reviewSelect+`WHERE r.id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get review by id: %w", err)
	}
	defer rows.Close()

	reviews, err := scanReviews(rows)
	if err != nil {
		return nil, err
	}
	if len(reviews) == 0 {
		return nil, nil
	}
	return &reviews[0], nil
}

// Create создаёт отзыв (status=pending), заполняет ID/created_at/updated_at.
func (r *reviewRepository) Create(ctx context.Context, review *domain.Review) error {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO reviews (name, phone, rating, text, status)
		VALUES ($1::varchar(100), $2::varchar(20), $3::smallint, $4::text, 'pending')
		RETURNING id, created_at, updated_at
	`,
		review.Name, review.Phone, review.Rating, review.Text,
	).Scan(&review.ID, &review.CreatedAt, &review.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create review: %w", err)
	}
	review.Status = domain.ReviewStatusPending
	return nil
}

// AddPhotos вставляет фотографии отзыва (0…5 шт., DATABASE.md §2.8).
func (r *reviewRepository) AddPhotos(ctx context.Context, reviewID int64, photos []domain.ReviewPhoto) error {
	if len(photos) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, photo := range photos {
		batch.Queue(`
			INSERT INTO review_photos (review_id, file_path, mime_type, size_bytes)
			VALUES ($1::bigint, $2::varchar(300), $3::varchar(100), $4::integer)
			RETURNING id
		`, reviewID, photo.FilePath, photo.MimeType, photo.SizeBytes)
	}
	results := r.pool.SendBatch(ctx, batch)
	defer results.Close()
	for i := range photos {
		if err := results.QueryRow().Scan(&photos[i].ID); err != nil {
			return fmt.Errorf("add review photo %d: %w", i, err)
		}
	}
	return nil
}

// Moderate переводит pending → approved/rejected (API.md §6.16). Отзыв не в pending →
// ErrReviewAlreadyModerated; отсутствует → ErrReviewNotFound.
func (r *reviewRepository) Moderate(ctx context.Context, id int64, status domain.ReviewStatus) (time.Time, error) {
	var moderatedAt time.Time
	err := r.pool.QueryRow(ctx, `
		UPDATE reviews SET
			status = $2::varchar(20), moderated_at = NOW(), updated_at = NOW()
		WHERE id = $1::bigint AND status = 'pending'
		RETURNING moderated_at
	`, id, string(status)).Scan(&moderatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		exists, checkErr := r.exists(ctx, id)
		if checkErr != nil {
			return moderatedAt, checkErr
		}
		if !exists {
			return moderatedAt, repository.ErrReviewNotFound
		}
		return moderatedAt, repository.ErrReviewAlreadyModerated
	}
	if err != nil {
		return moderatedAt, fmt.Errorf("moderate review: %w", err)
	}
	return moderatedAt, nil
}

// Delete удаляет отзыв (каскадно фотографии записи; файлы — best-effort в usecase).
func (r *reviewRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM reviews WHERE id = $1::bigint`, id)
	if err != nil {
		return fmt.Errorf("delete review: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return repository.ErrReviewNotFound
	}
	return nil
}

func (r *reviewRepository) exists(ctx context.Context, id int64) (bool, error) {
	var one int
	if err := r.pool.QueryRow(ctx, `SELECT 1 FROM reviews WHERE id = $1::bigint`, id).Scan(&one); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("check review exists: %w", err)
	}
	return true, nil
}

// scanReviews склеивает строки reviews LEFT JOIN review_photos в срез с группировкой
// фотографий по review_id (обратный порядок фото не важен — сортировка не задаётся).
func scanReviews(rows pgx.Rows) ([]domain.Review, error) {
	var reviews []domain.Review
	var currentID int64
	var currentIdx int = -1

	for rows.Next() {
		var rev domain.Review
		var status string
		var photo domain.ReviewPhoto
		var photoID *int64
		var filePath, mimeType *string
		var sizeBytes *int

		err := rows.Scan(
			&rev.ID, &rev.Name, &rev.Phone, &rev.Rating, &rev.Text, &status,
			&rev.CreatedAt, &rev.ModeratedAt,
			&photoID, &filePath, &mimeType, &sizeBytes,
		)
		if err != nil {
			return nil, fmt.Errorf("scan review: %w", err)
		}
		rev.Status = domain.ReviewStatus(status)

		if photoID != nil {
			photo.ID = *photoID
			photo.FilePath = *filePath
			photo.MimeType = *mimeType
			photo.SizeBytes = *sizeBytes
		}

		if rev.ID != currentID {
			currentID = rev.ID
			if photoID != nil {
				rev.Photos = []domain.ReviewPhoto{photo}
			}
			reviews = append(reviews, rev)
			currentIdx = len(reviews) - 1
		} else if photoID != nil {
			reviews[currentIdx].Photos = append(reviews[currentIdx].Photos, photo)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return reviews, nil
}
