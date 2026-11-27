package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/usecase"
)

const (
	// adminSessionCookie — имя cookie серверной сессии (API.md §2).
	adminSessionCookie = "admin_session"
	// adminLoginRateLimitPer15Min — 10 попыток логина / 15 мин / IP (API.md §8).
	adminLoginRateLimitPer15Min = 10
	// adminLoginWindow — окно rate limit логина.
	adminLoginWindow = 15 * time.Minute
)

type adminCtxKey struct{}

// adminFromContext достаёт админа, положенного adminAuth.
func adminFromContext(ctx context.Context) *domain.Admin {
	admin, _ := ctx.Value(adminCtxKey{}).(*domain.Admin)
	return admin
}

type adminDTO struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

type adminLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// handleAdminLogin — POST /api/admin/login (API.md §6.1): bcrypt-проверка, серверная сессия,
// cookie `admin_session` (HttpOnly/SameSite=Lax/Max-Age=43200; Secure — только при реальном TLS).
// Неверные данные → 401.
func handleAdminLogin(uc *usecase.AdminAuthUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req adminLoginRequest
		if err := decodeJSONBody(w, r, &req); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				writeError(w, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE",
					"Тело запроса превышает допустимый размер", nil)
				return
			}
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные запроса", nil)
			return
		}

		admin, token, err := uc.Login(r.Context(), req.Username, req.Password)
		if err != nil {
			var validationErr *domain.ValidationError
			switch {
			case errors.As(err, &validationErr):
				details := make(map[string]any, len(validationErr.Fields))
				for field, message := range validationErr.Fields {
					details[field] = message
				}
				writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные", details)
			case errors.Is(err, usecase.ErrInvalidCredentials):
				// Единое сообщение без раскрытия причины (§6.1); пароль не логируется (§34).
				slog.Warn("неудачный вход администратора", "ip", clientIP(r))
				writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Неверный логин или пароль", nil)
			default:
				slog.Error("ошибка входа администратора", "error", err)
				writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
			}
			return
		}

		setAdminSessionCookie(w, token, uc.SessionTTL(), isSecureRequest(r))
		slog.Info("вход администратора", "admin_id", admin.ID, "ip", clientIP(r))
		writeJSON(w, http.StatusOK, adminDTO{ID: admin.ID, Username: admin.Username})
	}
}

// handleAdminLogout — POST /api/admin/logout (API.md §6.2): удаляет сессию из БД и сбрасывает cookie.
func handleAdminLogout(uc *usecase.AdminAuthUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := adminSessionToken(r)
		if err := uc.Logout(r.Context(), token); err != nil {
			slog.Error("ошибка выхода администратора", "error", err)
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
			return
		}
		clearAdminSessionCookie(w, isSecureRequest(r))
		slog.Info("выход администратора")
		w.WriteHeader(http.StatusNoContent)
	}
}

// handleAdminMe — GET /api/admin/me (API.md §6.3).
func handleAdminMe(w http.ResponseWriter, r *http.Request) {
	admin := adminFromContext(r.Context())
	if admin == nil {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация", nil)
		return
	}
	writeJSON(w, http.StatusOK, adminDTO{ID: admin.ID, Username: admin.Username})
}

// adminAuth — middleware всех /api/admin/* (кроме login): сессия проверяется на сервере (§22).
func adminAuth(uc *usecase.AdminAuthUsecase, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := adminSessionToken(r)
		admin, err := uc.Authenticate(r.Context(), token)
		if err != nil {
			if !errors.Is(err, usecase.ErrUnauthorized) {
				slog.Error("ошибка проверки сессии администратора", "error", err)
			}
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация", nil)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), adminCtxKey{}, admin)))
	})
}

// requireSameOrigin — CSRF-защита admin-мутаций (API.md §1): Origin обязателен и same-origin.
// allowLocalhost — только для dev (Vite-прокси меняет Host, Origin остаётся localhost:5173).
func requireSameOrigin(allowLocalhost bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPatch, http.MethodDelete, http.MethodPut:
			if !isSameOrigin(r.Header.Get("Origin"), r.Host, allowLocalhost) {
				writeError(w, http.StatusForbidden, "FORBIDDEN", "Запрос отклонён", nil)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// isSameOrigin: Origin отсутствует/невалиден → false; host совпадает с Host запроса,
// либо (dev) Origin — localhost/127.0.0.1/[::1] с любым портом.
func isSameOrigin(origin, host string, allowLocalhost bool) bool {
	if origin == "" {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	if strings.EqualFold(normalizeHost(u), normalizeRawHost(host)) {
		return true
	}
	if allowLocalhost {
		switch strings.ToLower(u.Hostname()) {
		case "localhost", "127.0.0.1", "::1":
			return true
		}
	}
	return false
}

// normalizeHost убирает порт по умолчанию (80/443) для сравнения Origin и Host.
func normalizeHost(u *url.URL) string {
	host := strings.ToLower(u.Host)
	switch {
	case u.Scheme == "https" && strings.HasSuffix(host, ":443"):
		return strings.TrimSuffix(host, ":443")
	case u.Scheme == "http" && strings.HasSuffix(host, ":80"):
		return strings.TrimSuffix(host, ":80")
	}
	return host
}

func normalizeRawHost(host string) string {
	return strings.ToLower(strings.TrimSuffix(strings.TrimSuffix(host, ":443"), ":80"))
}

func adminSessionToken(r *http.Request) string {
	cookie, err := r.Cookie(adminSessionCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// setAdminSessionCookie выставляет cookie сессии (API.md §2): HttpOnly, SameSite=Lax,
// Path=/, Max-Age=TTL; Secure добавляется в production.
func setAdminSessionCookie(w http.ResponseWriter, token string, ttl time.Duration, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     adminSessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(ttl.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
	})
}

// isSecureRequest — соединение защищено TLS: напрямую (r.TLS) или за TLS-терминатором
// (X-Forwarded-Proto: https). По незашифрованному HTTP cookie БЕЗ Secure: браузер
// не отправляет Secure-cookie через http, иначе админка была бы неработоспособна
// без HTTPS (найдено прод-смоуком TASK-104). При добавлении TLS-терминатора
// Secure включается автоматически.
func isSecureRequest(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// clearAdminSessionCookie сбрасывает cookie (logout).
func clearAdminSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     adminSessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   secure,
	})
}
