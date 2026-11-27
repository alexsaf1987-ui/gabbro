package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"gabbro/backend/internal/usecase"
)

// adminReviewDTO — отзыв в админке (API.md §6.15), включая телефон и moderated_at.
type adminReviewDTO struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Phone       string           `json:"phone"`
	Rating      int              `json:"rating"`
	Text        string           `json:"text"`
	Status      string           `json:"status"`
	Photos      []reviewPhotoDTO `json:"photos"`
	CreatedAt   string           `json:"created_at"`
	ModeratedAt *string          `json:"moderated_at"`
}

func mapAdminReviewToDTO(r domain.Review) adminReviewDTO {
	var moderatedAt *string
	if r.ModeratedAt != nil {
		formatted := r.ModeratedAt.UTC().Format(time.RFC3339)
		moderatedAt = &formatted
	}
	return adminReviewDTO{
		ID:          r.ID,
		Name:        r.Name,
		Phone:       r.Phone,
		Rating:      r.Rating,
		Text:        r.Text,
		Status:      string(r.Status),
		Photos:      mapReviewPhotos(r.Photos),
		CreatedAt:   r.CreatedAt.UTC().Format(time.RFC3339),
		ModeratedAt: moderatedAt,
	}
}

// handleAdminReviewsList — GET /api/admin/reviews?status=&page=&per_page= (§6.15):
// все статусы; default — pending; status=all — без фильтра. Сортировка created_at DESC.
func handleAdminReviewsList(uc *usecase.AdminReviewUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, perPage, ok := parsePagination(w, r)
		if !ok {
			return
		}
		status := strings.TrimSpace(r.URL.Query().Get("status"))
		if status == "" {
			status = "pending" // default по контракту §6.15
		}

		reviews, total, err := uc.List(r.Context(), status, page, perPage)
		if err != nil {
			writeAdminReviewError(w, err)
			return
		}
		items := make([]adminReviewDTO, len(reviews))
		for i, review := range reviews {
			items[i] = mapAdminReviewToDTO(review)
		}
		writeJSON(w, http.StatusOK, paginatedResponse(items, total, page, perPage))
	}
}

// adminReviewActionRequest — тело PATCH /api/admin/reviews/{id} (§6.16).
type adminReviewActionRequest struct {
	Action string `json:"action"`
}

// handleAdminReviewModerate — PATCH /api/admin/reviews/{id} (§6.16):
// approve|reject только из pending; иначе 409 CONFLICT {"reason":"already_moderated"}.
func handleAdminReviewModerate(uc *usecase.AdminReviewUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		var req adminReviewActionRequest
		if err := decodeJSONBody(w, r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные запроса", nil)
			return
		}
		review, err := uc.Moderate(r.Context(), id, req.Action)
		if err != nil {
			writeAdminReviewError(w, err)
			return
		}
		var moderatedAt *string
		if review.ModeratedAt != nil {
			formatted := review.ModeratedAt.UTC().Format(time.RFC3339)
			moderatedAt = &formatted
		}
		slog.Info("отзыв промодерирован", "review_id", review.ID, "status", review.Status, "admin_id", adminID(r))
		writeJSON(w, http.StatusOK, map[string]any{
			"id": review.ID, "status": string(review.Status), "moderated_at": moderatedAt,
		})
	}
}

// handleAdminReviewDelete — DELETE /api/admin/reviews/{id} → 204 (§6.17);
// каскадно photos; файлы удаляются best-effort в usecase.
func handleAdminReviewDelete(uc *usecase.AdminReviewUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		if err := uc.Delete(r.Context(), id); err != nil {
			writeAdminReviewError(w, err)
			return
		}
		slog.Info("отзыв удалён", "review_id", id, "admin_id", adminID(r))
		w.WriteHeader(http.StatusNoContent)
	}
}

// writeAdminReviewError — маппинг ошибок модерации (§6.15–6.17).
func writeAdminReviewError(w http.ResponseWriter, err error) {
	var validationErr *domain.ValidationError
	if errors.As(err, &validationErr) {
		details := make(map[string]any, len(validationErr.Fields))
		for field, message := range validationErr.Fields {
			details[field] = message
		}
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные", details)
		return
	}
	switch {
	case errors.Is(err, repository.ErrReviewNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Отзыв не найден", nil)
	case errors.Is(err, repository.ErrReviewAlreadyModerated):
		writeError(w, http.StatusConflict, "CONFLICT", "Отзыв уже промодерирован",
			map[string]any{"reason": "already_moderated"})
	default:
		slog.Error("admin reviews", "error", err)
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
	}
}
