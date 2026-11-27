// Package testhelper содержит утилиты для интеграционных тестов.
package testhelper

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TestDatabaseURL возвращает URL тестовой БД.
func TestDatabaseURL() string {
	if v := os.Getenv("TEST_DATABASE_URL"); v != "" {
		return v
	}
	return "postgres://gabbro:gabbro@localhost:5433/gabbro_test?sslmode=disable"
}

// MigrateUp применяет миграции к тестовой БД.
func MigrateUp(t *testing.T) {
	t.Helper()
	dir := os.Getenv("MIGRATIONS_DIR")
	if dir == "" {
		dir = "../../../migrations"
	}
	m, err := migrate.New("file://"+dir, TestDatabaseURL())
	if err != nil {
		t.Fatalf("migrate new: %v", err)
	}
	defer m.Close()
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up: %v", err)
	}
}

// MigrateDownAll откатывает все миграции.
func MigrateDownAll(t *testing.T) {
	t.Helper()
	dir := os.Getenv("MIGRATIONS_DIR")
	if dir == "" {
		dir = "../../../migrations"
	}
	m, err := migrate.New("file://"+dir, TestDatabaseURL())
	if err != nil {
		t.Fatalf("migrate new: %v", err)
	}
	defer m.Close()
	if err := m.Down(); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate down: %v", err)
	}
}

// MigrateSteps применяет steps шагов миграций (отрицательное — вниз, положительное — вверх).
func MigrateSteps(t *testing.T, steps int) {
	t.Helper()
	dir := os.Getenv("MIGRATIONS_DIR")
	if dir == "" {
		dir = "../../../migrations"
	}
	m, err := migrate.New("file://"+dir, TestDatabaseURL())
	if err != nil {
		t.Fatalf("migrate new: %v", err)
	}
	defer m.Close()
	if err := m.Steps(steps); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate steps %d: %v", steps, err)
	}
}

// MigrateTo приводит БД к конкретной версии (вверх или вниз); 0 — откат всех миграций.
// В отличие от MigrateSteps не зависит от количества последующих миграций (TASK-180).
func MigrateTo(t *testing.T, version uint) {
	t.Helper()
	dir := os.Getenv("MIGRATIONS_DIR")
	if dir == "" {
		dir = "../../../migrations"
	}
	m, err := migrate.New("file://"+dir, TestDatabaseURL())
	if err != nil {
		t.Fatalf("migrate new: %v", err)
	}
	defer m.Close()
	if err := m.Migrate(version); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate to %d: %v", version, err)
	}
}

// NewPool создаёт пул подключений к тестовой БД.
func NewPool(ctx context.Context, t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(ctx, TestDatabaseURL())
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping test db: %v", err)
	}
	return pool
}

// TruncateTables очищает данные из указанных таблиц (без миграций).
func TruncateTables(ctx context.Context, t *testing.T, pool *pgxpool.Pool, tables ...string) {
	t.Helper()
	for _, table := range tables {
		if _, err := pool.Exec(ctx, fmt.Sprintf("TRUNCATE TABLE %s CASCADE", table)); err != nil {
			t.Fatalf("truncate %s: %v", table, err)
		}
	}
}
