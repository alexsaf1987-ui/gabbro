package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TASK-295: CSP выставляется на всех ответах и содержит источники Метрики/Leaflet/API.
func TestSecurityHeadersSetContentSecurityPolicy(t *testing.T) {
	h := SecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for _, path := range []string{"/", "/catalog", "/admin", "/api/products"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

		csp := rec.Header().Get("Content-Security-Policy")
		if csp == "" {
			t.Fatalf("%s: заголовок Content-Security-Policy отсутствует", path)
		}
		for _, want := range []string{
			"default-src 'self'",
			"script-src 'self' https://mc.yandex.ru https://mc.yandex.md",
			"connect-src 'self' https://mc.yandex.ru",
			"https://*.mc.yandex.md",
			"frame-src https://mc.yandex.ru",
			"adstat.yandex.ru",
			"object-src 'none'",
			"frame-ancestors 'none'",
		} {
			if !strings.Contains(csp, want) {
				t.Errorf("%s: в CSP нет %q\nCSP: %s", path, want, csp)
			}
		}

		// Запрещённые ослабления: eval, wildcard и inline-скрипты (D-056 решение 5).
		// doubleclick — рекламный ID-матчинг Метрики: осознанно не разрешён (SECURITY.md, TASK-295).
		for _, bad := range []string{"'unsafe-eval'", "script-src *", "'unsafe-inline' https:", "doubleclick"} {
			if strings.Contains(csp, bad) {
				t.Errorf("%s: CSP содержит запрещённое %q", path, bad)
			}
		}
		if strings.Contains(scriptSrc(csp), "'unsafe-inline'") {
			t.Errorf("%s: script-src не должен разрешать 'unsafe-inline'", path)
		}

		// Существующие заголовки не потеряны.
		if rec.Header().Get("X-Frame-Options") != "DENY" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: базовые security-заголовки изменились", path)
		}
	}
}

// scriptSrc возвращает директиву script-src из CSP (для точечной проверки).
func scriptSrc(csp string) string {
	for _, part := range strings.Split(csp, ";") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "script-src ") {
			return part
		}
	}
	return ""
}
