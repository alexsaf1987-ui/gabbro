// Command migrate — применение/откат миграций PostgreSQL (§37, docs/DATABASE.md §6).
//
// Использование: migrate <up|down|down-all|version>
// Переменные окружения: DATABASE_URL (обязательна), MIGRATIONS_DIR (default ../migrations).
package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	if len(os.Args) < 2 {
		slog.Error("команда не указана (доступно: up, down, down-all, version)")
		os.Exit(2)
	}
	cmd := os.Args[1]

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		slog.Error("переменная DATABASE_URL не задана")
		os.Exit(1)
	}
	dir := os.Getenv("MIGRATIONS_DIR")
	if dir == "" {
		dir = "../migrations"
	}

	m, err := migrate.New("file://"+dir, dbURL)
	if err != nil {
		slog.Error("инициализация миграций", "error", err)
		os.Exit(1)
	}
	defer m.Close()

	var runErr error
	switch cmd {
	case "up":
		runErr = m.Up()
	case "down":
		runErr = m.Steps(-1)
	case "down-all":
		runErr = m.Down()
	case "version":
		version, dirty, err := m.Version()
		if err == nil {
			fmt.Printf("version=%d dirty=%v\n", version, dirty)
		} else {
			runErr = err
		}
	default:
		slog.Error("неизвестная команда (доступно: up, down, down-all, version)", "cmd", cmd)
		os.Exit(2)
	}

	if runErr != nil {
		switch {
		case errors.Is(runErr, migrate.ErrNoChange):
			slog.Info("нет изменений (база уже актуальна)")
		case errors.Is(runErr, migrate.ErrNilVersion):
			slog.Info("версия не установлена (миграции не применялись)")
		default:
			slog.Error("ошибка миграций", "cmd", cmd, "error", runErr)
			os.Exit(1)
		}
	}
}
