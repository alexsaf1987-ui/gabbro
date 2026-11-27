package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"
	"unicode/utf8"
)

// AdminSessionTTL — срок жизни серверной сессии админа: 12 ч (API.md §2, D-010).
const AdminSessionTTL = 12 * time.Hour

const (
	adminUsernameMinLen = 3
	adminUsernameMaxLen = 64
	// bcrypt не принимает пароли длиннее 72 байт — ограничиваем входной пароль.
	adminPasswordMinLen = 12
	adminPasswordMaxLen = 72
)

// Admin — администратор (§22, DATABASE.md §2.1). PasswordHash — bcrypt-хэш, открытый пароль не хранится.
type Admin struct {
	ID           int64
	Username     string
	PasswordHash string
}

// ValidateCredentials проверяет форму логина/пароля до обращения к БД (API.md §9).
// Пустые/слишком короткие значения → *ValidationError (400 VALIDATION_ERROR).
func ValidateCredentials(username, password string) *ValidationError {
	fields := make(map[string]string)

	if n := utf8.RuneCountInString(username); n < adminUsernameMinLen || n > adminUsernameMaxLen {
		fields["username"] = fmt.Sprintf("Логин: от %d до %d символов", adminUsernameMinLen, adminUsernameMaxLen)
	}
	if len(password) < adminPasswordMinLen {
		fields["password"] = fmt.Sprintf("Пароль: не короче %d символов", adminPasswordMinLen)
	}
	if len(password) > adminPasswordMaxLen {
		fields["password"] = fmt.Sprintf("Пароль: не длиннее %d байт", adminPasswordMaxLen)
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

// NewSessionToken генерирует случайный токен сессии: 32 байта crypto/rand → base64url (API.md §2).
// В cookie уходит токен, в БД — только его SHA-256 (HashSessionToken).
func NewSessionToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("генерация токена сессии: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// HashSessionToken возвращает SHA-256 (hex) токена — первичный ключ admin_sessions (D-010).
func HashSessionToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
