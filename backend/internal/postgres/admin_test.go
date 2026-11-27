package postgres

import (
	"context"
	"testing"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/testhelper"
	"golang.org/x/crypto/bcrypt"
)

func TestAdminRepositoryIntegration(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)
	testhelper.TruncateTables(ctx, t, pool, "admin_sessions", "admins")

	repo := NewAdminRepository(pool)

	hash, err := bcrypt.GenerateFromPassword([]byte("correct horse battery"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	var adminID int64
	if err := pool.QueryRow(ctx,
		`INSERT INTO admins (username, password_hash) VALUES ($1, $2) RETURNING id`,
		"admin", string(hash),
	).Scan(&adminID); err != nil {
		t.Fatalf("insert admin: %v", err)
	}

	t.Run("GetByUsername", func(t *testing.T) {
		admin, err := repo.GetByUsername(ctx, "admin")
		if err != nil {
			t.Fatalf("GetByUsername: %v", err)
		}
		if admin == nil || admin.ID != adminID || admin.Username != "admin" {
			t.Fatalf("admin=%+v", admin)
		}
		if admin.PasswordHash == "" {
			t.Fatal("password_hash пуст")
		}

		missing, err := repo.GetByUsername(ctx, "nobody")
		if err != nil {
			t.Fatalf("GetByUsername(nobody): %v", err)
		}
		if missing != nil {
			t.Fatalf("ожидался nil, получено %+v", missing)
		}
	})

	t.Run("сессия: создание, чтение, last_seen, удаление", func(t *testing.T) {
		sessionID := domain.HashSessionToken("integration-token")
		expiresAt := time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
		if err := repo.CreateSession(ctx, sessionID, adminID, expiresAt); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}

		admin, gotExpires, err := repo.GetSession(ctx, sessionID)
		if err != nil {
			t.Fatalf("GetSession: %v", err)
		}
		if admin == nil || admin.ID != adminID {
			t.Fatalf("admin=%+v", admin)
		}
		if !gotExpires.UTC().Equal(expiresAt) {
			t.Fatalf("expiresAt=%v, ожидается %v", gotExpires.UTC(), expiresAt)
		}

		seenAt := time.Now().UTC().Add(time.Minute).Truncate(time.Microsecond)
		if err := repo.TouchSession(ctx, sessionID, seenAt); err != nil {
			t.Fatalf("TouchSession: %v", err)
		}
		var lastSeen time.Time
		if err := pool.QueryRow(ctx,
			`SELECT last_seen_at FROM admin_sessions WHERE id = $1::char(64)`, sessionID,
		).Scan(&lastSeen); err != nil {
			t.Fatalf("select last_seen_at: %v", err)
		}
		if !lastSeen.UTC().Equal(seenAt) {
			t.Fatalf("last_seen_at=%v, ожидается %v", lastSeen.UTC(), seenAt)
		}

		if err := repo.DeleteSession(ctx, sessionID); err != nil {
			t.Fatalf("DeleteSession: %v", err)
		}
		admin, _, err = repo.GetSession(ctx, sessionID)
		if err != nil {
			t.Fatalf("GetSession после удаления: %v", err)
		}
		if admin != nil {
			t.Fatal("сессия должна быть удалена")
		}
	})

	t.Run("DeleteExpiredSessions", func(t *testing.T) {
		expiredID := domain.HashSessionToken("expired-token")
		aliveID := domain.HashSessionToken("alive-token")
		if err := repo.CreateSession(ctx, expiredID, adminID, time.Now().Add(-time.Minute)); err != nil {
			t.Fatalf("CreateSession expired: %v", err)
		}
		if err := repo.CreateSession(ctx, aliveID, adminID, time.Now().Add(time.Hour)); err != nil {
			t.Fatalf("CreateSession alive: %v", err)
		}
		if err := repo.DeleteExpiredSessions(ctx, time.Now()); err != nil {
			t.Fatalf("DeleteExpiredSessions: %v", err)
		}
		if admin, _, _ := repo.GetSession(ctx, expiredID); admin != nil {
			t.Fatal("истёкшая сессия должна быть удалена")
		}
		if admin, _, _ := repo.GetSession(ctx, aliveID); admin == nil {
			t.Fatal("активная сессия должна остаться")
		}
		if err := repo.DeleteSession(ctx, aliveID); err != nil {
			t.Fatalf("cleanup: %v", err)
		}
	})

	t.Run("удаление админа каскадно удаляет сессии", func(t *testing.T) {
		sessionID := domain.HashSessionToken("cascade-token")
		if err := repo.CreateSession(ctx, sessionID, adminID, time.Now().Add(time.Hour)); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}
		if _, err := pool.Exec(ctx, `DELETE FROM admins WHERE id = $1`, adminID); err != nil {
			t.Fatalf("delete admin: %v", err)
		}
		if admin, _, _ := repo.GetSession(ctx, sessionID); admin != nil {
			t.Fatal("сессии должны удаляться каскадом")
		}
	})
}
