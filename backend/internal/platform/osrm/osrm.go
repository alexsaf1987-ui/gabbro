// Package osrm — HTTP-клиент OSRM (автомобильные маршруты) с таймаутом, кэшем
// и валидацией координат (§13.4, §15, D-006). Реализует platform.Router.
package osrm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform"
)

// DefaultTTL — время жизни кэша маршрута (§15: разумное кэширование повторных запросов).
const DefaultTTL = 10 * time.Minute

const maxCacheEntries = 2048
const maxResponseBytes = 1 << 20

// Client — потокобезопасный клиент OSRM.
type Client struct {
	baseURL string
	http    *http.Client
	ttl     time.Duration
	now     func() time.Time

	mu    sync.Mutex
	cache map[string]cacheEntry
}

type cacheEntry struct {
	route     domain.RouteResult
	expiresAt time.Time
}

type osrmResponse struct {
	Code   string      `json:"code"`
	Routes []osrmRoute `json:"routes"`
}

type osrmRoute struct {
	Distance float64 `json:"distance"`
	Geometry string  `json:"geometry"`
}

// New создаёт клиент OSRM. baseURL — из env (D-006), timeout — из конфигурации (§15).
func New(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: timeout},
		ttl:     DefaultTTL,
		now:     time.Now,
		cache:   make(map[string]cacheEntry),
	}
}

// WithTTL переопределяет TTL кэша (для тестов).
func (c *Client) WithTTL(ttl time.Duration) *Client {
	c.ttl = ttl
	return c
}

// Route возвращает расстояние (метры) и геометрию маршрута from→to (encoded polyline, D-035).
// Запрашиваются альтернативы (D-043), из них выбирается кратчайшая по distance — цена
// доставки = база + км × ставка, поэтому «быстрейший, но длинный» маршрут не подходит.
// Сбой/пустой ответ/таймаут/нет валидного маршрута → *platform.UnavailableError{Service: "osrm"}
// без «ложной» цены и без выдуманного маршрута (§13.4, §15).
func (c *Client) Route(ctx context.Context, from, to domain.Coordinates) (domain.RouteResult, error) {
	if !from.IsValid() || !to.IsValid() {
		return domain.RouteResult{}, fmt.Errorf("osrm: невалидные координаты")
	}

	key := cacheKey(from, to)
	if result, ok := c.lookup(key); ok {
		return result, nil
	}

	// OSRM ожидает пары {lon},{lat} (WGS84); overview=full + geometries=polyline — линия для карты (D-035).
	// alternatives=true — OSRM отдаёт варианты маршрута, из которых берём кратчайший (D-043).
	url := fmt.Sprintf("%s/route/v1/driving/%s,%s;%s,%s?overview=full&geometries=polyline&alternatives=true&steps=false",
		c.baseURL,
		formatCoord(from.Lon), formatCoord(from.Lat),
		formatCoord(to.Lon), formatCoord(to.Lat),
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return domain.RouteResult{}, &platform.UnavailableError{Service: "osrm", Cause: err}
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return domain.RouteResult{}, &platform.UnavailableError{Service: "osrm", Cause: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return domain.RouteResult{}, &platform.UnavailableError{Service: "osrm", Cause: fmt.Errorf("HTTP %d", resp.StatusCode)}
	}

	var parsed osrmResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&parsed); err != nil {
		return domain.RouteResult{}, &platform.UnavailableError{Service: "osrm", Cause: err}
	}
	if parsed.Code != "Ok" || len(parsed.Routes) == 0 {
		return domain.RouteResult{}, &platform.UnavailableError{Service: "osrm", Cause: fmt.Errorf("code=%q routes=%d", parsed.Code, len(parsed.Routes))}
	}

	// D-043: выбираем минимальный distance среди валидных альтернатив (неотрицательная
	// дистанция, непустая геометрия). Нет валидных → 502, а не «ложная» цена (§15).
	var best *osrmRoute
	for i := range parsed.Routes {
		candidate := &parsed.Routes[i]
		distance := candidate.Distance
		if math.IsNaN(distance) || math.IsInf(distance, 0) || distance < 0 {
			continue
		}
		if strings.TrimSpace(candidate.Geometry) == "" {
			continue
		}
		if best == nil || distance < best.Distance {
			best = candidate
		}
	}
	if best == nil {
		return domain.RouteResult{}, &platform.UnavailableError{Service: "osrm", Cause: fmt.Errorf("нет валидного маршрута: code=%q routes=%d", parsed.Code, len(parsed.Routes))}
	}

	result := domain.RouteResult{DistanceMeters: best.Distance, Geometry: strings.TrimSpace(best.Geometry)}
	c.store(key, result)
	return result, nil
}

func (c *Client) lookup(key string) (domain.RouteResult, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.cache[key]
	if !ok {
		return domain.RouteResult{}, false
	}
	if c.now().After(entry.expiresAt) {
		delete(c.cache, key)
		return domain.RouteResult{}, false
	}
	return entry.route, true
}

func (c *Client) store(key string, route domain.RouteResult) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.cache) >= maxCacheEntries {
		// Сначала удаляем протухшие; если всё ещё полон — сброс (кэш не критичен).
		for k, entry := range c.cache {
			if c.now().After(entry.expiresAt) {
				delete(c.cache, k)
			}
		}
		if len(c.cache) >= maxCacheEntries {
			c.cache = make(map[string]cacheEntry)
		}
	}
	c.cache[key] = cacheEntry{route: route, expiresAt: c.now().Add(c.ttl)}
}

func cacheKey(from, to domain.Coordinates) string {
	return strings.Join([]string{coordKey(from), coordKey(to)}, ";")
}

func coordKey(c domain.Coordinates) string {
	return formatCoord(c.Lat) + "," + formatCoord(c.Lon)
}

func formatCoord(v float64) string {
	return strconv.FormatFloat(v, 'f', 6, 64)
}
