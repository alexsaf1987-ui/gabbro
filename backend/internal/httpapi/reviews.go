package httpapi

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform/filestore"
	"gabbro/backend/internal/usecase"
)

// Лимит POST /api/reviews — 5/час/IP (API.md §8).
const reviewRateLimitPerHour = 5

// reviewPhotoDTO — фотография отзыва в ответах (API.md §5.6/§6.15).
type reviewPhotoDTO struct {
	ID  int64  `json:"id"`
	URL string `json:"url"`
}

// publicReviewDTO — элемент GET /api/reviews (§5.6): без телефона (публично).
type publicReviewDTO struct {
	ID        int64            `json:"id"`
	Name      string           `json:"name"`
	Rating    int              `json:"rating"`
	Text      string           `json:"text"`
	Photos    []reviewPhotoDTO `json:"photos"`
	CreatedAt string           `json:"created_at"`
}

func mapPublicReviewToDTO(r domain.Review) publicReviewDTO {
	return publicReviewDTO{
		ID:        r.ID,
		Name:      r.Name,
		Rating:    r.Rating,
		Text:      r.Text,
		Photos:    mapReviewPhotos(r.Photos),
		CreatedAt: r.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func mapReviewPhotos(photos []domain.ReviewPhoto) []reviewPhotoDTO {
	out := make([]reviewPhotoDTO, len(photos))
	for i, p := range photos {
		out[i] = reviewPhotoDTO{ID: p.ID, URL: "/uploads/" + p.FilePath}
	}
	return out
}

// handleListReviews — GET /api/reviews (§5.6): только approved, created_at DESC, пагинация.
func handleListReviews(uc *usecase.ReviewUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, perPage, ok := parsePagination(w, r)
		if !ok {
			return
		}
		reviews, total, err := uc.ListApproved(r.Context(), page, perPage)
		if err != nil {
			slog.Error("list reviews", "error", err)
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
			return
		}
		items := make([]publicReviewDTO, len(reviews))
		for i, review := range reviews {
			items[i] = mapPublicReviewToDTO(review)
		}
		writeJSON(w, http.StatusOK, paginatedResponse(items, total, page, perPage))
	}
}

// handleCreateReview — POST /api/reviews (§5.7, §19–20): multipart-форма
// (name, phone, rating, text, photos[] 0…5 файлов ≤5 MiB, jpeg/png/webp по сигнатуре).
// Новый отзыв всегда pending — публикуется только после approve.
func handleCreateReview(uc *usecase.ReviewUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 5 файлов по ≤5 MiB + поля: верхняя граница multipart-тела.
		r.Body = http.MaxBytesReader(w, r.Body, 5*filestore.MaxReviewPhotoBytes+(4<<20))
		if err := r.ParseMultipartForm(8 << 20); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				writeError(w, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE",
					"Размер запроса превышает допустимый", nil)
				return
			}
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректный multipart-запрос", nil)
			return
		}

		rating, err := strconv.Atoi(strings.TrimSpace(r.FormValue("rating")))
		if err != nil {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные",
				map[string]any{"rating": "целое число от 1 до 5"})
			return
		}

		// photos[] — 0…5 файлов; каждый читается с лимитом MaxReviewPhotoBytes+1.
		fileHeaders := r.MultipartForm.File["photos[]"]
		if len(fileHeaders) > domain.MaxReviewPhotos {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные",
				map[string]any{"photos": "не более 5 фотографий"})
			return
		}
		photos := make([][]byte, 0, len(fileHeaders))
		for _, fh := range fileHeaders {
			file, err := fh.Open()
			if err != nil {
				writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Не удалось прочитать файл", nil)
				return
			}
			data, readErr := io.ReadAll(io.LimitReader(file, filestore.MaxReviewPhotoBytes+1))
			_ = file.Close()
			if readErr != nil {
				writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Не удалось прочитать файл", nil)
				return
			}
			if int64(len(data)) > filestore.MaxReviewPhotoBytes {
				writeError(w, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE",
					"Размер файла превышает допустимый", map[string]any{"max_bytes": filestore.MaxReviewPhotoBytes})
				return
			}
			if _, ok := filestore.DetectImageMIME(data); !ok {
				writeError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE",
					"Недопустимый тип файла", map[string]any{"allowed": filestore.AllowedImageMIMEs})
				return
			}
			photos = append(photos, data)
		}

		review, err := uc.Create(r.Context(), domain.ReviewInput{
			Name:   r.FormValue("name"),
			Phone:  r.FormValue("phone"),
			Rating: rating,
			Text:   r.FormValue("text"),
		}, photos)
		if err != nil {
			writeReviewError(w, err)
			return
		}
		slog.Info("отзыв создан", "review_id", review.ID, "photos", len(photos))
		writeJSON(w, http.StatusCreated, map[string]any{"id": review.ID, "status": string(review.Status)})
	}
}

// writeReviewError — маппинг ошибок POST /api/reviews (API.md §5.7: 400/413/415/429/500).
func writeReviewError(w http.ResponseWriter, err error) {
	var validationErr *domain.ValidationError
	if errors.As(err, &validationErr) {
		details := make(map[string]any, len(validationErr.Fields))
		for field, message := range validationErr.Fields {
			details[field] = message
		}
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные", details)
		return
	}
	if errors.Is(err, usecase.ErrUnsupportedReviewPhoto) {
		writeError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE",
			"Недопустимый тип файла", map[string]any{"allowed": filestore.AllowedImageMIMEs})
		return
	}
	slog.Error("reviews", "error", err)
	writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
}
