package httpapi

import (
	"crypto/rand"
	"encoding/base64"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (r *statusRecorder) WriteHeader(code int) {
	if !r.wrote {
		r.status = code
		r.wrote = true
		r.ResponseWriter.WriteHeader(code)
	}
}

// RequestLogger логирует запросы (§34): метод, путь, статус, длительность, request_id.
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.Info("http",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", r.Header.Get("X-Request-ID"),
		)
	})
}

// Recover превращает панику в 500 в формате §26 и логирует её.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				slog.Error("panic", "value", v, "path", r.URL.Path, "request_id", r.Header.Get("X-Request-ID"))
				writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// RequestID добавляет уникальный идентификатор запроса в заголовок.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			b := make([]byte, 12)
			if _, err := rand.Read(b); err == nil {
				id = base64.RawURLEncoding.EncodeToString(b)
			}
		}
		w.Header().Set("X-Request-ID", id)
		r.Header.Set("X-Request-ID", id)
		next.ServeHTTP(w, r)
	})
}

// ContentSecurityPolicy — политика для всех ответов (TASK-295, D-056 решение 5).
//
// Источники Яндекс.Метрики (D-048) выведены из поведения tag.js, а не из догадок:
//   - сам счётчик и синхронизация: script-src mc.yandex.ru (+ mc.yandex.md — региональный
//     вариант, Метрика выбирает его сама); iframe синхронизации — frame-src тех же хостов;
//   - хиты/Вебвизор: connect-src/img-src `*.mc.yandex.ru` (пиксель `{sub}.mc.yandex.ru/watch`),
//     WebSocket `wss://…/solid.ws` (хост из конфигурации счётчика, поддомены mc.yandex.ru);
//   - статистика: adstat.yandex.ru (connect-src, поддомен yandex.ru).
//
// Осознанно НЕ разрешено: пиксель синхронизации рекламных ID (yandex.ru/an/mapuid → cm.g.doubleclick.net).
// Его блокировка зафиксирована в SECURITY.md (TASK-295): аналитика и карта не страдают.
//
// Карта Leaflet: тайлы OSM — img-src. Стили: 'unsafe-inline' — Leaflet и Метрика создают
// элементы стиля/атрибуты style во время работы; для скриптов inline НЕ разрешён.
// 'unsafe-eval' не используется. Изменение политики — только с записью в SECURITY.md.
const ContentSecurityPolicy = "default-src 'self'; " +
	"script-src 'self' https://mc.yandex.ru https://mc.yandex.md; " +
	"style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob: https://tile.openstreetmap.org https://*.tile.openstreetmap.org " +
	"https://mc.yandex.ru https://*.mc.yandex.ru https://mc.yandex.md https://*.mc.yandex.md; " +
	"font-src 'self' data:; " +
	"connect-src 'self' https://mc.yandex.ru https://*.mc.yandex.ru https://mc.yandex.md https://*.mc.yandex.md " +
	"wss://mc.yandex.ru wss://*.mc.yandex.ru wss://mc.yandex.md wss://*.mc.yandex.md https://adstat.yandex.ru; " +
	"frame-src https://mc.yandex.ru https://mc.yandex.md; " +
	"object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

// SecurityHeaders добавляет базовые security-заголовки (§27) и Content-Security-Policy (TASK-295).
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", ContentSecurityPolicy)
		next.ServeHTTP(w, r)
	})
}

// CORS разрешает запросы с dev-фронтенда (localhost:5173).
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if strings.HasPrefix(origin, "http://localhost:") || strings.HasPrefix(origin, "https://localhost:") {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
