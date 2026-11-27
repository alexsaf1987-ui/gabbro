package repository

import (
	"context"
	"encoding/json"
)

// SettingsRepository — порт настроек key-value (DATABASE.md §2.10).
type SettingsRepository interface {
	// GetAll возвращает все ключи настроек в сыром JSON-виде.
	GetAll(ctx context.Context) (map[string]json.RawMessage, error)
	// Upsert сохраняет/обновляет один ключ (значение — уже сериализованный JSON).
	Upsert(ctx context.Context, key string, value []byte) error
}
