package repository

import (
	"context"

	"gabbro/backend/internal/domain"
)

// ContactRepository — порт сообщений формы обратной связи (API.md §5.8, §6.24).
type ContactRepository interface {
	// Create сохраняет сообщение в contact_messages и заполняет ID/created_at.
	Create(ctx context.Context, message *domain.ContactMessage) error
	// List возвращает сообщения, created_at DESC, с пагинацией и total (§6.24).
	List(ctx context.Context, page, perPage int) ([]domain.ContactMessage, int, error)
}
