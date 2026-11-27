package repository

import (
	"context"
	"time"

	"gabbro/backend/internal/domain"
)

// AdminRepository — порт администраторов и серверных сессий (§22, DATABASE.md §2.1/§2.2, D-010).
type AdminRepository interface {
	// GetByUsername возвращает админа по логину; nil, nil — если не найден.
	GetByUsername(ctx context.Context, username string) (*domain.Admin, error)
	// CreateSession сохраняет сессию: sessionID — SHA-256 (hex) токена из cookie.
	CreateSession(ctx context.Context, sessionID string, adminID int64, expiresAt time.Time) error
	// GetSession возвращает админа и срок действия сессии; nil — если сессии нет.
	GetSession(ctx context.Context, sessionID string) (*domain.Admin, time.Time, error)
	// TouchSession обновляет last_seen_at (D-010).
	TouchSession(ctx context.Context, sessionID string, seenAt time.Time) error
	// DeleteSession удаляет сессию (logout или истёкшая).
	DeleteSession(ctx context.Context, sessionID string) error
	// DeleteExpiredSessions удаляет все сессии с expires_at <= now.
	DeleteExpiredSessions(ctx context.Context, now time.Time) error
}
