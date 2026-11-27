package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

// ErrInvalidCredentials — неверный логин или пароль; наружу — 401 без раскрытия причины (API.md §6.1).
var ErrInvalidCredentials = errors.New("неверный логин или пароль")

// ErrUnauthorized — нет/истекла сессия (API.md §2).
var ErrUnauthorized = errors.New("не авторизован")

// AdminAuthUsecase — авторизация админа (§22, D-010): bcrypt-проверка пароля и
// серверные сессии в admin_sessions (в БД — только SHA-256 токена).
type AdminAuthUsecase struct {
	admins repository.AdminRepository
	now    func() time.Time
	ttl    time.Duration
	// dummyHash — bcrypt-хэш для выравнивания времени ответа при несуществующем логине.
	dummyHash []byte
}

// NewAdminAuthUsecase создаёт usecase авторизации.
func NewAdminAuthUsecase(admins repository.AdminRepository) *AdminAuthUsecase {
	// cost 12 — как у seed-админа (DATABASE.md §5.4); считается один раз при старте.
	dummy, _ := bcrypt.GenerateFromPassword([]byte("invalid-credentials-placeholder"), bcrypt.DefaultCost+2)
	return &AdminAuthUsecase{admins: admins, now: time.Now, ttl: domain.AdminSessionTTL, dummyHash: dummy}
}

// SessionTTL — срок жизни выдаваемой сессии (для Max-Age cookie, API.md §2).
func (uc *AdminAuthUsecase) SessionTTL() time.Duration { return uc.ttl }

// Login проверяет логин/пароль и создаёт серверную сессию.
// Возвращает админа и токен (в cookie; в БД — только SHA-256).
// Неверные данные → ErrInvalidCredentials (401); невалидная форма → *domain.ValidationError (400).
func (uc *AdminAuthUsecase) Login(ctx context.Context, username, password string) (*domain.Admin, string, error) {
	if validationErr := domain.ValidateCredentials(username, password); validationErr != nil {
		return nil, "", validationErr
	}

	admin, err := uc.admins.GetByUsername(ctx, username)
	if err != nil {
		return nil, "", fmt.Errorf("поиск админа: %w", err)
	}
	if admin == nil {
		// Сравнение с фиктивным хэшем: время ответа не раскрывает существование логина.
		_ = bcrypt.CompareHashAndPassword(uc.dummyHash, []byte(password))
		return nil, "", ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)); err != nil {
		return nil, "", ErrInvalidCredentials
	}

	now := uc.now()
	if err := uc.admins.DeleteExpiredSessions(ctx, now); err != nil {
		return nil, "", err
	}

	token, err := domain.NewSessionToken()
	if err != nil {
		return nil, "", err
	}
	if err := uc.admins.CreateSession(ctx, domain.HashSessionToken(token), admin.ID, now.Add(uc.ttl)); err != nil {
		return nil, "", err
	}
	return admin, token, nil
}

// Authenticate проверяет токен сессии и обновляет last_seen_at.
// Нет/истекла сессия → ErrUnauthorized; истёкшая удаляется.
func (uc *AdminAuthUsecase) Authenticate(ctx context.Context, token string) (*domain.Admin, error) {
	if token == "" {
		return nil, ErrUnauthorized
	}
	sessionID := domain.HashSessionToken(token)

	admin, expiresAt, err := uc.admins.GetSession(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("проверка сессии: %w", err)
	}
	if admin == nil {
		return nil, ErrUnauthorized
	}

	now := uc.now()
	if !expiresAt.After(now) {
		if err := uc.admins.DeleteSession(ctx, sessionID); err != nil {
			return nil, err
		}
		return nil, ErrUnauthorized
	}
	if err := uc.admins.TouchSession(ctx, sessionID, now); err != nil {
		return nil, err
	}
	return admin, nil
}

// Logout удаляет сессию (идемпотентно: пустой токен — не ошибка).
func (uc *AdminAuthUsecase) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return uc.admins.DeleteSession(ctx, domain.HashSessionToken(token))
}
