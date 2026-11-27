package domain

import (
	"strings"
	"testing"
	"time"
)

func TestValidateCredentials(t *testing.T) {
	longPassword := strings.Repeat("a", 73)
	longUsername := strings.Repeat("u", 65)

	cases := []struct {
		name     string
		username string
		password string
		fields   []string
	}{
		{"валидные", "admin", "correct horse battery", nil},
		{"короткий логин", "ab", "correct horse battery", []string{"username"}},
		{"длинный логин", longUsername, "correct horse battery", []string{"username"}},
		{"короткий пароль", "admin", "short", []string{"password"}},
		{"слишком длинный пароль для bcrypt", "admin", longPassword, []string{"password"}},
		{"оба невалидны", "a", "x", []string{"username", "password"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateCredentials(tc.username, tc.password)
			if tc.fields == nil {
				if err != nil {
					t.Fatalf("ожидался nil, получено %+v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("ожидалась ошибка валидации")
			}
			for _, field := range tc.fields {
				if _, ok := err.Fields[field]; !ok {
					t.Fatalf("нет поля %q в %v", field, err.Fields)
				}
			}
		})
	}
}

func TestNewSessionToken(t *testing.T) {
	first, err := NewSessionToken()
	if err != nil {
		t.Fatalf("NewSessionToken: %v", err)
	}
	if len(first) != 43 { // 32 байта base64url без padding
		t.Fatalf("len=%d, ожидается 43", len(first))
	}
	second, err := NewSessionToken()
	if err != nil {
		t.Fatalf("NewSessionToken: %v", err)
	}
	if first == second {
		t.Fatal("токены не должны повторяться")
	}
}

func TestHashSessionToken(t *testing.T) {
	hash := HashSessionToken("token-value")
	if len(hash) != 64 {
		t.Fatalf("len=%d, ожидается 64 (SHA-256 hex)", len(hash))
	}
	if hash != HashSessionToken("token-value") {
		t.Fatal("хэш должен быть детерминированным")
	}
	if hash == HashSessionToken("other-token") {
		t.Fatal("разные токены — разные хэши")
	}
}

func TestAdminSessionTTL(t *testing.T) {
	if AdminSessionTTL != 12*time.Hour {
		t.Fatalf("TTL=%v, ожидается 12h (API.md §2)", AdminSessionTTL)
	}
}
