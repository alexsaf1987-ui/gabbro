package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"gabbro/backend/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

// settingsRepository реализует repository.SettingsRepository (DATABASE.md §2.10).
type settingsRepository struct {
	pool *pgxpool.Pool
}

// NewSettingsRepository создаёт репозиторий настроек.
func NewSettingsRepository(pool *pgxpool.Pool) repository.SettingsRepository {
	return &settingsRepository{pool: pool}
}

// GetAll возвращает все ключи настроек в сыром JSON-виде.
func (r *settingsRepository) GetAll(ctx context.Context) (map[string]json.RawMessage, error) {
	rows, err := r.pool.Query(ctx, `SELECT key, value FROM settings`)
	if err != nil {
		return nil, fmt.Errorf("get settings: %w", err)
	}
	defer rows.Close()

	settings := make(map[string]json.RawMessage)
	for rows.Next() {
		var key string
		var value []byte
		if err := rows.Scan(&key, &value); err != nil {
			return nil, fmt.Errorf("scan setting: %w", err)
		}
		settings[key] = value
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return settings, nil
}

// Upsert сохраняет значение ключа (JSONB).
func (r *settingsRepository) Upsert(ctx context.Context, key string, value []byte) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO settings (key, value) VALUES ($1::varchar(100), $2::jsonb)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value
	`, key, value)
	if err != nil {
		return fmt.Errorf("upsert setting %q: %w", key, err)
	}
	return nil
}
