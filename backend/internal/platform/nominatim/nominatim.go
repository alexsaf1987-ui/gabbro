// Package nominatim — HTTP-клиент Nominatim (геокодинг адресов) с таймаутом, кэшем
// и идентифицирующим User-Agent (§13.3, §15, D-006). Реализует platform.Geocoder.
package nominatim

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform"
)

// DefaultTTL — время жизни кэша геокодинга (§15: разумное кэширование повторных запросов).
const DefaultTTL = 24 * time.Hour

const maxCacheEntries = 2048
const maxResponseBytes = 1 << 20

// viewboxDeltaDeg — «запас» вокруг координат склада для viewbox-смещения (D-033 п.3):
// внутри области (±1°) ближайшие к складу результаты поднимаются в выдаче.
const viewboxDeltaDeg = 1.0

// defaultCountryCodes — прежний фильтр стран Nominatim (D-032): склад в Беларуси.
// Переопределяется env-переменной NOMINATIM_COUNTRY_CODES (демо-профиль «Москва» — ru, D-050).
const defaultCountryCodes = "by"

// Client — потокобезопасный клиент Nominatim.
type Client struct {
	baseURL   string
	userAgent string
	http      *http.Client
	ttl       time.Duration
	now       func() time.Time

	// viewbox — «left,top,right,bottom» (min_lon,max_lat,max_lon,min_lat) для смещения
	// поиска к складу; пусто — без смещения (D-033, TASK-150).
	viewbox string

	// countryCodes — фильтр стран Nominatim (D-032, TASK-265); пусто — параметр не отправляется.
	countryCodes string

	mu    sync.Mutex
	cache map[string]cacheEntry
}

type cacheEntry struct {
	results   []domain.GeocodeResult
	expiresAt time.Time
}

type nominatimResult struct {
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	DisplayName string `json:"display_name"`
}

// New создаёт клиент Nominatim. baseURL и userAgent — из конфигурации (D-006);
// Nominatim требует указывать идентифицирующий User-Agent.
func New(baseURL, userAgent string, timeout time.Duration) *Client {
	return &Client{
		baseURL:      strings.TrimRight(baseURL, "/"),
		userAgent:    userAgent,
		http:         &http.Client{Timeout: timeout},
		ttl:          DefaultTTL,
		now:          time.Now,
		cache:        make(map[string]cacheEntry),
		countryCodes: defaultCountryCodes,
	}
}

// WithCountryCodes переопределяет фильтр стран Nominatim (D-032, TASK-265):
// `ru` — демо-профиль «Москва» (D-050), пустая строка — параметр не отправляется.
func (c *Client) WithCountryCodes(codes string) *Client {
	c.countryCodes = strings.TrimSpace(codes)
	return c
}

// WithTTL переопределяет TTL кэша (для тестов).
func (c *Client) WithTTL(ttl time.Duration) *Client {
	c.ttl = ttl
	return c
}

// WithViewbox включает viewbox-смещение к координатам склада (D-033 п.3): поиск получает
// «запас» ±viewboxDeltaDeg вокруг склада и потому находит адрес даже без указания города.
// Некорректные координаты игнорируются (смещение не включается, поведение прежнее).
func (c *Client) WithViewbox(centerLat, centerLon float64) *Client {
	center := domain.Coordinates{Lat: centerLat, Lon: centerLon}
	if !center.IsValid() {
		return c
	}
	left := centerLon - viewboxDeltaDeg
	right := centerLon + viewboxDeltaDeg
	top := centerLat + viewboxDeltaDeg
	bottom := centerLat - viewboxDeltaDeg
	c.viewbox = fmt.Sprintf("%.4f,%.4f,%.4f,%.4f", left, top, right, bottom)
	return c
}

// Geocode возвращает до 5 кандидатов по текстовому адресу. Пустой результат — корректный
// случай «не найдено» ([] без ошибки). Сбой/таймаут → *platform.UnavailableError{Service: "nominatim"}.
func (c *Client) Geocode(ctx context.Context, query string) ([]domain.GeocodeResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("nominatim: пустой запрос")
	}

	key := strings.ToLower(query)
	if results, ok := c.lookup(key); ok {
		return results, nil
	}

	// countrycodes (D-032/TASK-265): дефолт by (склад в Борисове), демо-профиль задаёт ru —
	// меньше «мусорных» кандидатов; пустое значение параметр не отправляет.
	// viewbox+bounded=0 (D-033 п.3): смещаем выдачу к складу, не ограничивая поиск областью.
	params := url.Values{}
	params.Set("q", query)
	params.Set("format", "jsonv2")
	params.Set("limit", "5")
	params.Set("accept-language", "ru")
	if c.countryCodes != "" {
		params.Set("countrycodes", c.countryCodes)
	}
	if c.viewbox != "" {
		params.Set("viewbox", c.viewbox)
		params.Set("bounded", "0")
	}
	reqURL := c.baseURL + "/search?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, &platform.UnavailableError{Service: "nominatim", Cause: err}
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, &platform.UnavailableError{Service: "nominatim", Cause: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, &platform.UnavailableError{Service: "nominatim", Cause: fmt.Errorf("HTTP %d", resp.StatusCode)}
	}

	var parsed []nominatimResult
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&parsed); err != nil {
		return nil, &platform.UnavailableError{Service: "nominatim", Cause: err}
	}

	results := make([]domain.GeocodeResult, 0, len(parsed))
	for _, item := range parsed {
		lat, latErr := strconv.ParseFloat(strings.TrimSpace(item.Lat), 64)
		lon, lonErr := strconv.ParseFloat(strings.TrimSpace(item.Lon), 64)
		coords := domain.Coordinates{Lat: lat, Lon: lon}
		if latErr != nil || lonErr != nil || !coords.IsValid() || item.DisplayName == "" {
			continue // невалидные/пустые записи внешнего сервиса не разбивают запрос (§15)
		}
		results = append(results, domain.GeocodeResult{DisplayName: item.DisplayName, Lat: lat, Lon: lon})
	}

	c.store(key, results)
	return results, nil
}

// nominatimReverseResult — ответ Nominatim /reverse. При ненайденном адресе Nominatim
// возвращает 200 с объектом {"error":"Unable to geocode"} — это не сбой сервиса (D-034).
type nominatimReverseResult struct {
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	DisplayName string `json:"display_name"`
	Error       string `json:"error"`
}

// Reverse возвращает адрес для точки (D-034, API.md §5.11). Честный случай «рядом адреса нет» —
// результат с пустым DisplayName и координатами запроса (без выдуманного адреса).
// Некорректные координаты → ошибка до HTTP; сбой/таймаут → *platform.UnavailableError{nominatim}.
func (c *Client) Reverse(ctx context.Context, coords domain.Coordinates) (domain.GeocodeResult, error) {
	empty := domain.GeocodeResult{Lat: coords.Lat, Lon: coords.Lon}
	if !coords.IsValid() {
		return domain.GeocodeResult{}, fmt.Errorf("nominatim: некорректные координаты")
	}

	key := fmt.Sprintf("reverse:%.5f,%.5f", coords.Lat, coords.Lon)
	if results, ok := c.lookup(key); ok {
		if len(results) == 0 {
			return empty, nil
		}
		return results[0], nil
	}

	params := url.Values{}
	params.Set("lat", strconv.FormatFloat(coords.Lat, 'f', 6, 64))
	params.Set("lon", strconv.FormatFloat(coords.Lon, 'f', 6, 64))
	params.Set("format", "jsonv2")
	params.Set("accept-language", "ru")
	params.Set("zoom", "18")
	params.Set("addressdetails", "1")
	reqURL := c.baseURL + "/reverse?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return domain.GeocodeResult{}, &platform.UnavailableError{Service: "nominatim", Cause: err}
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return domain.GeocodeResult{}, &platform.UnavailableError{Service: "nominatim", Cause: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return domain.GeocodeResult{}, &platform.UnavailableError{Service: "nominatim", Cause: fmt.Errorf("HTTP %d", resp.StatusCode)}
	}

	var parsed nominatimReverseResult
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&parsed); err != nil {
		return domain.GeocodeResult{}, &platform.UnavailableError{Service: "nominatim", Cause: err}
	}

	if parsed.Error != "" || parsed.DisplayName == "" {
		c.store(key, nil) // «рядом адреса нет» кэшируется как пустой результат
		return empty, nil
	}

	lat, latErr := strconv.ParseFloat(strings.TrimSpace(parsed.Lat), 64)
	lon, lonErr := strconv.ParseFloat(strings.TrimSpace(parsed.Lon), 64)
	if latErr != nil || lonErr != nil || !(domain.Coordinates{Lat: lat, Lon: lon}).IsValid() {
		lat, lon = coords.Lat, coords.Lon // адрес есть, но координаты ответа битые — отдаём запрошенные
	}
	result := domain.GeocodeResult{DisplayName: parsed.DisplayName, Lat: lat, Lon: lon}
	c.store(key, []domain.GeocodeResult{result})
	return result, nil
}

func (c *Client) lookup(key string) ([]domain.GeocodeResult, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.cache[key]
	if !ok {
		return nil, false
	}
	if c.now().After(entry.expiresAt) {
		delete(c.cache, key)
		return nil, false
	}
	return entry.results, true
}

func (c *Client) store(key string, results []domain.GeocodeResult) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.cache) >= maxCacheEntries {
		for k, entry := range c.cache {
			if c.now().After(entry.expiresAt) {
				delete(c.cache, k)
			}
		}
		if len(c.cache) >= maxCacheEntries {
			c.cache = make(map[string]cacheEntry)
		}
	}
	c.cache[key] = cacheEntry{results: results, expiresAt: c.now().Add(c.ttl)}
}
