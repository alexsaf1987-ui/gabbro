// Command seed — идемпотентное наполнение БД (docs/DATABASE.md §5, §38).
//
// Переменные окружения: DATABASE_URL (обязательна), ADMIN_INITIAL_PASSWORD
// (обязателен, если в БД ещё нет администратора; >= 12 символов),
// SEED_SETTINGS_OVERRIDES (необязательна) — JSON-объект «ключ настроек → значение»
// для демо-стенда (D-050/TASK-261); SEED_TARIFF_OVERRIDES (необязательна) — JSON-объект
// «имя тарифа → изменяемые поля» для демо-стенда (D-053/Этап 30); пустые = прежнее поведение.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"gabbro/backend/internal/seed"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		slog.Error("переменная DATABASE_URL не задана")
		os.Exit(1)
	}

	// Разбор до подключения к БД: мусор в SEED_SETTINGS_OVERRIDES/SEED_TARIFF_OVERRIDES
	// не должен запускать транзакцию (TASK-261, TASK-271).
	overrides, err := seed.ParseSettingsOverrides(os.Getenv("SEED_SETTINGS_OVERRIDES"))
	if err != nil {
		slog.Error("SEED_SETTINGS_OVERRIDES", "error", err)
		os.Exit(1)
	}
	tariffOverrides, err := seed.ParseTariffOverrides(os.Getenv("SEED_TARIFF_OVERRIDES"))
	if err != nil {
		slog.Error("SEED_TARIFF_OVERRIDES", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		slog.Error("подключение к БД", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	stats, err := seed.RunWithOptions(ctx, pool, seed.Options{
		AdminPassword:     os.Getenv("ADMIN_INITIAL_PASSWORD"),
		SettingsOverrides: overrides,
		TariffOverrides:   tariffOverrides,
	})
	if err != nil {
		slog.Error("seed", "error", err)
		os.Exit(1)
	}

	slog.Info("seed завершён",
		"products", stats.Products,
		"tariffs", stats.Tariffs,
		"tariff_overrides", stats.TariffOverrides,
		"settings", stats.Settings,
		"settings_overrides", stats.SettingsOverrides,
		"admins", stats.Admins,
	)
}
