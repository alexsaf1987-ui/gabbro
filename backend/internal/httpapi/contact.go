package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/usecase"
)

// Лимит POST /api/contact — 5/час/IP (API.md §8).
const contactRateLimitPerHour = 5

// contactRequest — тело POST /api/contact (§5.8).
type contactRequest struct {
	Name    string  `json:"name"`
	Phone   string  `json:"phone"`
	Email   *string `json:"email"`
	Message string  `json:"message"`
}

// handleCreateContact — POST /api/contact (§5.8, §20): JSON, MaxBytesReader (413),
// валидация §9 (400 с details), rate limit 5/час (429) → 201 {id}.
func handleCreateContact(uc *usecase.ContactUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 32<<10)

		var req contactRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				writeError(w, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE",
					"Размер запроса превышает допустимый", map[string]any{"max_bytes": 32 << 10})
				return
			}
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректный JSON", nil)
			return
		}

		message, err := uc.Create(r.Context(), domain.ContactInput{
			Name:    req.Name,
			Phone:   req.Phone,
			Email:   req.Email,
			Message: req.Message,
		})
		if err != nil {
			var validationErr *domain.ValidationError
			if errors.As(err, &validationErr) {
				details := make(map[string]any, len(validationErr.Fields))
				for field, message := range validationErr.Fields {
					details[field] = message
				}
				writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные", details)
				return
			}
			slog.Error("contact create", "error", err)
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
			return
		}

		slog.Info("сообщение обратной связи", "contact_id", message.ID)
		writeJSON(w, http.StatusCreated, map[string]any{"id": message.ID})
	}
}

// contactMessageDTO — сообщение для админки (API.md §6.24).
type contactMessageDTO struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Phone     string  `json:"phone"`
	Email     *string `json:"email"`
	Message   string  `json:"message"`
	CreatedAt string  `json:"created_at"`
}

func mapContactMessageToDTO(m domain.ContactMessage) contactMessageDTO {
	return contactMessageDTO{
		ID:        m.ID,
		Name:      m.Name,
		Phone:     m.Phone,
		Email:     m.Email,
		Message:   m.Message,
		CreatedAt: m.CreatedAt.UTC().Format(time.RFC3339),
	}
}

// handleListContactMessages — GET /api/admin/contact-messages (§6.24) под
// adminAuth + requireSameOrigin: пагинация, created_at DESC.
func handleListContactMessages(uc *usecase.ContactUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, perPage, ok := parsePagination(w, r)
		if !ok {
			return
		}
		items, total, err := uc.List(r.Context(), page, perPage)
		if err != nil {
			slog.Error("list contact messages", "error", err)
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
			return
		}
		dtos := make([]contactMessageDTO, len(items))
		for i, m := range items {
			dtos[i] = mapContactMessageToDTO(m)
		}
		writeJSON(w, http.StatusOK, paginatedResponse(dtos, total, page, perPage))
	}
}
