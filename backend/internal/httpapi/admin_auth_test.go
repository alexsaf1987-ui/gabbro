package httpapi

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gabbro/backend/internal/config"
	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/usecase"
	"golang.org/x/crypto/bcrypt"
)

// stubAdminRepo — in-memory репозиторий админов для HTTP-тестов.
type stubAdminRepo struct {
	admin    *domain.Admin
	sessions map[string]stubAdminSession
}

type stubAdminSession struct {
	adminID   int64
	expiresAt time.Time
	lastSeen  time.Time
}

func newStubAdminRepo(t *testing.T) *stubAdminRepo {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("correct horse battery"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	return &stubAdminRepo{
		admin:    &domain.Admin{ID: 1, Username: "admin", PasswordHash: string(hash)},
		sessions: map[string]stubAdminSession{},
	}
}

func (s *stubAdminRepo) GetByUsername(_ context.Context, username string) (*domain.Admin, error) {
	if s.admin != nil && s.admin.Username == username {
		return s.admin, nil
	}
	return nil, nil
}

func (s *stubAdminRepo) CreateSession(_ context.Context, sessionID string, adminID int64, expiresAt time.Time) error {
	s.sessions[sessionID] = stubAdminSession{adminID: adminID, expiresAt: expiresAt, lastSeen: time.Now()}
	return nil
}

func (s *stubAdminRepo) GetSession(_ context.Context, sessionID string) (*domain.Admin, time.Time, error) {
	session, ok := s.sessions[sessionID]
	if !ok {
		return nil, time.Time{}, nil
	}
	return s.admin, session.expiresAt, nil
}

func (s *stubAdminRepo) TouchSession(_ context.Context, sessionID string, seenAt time.Time) error {
	session := s.sessions[sessionID]
	session.lastSeen = seenAt
	s.sessions[sessionID] = session
	return nil
}

func (s *stubAdminRepo) DeleteSession(_ context.Context, sessionID string) error {
	delete(s.sessions, sessionID)
	return nil
}

func (s *stubAdminRepo) DeleteExpiredSessions(_ context.Context, now time.Time) error {
	for id, session := range s.sessions {
		if !session.expiresAt.After(now) {
			delete(s.sessions, id)
		}
	}
	return nil
}

func buildAdminAuthRouter(t *testing.T, appEnv string) (http.Handler, *stubAdminRepo) {
	t.Helper()
	repo := newStubAdminRepo(t)
	uc := usecase.NewAdminAuthUsecase(repo)
	router := NewRouter(config.Config{AppEnv: appEnv}, Dependencies{AdminAuthUC: uc})
	return router, repo
}

func adminMutation(t *testing.T, router http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://example.com")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func sessionCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == adminSessionCookie {
			return cookie
		}
	}
	t.Fatal("Set-Cookie admin_session отсутствует")
	return nil
}

const adminLoginBody = `{"username":"admin","password":"correct horse battery"}`

func TestAdminLoginContract(t *testing.T) {
	router, repo := buildAdminAuthRouter(t, "development")

	rec := adminMutation(t, router, http.MethodPost, "/api/admin/login", adminLoginBody, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
	}
	var body adminDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("ответ не JSON: %v", err)
	}
	if body.ID != 1 || body.Username != "admin" {
		t.Fatalf("body=%+v", body)
	}

	cookie := sessionCookie(t, rec)
	if !cookie.HttpOnly {
		t.Fatal("cookie должна быть HttpOnly")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("SameSite=%v, ожидается Lax", cookie.SameSite)
	}
	if cookie.Path != "/" || cookie.MaxAge != int(domain.AdminSessionTTL.Seconds()) {
		t.Fatalf("Path=%q MaxAge=%d", cookie.Path, cookie.MaxAge)
	}
	if cookie.Secure {
		t.Fatal("в development Secure не ставится")
	}
	if _, ok := repo.sessions[domain.HashSessionToken(cookie.Value)]; !ok {
		t.Fatal("сессия должна храниться по SHA-256 токена")
	}

	// me с cookie → 200
	req := httptest.NewRequest(http.MethodGet, "/api/admin/me", nil)
	req.AddCookie(cookie)
	meRec := httptest.NewRecorder()
	router.ServeHTTP(meRec, req)
	if meRec.Code != http.StatusOK {
		t.Fatalf("me status=%d", meRec.Code)
	}

	// logout → 204, cookie сброшена, сессия удалена
	logoutRec := adminMutation(t, router, http.MethodPost, "/api/admin/logout", "", cookie)
	if logoutRec.Code != http.StatusNoContent {
		t.Fatalf("logout status=%d", logoutRec.Code)
	}
	cleared := sessionCookie(t, logoutRec)
	if cleared.MaxAge != -1 || cleared.Value != "" {
		t.Fatalf("cookie не сброшена: %+v", cleared)
	}
	if len(repo.sessions) != 0 {
		t.Fatal("сессия должна быть удалена из БД")
	}

	// после logout me → 401
	req = httptest.NewRequest(http.MethodGet, "/api/admin/me", nil)
	req.AddCookie(cookie)
	meRec = httptest.NewRecorder()
	router.ServeHTTP(meRec, req)
	assertAPIError(t, meRec, http.StatusUnauthorized, "UNAUTHORIZED")
}

func TestAdminLoginSecureInProduction(t *testing.T) {
	router, _ := buildAdminAuthRouter(t, "production")

	// по незашифрованному HTTP cookie БЕЗ Secure (иначе админка на http не работает)
	rec := adminMutation(t, router, http.MethodPost, "/api/admin/login", adminLoginBody, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	if cookie := sessionCookie(t, rec); cookie.Secure {
		t.Fatal("по HTTP (без TLS) cookie НЕ должна быть Secure")
	}

	// прямой TLS → Secure
	req := httptest.NewRequest(http.MethodPost, "/api/admin/login", strings.NewReader(adminLoginBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://example.com")
	req.TLS = &tls.ConnectionState{Version: tls.VersionTLS13}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if cookie := sessionCookie(t, rec); !cookie.Secure {
		t.Fatal("при TLS cookie должна быть Secure")
	}

	// за TLS-терминатором (X-Forwarded-Proto: https) → Secure
	req = httptest.NewRequest(http.MethodPost, "/api/admin/login", strings.NewReader(adminLoginBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://example.com")
	req.Header.Set("X-Forwarded-Proto", "https")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if cookie := sessionCookie(t, rec); !cookie.Secure {
		t.Fatal("за TLS-терминатором cookie должна быть Secure")
	}
}

func TestAdminLoginInvalidCredentials(t *testing.T) {
	router, repo := buildAdminAuthRouter(t, "development")

	rec := adminMutation(t, router, http.MethodPost, "/api/admin/login",
		`{"username":"admin","password":"wrong-password"}`, nil)
	details := assertAPIError(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")
	if len(details) != 0 {
		t.Fatalf("details должны быть пустыми: %v", details)
	}
	if len(repo.sessions) != 0 {
		t.Fatal("сессия не должна создаваться")
	}
}

func TestAdminLoginValidation(t *testing.T) {
	router, _ := buildAdminAuthRouter(t, "development")

	rec := adminMutation(t, router, http.MethodPost, "/api/admin/login", `{"username":"a","password":"x"}`, nil)
	details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	if _, ok := details["username"]; !ok {
		t.Fatalf("details=%v", details)
	}
}

func TestAdminLoginRateLimit(t *testing.T) {
	router, _ := buildAdminAuthRouter(t, "development")

	for i := 0; i < adminLoginRateLimitPer15Min; i++ {
		rec := adminMutation(t, router, http.MethodPost, "/api/admin/login", adminLoginBody, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("попытка %d: status=%d", i+1, rec.Code)
		}
	}
	rec := adminMutation(t, router, http.MethodPost, "/api/admin/login", adminLoginBody, nil)
	details := assertAPIError(t, rec, http.StatusTooManyRequests, "RATE_LIMITED")
	if _, ok := details["retry_after_sec"]; !ok {
		t.Fatalf("details=%v", details)
	}
}

func TestAdminUnauthorized(t *testing.T) {
	router, _ := buildAdminAuthRouter(t, "development")

	for _, tc := range []struct {
		name   string
		method string
		path   string
	}{
		{"me без cookie", http.MethodGet, "/api/admin/me"},
		{"logout без cookie", http.MethodPost, "/api/admin/logout"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := adminMutation(t, router, tc.method, tc.path, "", nil)
			assertAPIError(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")
		})
	}

	t.Run("битый токен", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/me", nil)
		req.AddCookie(&http.Cookie{Name: adminSessionCookie, Value: "garbage"})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertAPIError(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")
	})
}

func TestAdminCSRFOrigin(t *testing.T) {
	router, _ := buildAdminAuthRouter(t, "development")

	t.Run("мутация без Origin → 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/admin/login", strings.NewReader(adminLoginBody))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertAPIError(t, rec, http.StatusForbidden, "FORBIDDEN")
	})

	t.Run("чужой Origin → 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/admin/login", strings.NewReader(adminLoginBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://evil.example")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertAPIError(t, rec, http.StatusForbidden, "FORBIDDEN")
	})

	t.Run("GET без Origin разрешён (только мутации защищены)", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/me", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertAPIError(t, rec, http.StatusUnauthorized, "UNAUTHORIZED") // не 403
	})

	t.Run("production: localhost-Origin не разрешён", func(t *testing.T) {
		prodRouter, _ := buildAdminAuthRouter(t, "production")
		req := httptest.NewRequest(http.MethodPost, "/api/admin/login", strings.NewReader(adminLoginBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://localhost:5173")
		rec := httptest.NewRecorder()
		prodRouter.ServeHTTP(rec, req)
		assertAPIError(t, rec, http.StatusForbidden, "FORBIDDEN")
	})

	t.Run("dev: Origin Vite-прокси (другой порт) разрешён", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/admin/login", strings.NewReader(adminLoginBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://localhost:5173")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
	})
}

func TestIsSameOrigin(t *testing.T) {
	cases := []struct {
		origin     string
		host       string
		allowLocal bool
		want       bool
	}{
		{"https://gabbro.by", "gabbro.by", false, true},
		{"https://gabbro.by:443", "gabbro.by", false, true},
		{"http://gabbro.by", "gabbro.by:80", false, true},
		{"https://evil.example", "gabbro.by", false, false},
		{"", "gabbro.by", false, false},
		{"not-a-url", "gabbro.by", false, false},
		{"http://localhost:5173", "localhost:8080", true, true},
		{"http://localhost:5173", "localhost:8080", false, false},
		{"http://127.0.0.1:5173", "127.0.0.1:8080", true, true},
	}
	for _, tc := range cases {
		if got := isSameOrigin(tc.origin, tc.host, tc.allowLocal); got != tc.want {
			t.Errorf("isSameOrigin(%q, %q, %v)=%v, ожидается %v", tc.origin, tc.host, tc.allowLocal, got, tc.want)
		}
	}
}

func TestAdminUnknownPathFormat(t *testing.T) {
	router, _ := buildAdminAuthRouter(t, "development")
	req := httptest.NewRequest(http.MethodGet, "/api/admin/unknown", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	assertAPIError(t, rec, http.StatusUnauthorized, "UNAUTHORIZED") // защищено сессией
}
