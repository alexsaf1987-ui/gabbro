package usecase

import (
	"context"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
)

// ContactUsecase — сценарий формы обратной связи (API.md §5.8): валидация §9
// + сохранение в contact_messages. Намеренно тонкий: защита — в httpapi (rate
// limit, лимит тела) и domain (валидация), что повторяет паттерн отзывов.
type ContactUsecase struct {
	contacts repository.ContactRepository
}

// NewContactUsecase создаёт usecase обратной связи.
func NewContactUsecase(contacts repository.ContactRepository) *ContactUsecase {
	return &ContactUsecase{contacts: contacts}
}

// Create валидирует и сохраняет сообщение; возвращает его с id/created_at.
func (uc *ContactUsecase) Create(ctx context.Context, input domain.ContactInput) (*domain.ContactMessage, error) {
	normalized, validationErr := domain.ValidateContactInput(input)
	if validationErr != nil {
		return nil, validationErr
	}
	message := &domain.ContactMessage{
		Name:    normalized.Name,
		Phone:   normalized.Phone,
		Email:   normalized.Email,
		Message: normalized.Message,
	}
	if err := uc.contacts.Create(ctx, message); err != nil {
		return nil, err
	}
	return message, nil
}

// List — сообщения для админки (§6.24), created_at DESC.
func (uc *ContactUsecase) List(ctx context.Context, page, perPage int) ([]domain.ContactMessage, int, error) {
	return uc.contacts.List(ctx, page, perPage)
}
