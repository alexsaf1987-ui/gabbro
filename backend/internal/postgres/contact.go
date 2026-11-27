package postgres

import (
	"context"
	"fmt"

	"gabbro/backend/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

// contactRepository реализует repository.ContactRepository (DATABASE.md §2.11).
type contactRepository struct {
	pool *pgxpool.Pool
}

// NewContactRepository создаёт репозиторий сообщений обратной связи.
func NewContactRepository(pool *pgxpool.Pool) *contactRepository {
	return &contactRepository{pool: pool}
}

// Create сохраняет сообщение (§5.8) и заполняет ID/created_at.
func (r *contactRepository) Create(ctx context.Context, message *domain.ContactMessage) error {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO contact_messages (name, phone, email, message)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`,
		message.Name, message.Phone, message.Email, message.Message,
	).Scan(&message.ID, &message.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert contact message: %w", err)
	}
	return nil
}

const contactMessageSelect = `
	SELECT id, name, phone, email, message, created_at
	FROM contact_messages
`

// List — сообщения created_at DESC, id DESC (стабильность), пагинация + total (§6.24).
func (r *contactRepository) List(ctx context.Context, page, perPage int) ([]domain.ContactMessage, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM contact_messages`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count contact messages: %w", err)
	}

	rows, err := r.pool.Query(ctx, contactMessageSelect+`
		ORDER BY created_at DESC, id DESC
		LIMIT $1 OFFSET $2`, perPage, (page-1)*perPage)
	if err != nil {
		return nil, 0, fmt.Errorf("list contact messages: %w", err)
	}
	defer rows.Close()

	items := make([]domain.ContactMessage, 0)
	for rows.Next() {
		var m domain.ContactMessage
		if err := rows.Scan(&m.ID, &m.Name, &m.Phone, &m.Email, &m.Message, &m.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan contact message: %w", err)
		}
		items = append(items, m)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows contact messages: %w", err)
	}
	return items, total, nil
}
