package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// adminRepository реализует repository.AdminRepository (DATABASE.md §2.1/§2.2).
type adminRepository struct {
	pool *pgxpool.Pool
}

// NewAdminRepository создаёт репозиторий администраторов и сессий.
func NewAdminRepository(pool *pgxpool.Pool) repository.AdminRepository {
	return &adminRepository{pool: pool}
}

// GetByUsername возвращает админа по логину; nil, nil — если не найден.
func (r *adminRepository) GetByUsername(ctx context.Context, username string) (*domain.Admin, error) {
	var admin domain.Admin
	err := r.pool.QueryRow(ctx,
		`SELECT id, username, password_hash FROM admins WHERE username = $1`, username,
	).Scan(&admin.ID, &admin.Username, &admin.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get admin by username: %w", err)
	}
	return &admin, nil
}

// CreateSession сохраняет сессию (id — SHA-256 hex токена, D-010).
func (r *adminRepository) CreateSession(ctx context.Context, sessionID string, adminID int64, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO admin_sessions (id, admin_id, expires_at, last_seen_at)
		VALUES ($1::char(64), $2::bigint, $3::timestamptz, NOW())
	`, sessionID, adminID, expiresAt)
	if err != nil {
		return fmt.Errorf("create admin session: %w", err)
	}
	return nil
}

// GetSession возвращает админа и expires_at; nil, zero, nil — если сессии нет.
func (r *adminRepository) GetSession(ctx context.Context, sessionID string) (*domain.Admin, time.Time, error) {
	var admin domain.Admin
	var expiresAt time.Time
	err := r.pool.QueryRow(ctx, `
		SELECT a.id, a.username, a.password_hash, s.expires_at
		FROM admin_sessions s
		JOIN admins a ON a.id = s.admin_id
		WHERE s.id = $1::char(64)
	`, sessionID).Scan(&admin.ID, &admin.Username, &admin.PasswordHash, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, time.Time{}, nil
	}
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("get admin session: %w", err)
	}
	return &admin, expiresAt, nil
}

// TouchSession обновляет last_seen_at.
func (r *adminRepository) TouchSession(ctx context.Context, sessionID string, seenAt time.Time) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE admin_sessions SET last_seen_at = $2::timestamptz WHERE id = $1::char(64)`,
		sessionID, seenAt)
	if err != nil {
		return fmt.Errorf("touch admin session: %w", err)
	}
	return nil
}

// DeleteSession удаляет сессию (идемпотентно).
func (r *adminRepository) DeleteSession(ctx context.Context, sessionID string) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM admin_sessions WHERE id = $1::char(64)`, sessionID); err != nil {
		return fmt.Errorf("delete admin session: %w", err)
	}
	return nil
}

// DeleteExpiredSessions удаляет истёкшие сессии.
func (r *adminRepository) DeleteExpiredSessions(ctx context.Context, now time.Time) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM admin_sessions WHERE expires_at <= $1::timestamptz`, now); err != nil {
		return fmt.Errorf("delete expired admin sessions: %w", err)
	}
	return nil
}
