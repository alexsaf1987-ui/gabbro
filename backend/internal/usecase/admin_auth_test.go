package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"gabbro/backend/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

// fakeAdminRepository — управляемая «БД» админов/сессий для unit-тестов.
type fakeAdminRepository struct {
	admins   map[string]*domain.Admin    // username → admin
	sessions map[string]fakeAdminSession // hash → session
	touched  []string
	deleted  []string
}

type fakeAdminSession struct {
	adminID   int64
	expiresAt time.Time
	lastSeen  time.Time
}

func newFakeAdminRepository(t *testing.T) *fakeAdminRepository {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("correct horse battery"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	return &fakeAdminRepository{
		admins: map[string]*domain.Admin{
			"admin": {ID: 1, Username: "admin", PasswordHash: string(hash)},
		},
		sessions: map[string]fakeAdminSession{},
	}
}

func (f *fakeAdminRepository) GetByUsername(_ context.Context, username string) (*domain.Admin, error) {
	return f.admins[username], nil
}

func (f *fakeAdminRepository) CreateSession(_ context.Context, sessionID string, adminID int64, expiresAt time.Time) error {
	f.sessions[sessionID] = fakeAdminSession{adminID: adminID, expiresAt: expiresAt, lastSeen: time.Now()}
	return nil
}

func (f *fakeAdminRepository) GetSession(_ context.Context, sessionID string) (*domain.Admin, time.Time, error) {
	session, ok := f.sessions[sessionID]
	if !ok {
		return nil, time.Time{}, nil
	}
	for _, admin := range f.admins {
		if admin.ID == session.adminID {
			return admin, session.expiresAt, nil
		}
	}
	return nil, time.Time{}, nil
}

func (f *fakeAdminRepository) TouchSession(_ context.Context, sessionID string, seenAt time.Time) error {
	session := f.sessions[sessionID]
	session.lastSeen = seenAt
	f.sessions[sessionID] = session
	f.touched = append(f.touched, sessionID)
	return nil
}

func (f *fakeAdminRepository) DeleteSession(_ context.Context, sessionID string) error {
	delete(f.sessions, sessionID)
	f.deleted = append(f.deleted, sessionID)
	return nil
}

func (f *fakeAdminRepository) DeleteExpiredSessions(_ context.Context, now time.Time) error {
	for id, session := range f.sessions {
		if !session.expiresAt.After(now) {
			delete(f.sessions, id)
		}
	}
	return nil
}

func TestAdminLoginSuccess(t *testing.T) {
	repo := newFakeAdminRepository(t)
	uc := NewAdminAuthUsecase(repo)
	fixedNow := time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC)
	uc.now = func() time.Time { return fixedNow }

	admin, token, err := uc.Login(context.Background(), "admin", "correct horse battery")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if admin.ID != 1 || admin.Username != "admin" {
		t.Fatalf("admin=%+v", admin)
	}
	if token == "" {
		t.Fatal("токен пуст")
	}
	if _, ok := repo.sessions[domain.HashSessionToken(token)]; !ok {
		t.Fatal("сессия должна храниться по SHA-256 токена")
	}
	if _, ok := repo.sessions[token]; ok {
		t.Fatal("в БД не должно быть токена в открытом виде")
	}
	session := repo.sessions[domain.HashSessionToken(token)]
	if !session.expiresAt.Equal(fixedNow.Add(domain.AdminSessionTTL)) {
		t.Fatalf("expiresAt=%v, ожидается %v", session.expiresAt, fixedNow.Add(domain.AdminSessionTTL))
	}
	if uc.SessionTTL() != domain.AdminSessionTTL {
		t.Fatalf("SessionTTL=%v", uc.SessionTTL())
	}
}

func TestAdminLoginInvalidCredentials(t *testing.T) {
	repo := newFakeAdminRepository(t)
	uc := NewAdminAuthUsecase(repo)

	t.Run("неверный пароль", func(t *testing.T) {
		_, _, err := uc.Login(context.Background(), "admin", "wrong-password-123")
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("err=%v, ожидается ErrInvalidCredentials", err)
		}
		if len(repo.sessions) != 0 {
			t.Fatal("сессия не должна создаваться")
		}
	})

	t.Run("несуществующий логин", func(t *testing.T) {
		_, _, err := uc.Login(context.Background(), "nobody", "correct horse battery")
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("err=%v, ожидается ErrInvalidCredentials", err)
		}
	})
}

func TestAdminLoginValidation(t *testing.T) {
	repo := newFakeAdminRepository(t)
	uc := NewAdminAuthUsecase(repo)

	_, _, err := uc.Login(context.Background(), "ab", "short")
	var validationErr *domain.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("err=%v, ожидается ValidationError", err)
	}
	if _, ok := validationErr.Fields["username"]; !ok {
		t.Fatalf("нет username в %v", validationErr.Fields)
	}
	if _, ok := validationErr.Fields["password"]; !ok {
		t.Fatalf("нет password в %v", validationErr.Fields)
	}
}

func TestAdminAuthenticate(t *testing.T) {
	repo := newFakeAdminRepository(t)
	uc := NewAdminAuthUsecase(repo)
	now := time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC)
	uc.now = func() time.Time { return now }

	t.Run("валидная сессия обновляет last_seen_at", func(t *testing.T) {
		_, token, err := uc.Login(context.Background(), "admin", "correct horse battery")
		if err != nil {
			t.Fatalf("Login: %v", err)
		}
		now = now.Add(time.Hour)
		admin, err := uc.Authenticate(context.Background(), token)
		if err != nil {
			t.Fatalf("Authenticate: %v", err)
		}
		if admin.ID != 1 {
			t.Fatalf("admin=%+v", admin)
		}
		session := repo.sessions[domain.HashSessionToken(token)]
		if !session.lastSeen.Equal(now) {
			t.Fatalf("lastSeen=%v, ожидается %v", session.lastSeen, now)
		}
	})

	t.Run("пустой токен", func(t *testing.T) {
		if _, err := uc.Authenticate(context.Background(), ""); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("err=%v, ожидается ErrUnauthorized", err)
		}
	})

	t.Run("неизвестный токен", func(t *testing.T) {
		if _, err := uc.Authenticate(context.Background(), "unknown-token"); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("err=%v, ожидается ErrUnauthorized", err)
		}
	})

	t.Run("истёкшая сессия удаляется", func(t *testing.T) {
		token := "expired-token"
		sessionID := domain.HashSessionToken(token)
		repo.sessions[sessionID] = fakeAdminSession{adminID: 1, expiresAt: now.Add(-time.Minute)}
		if _, err := uc.Authenticate(context.Background(), token); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("err=%v, ожидается ErrUnauthorized", err)
		}
		if _, ok := repo.sessions[sessionID]; ok {
			t.Fatal("истёкшая сессия должна удаляться")
		}
	})
}

func TestAdminLogout(t *testing.T) {
	repo := newFakeAdminRepository(t)
	uc := NewAdminAuthUsecase(repo)

	_, token, err := uc.Login(context.Background(), "admin", "correct horse battery")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if err := uc.Logout(context.Background(), token); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if len(repo.sessions) != 0 {
		t.Fatal("сессия должна быть удалена")
	}
	if _, err := uc.Authenticate(context.Background(), token); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("после logout err=%v, ожидается ErrUnauthorized", err)
	}
	if err := uc.Logout(context.Background(), ""); err != nil {
		t.Fatalf("Logout(\"\")=%v, ожидается nil (идемпотентность)", err)
	}
}

func TestAdminLoginCleansExpiredSessions(t *testing.T) {
	repo := newFakeAdminRepository(t)
	uc := NewAdminAuthUsecase(repo)
	now := time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC)
	uc.now = func() time.Time { return now }

	repo.sessions["dead-session"] = fakeAdminSession{adminID: 1, expiresAt: now.Add(-time.Hour)}
	if _, _, err := uc.Login(context.Background(), "admin", "correct horse battery"); err != nil {
		t.Fatalf("Login: %v", err)
	}
	if _, ok := repo.sessions["dead-session"]; ok {
		t.Fatal("истёкшие сессии должны удаляться при login")
	}
}
