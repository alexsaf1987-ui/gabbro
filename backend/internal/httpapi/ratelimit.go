package httpapi

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// rateLimiter — in-memory скользящее окно по ключу (clientID/IP) (§8, D-002 single instance).
type rateLimiter struct {
	mu     sync.Mutex
	hits   map[string][]time.Time
	limit  int
	window time.Duration
	now    func() time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		hits:   make(map[string][]time.Time),
		limit:  limit,
		window: window,
		now:    time.Now,
	}
}

// allow регистрирует запрос и возвращает: можно ли продолжать; если нет — retry_after_sec.
func (rl *rateLimiter) allow(key string) (bool, int) {
	now := rl.now()
	cutoff := now.Add(-rl.window)

	rl.mu.Lock()
	defer rl.mu.Unlock()

	kept := rl.hits[key][:0]
	for _, t := range rl.hits[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= rl.limit {
		retry := int(kept[0].Add(rl.window).Sub(now).Seconds())
		if retry < 1 {
			retry = 1
		}
		rl.hits[key] = kept
		return false, retry
	}
	rl.hits[key] = append(kept, now)
	return true, 0
}

// rateLimit — middleware по лимиту из API.md §8 (429 RATE_LIMITED, details.retry_after_sec).
func rateLimit(rl *rateLimiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ok, retryAfter := rl.allow(clientIP(r))
		if !ok {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			writeError(w, http.StatusTooManyRequests, "RATE_LIMITED",
				"Слишком много запросов, попробуйте позже",
				map[string]any{"retry_after_sec": retryAfter})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// clientIP — IP клиента: первый X-Forwarded-For (за reverse-proxy) или RemoteAddr.
func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		first, _, _ := strings.Cut(forwarded, ",")
		return strings.TrimSpace(first)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
