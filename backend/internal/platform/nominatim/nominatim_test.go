package nominatim

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform"
)

const okBody = `[
  {"lat":"54.2279","lon":"28.5050","display_name":"Борисов, Минская область, Беларусь"},
  {"lat":"54.123456","lon":"28.654321","display_name":"Минск, Беларусь"}
]`

func newTestServer(t *testing.T, handler http.HandlerFunc) (*httptest.Server, *int64) {
	t.Helper()
	var calls int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&calls, 1)
		handler(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func TestGeocodeSuccess(t *testing.T) {
	srv, calls := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if got := q.Get("q"); got != "Борисов" {
			t.Errorf("q = %q, ожидается Борисов", got)
		}
		// Прежние параметры (D-032/D-014) не должны меняться без viewbox-смещения.
		want := map[string]string{
			"format":          "jsonv2",
			"limit":           "5",
			"accept-language": "ru",
			"countrycodes":    "by",
		}
		for key, value := range want {
			if got := q.Get(key); got != value {
				t.Errorf("%s = %q, ожидается %q (URI: %s)", key, got, value, r.URL.RequestURI())
			}
		}
		if q.Has("viewbox") || q.Has("bounded") {
			t.Errorf("без смещения не должно быть viewbox/bounded: %s", r.URL.RequestURI())
		}
		if ua := r.Header.Get("User-Agent"); ua != "gabbro-test/1.0 (+https://example.by)" {
			t.Errorf("User-Agent = %q", ua)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, okBody)
	})

	client := New(srv.URL, "gabbro-test/1.0 (+https://example.by)", 3*time.Second)
	results, err := client.Geocode(context.Background(), "Борисов")
	if err != nil {
		t.Fatalf("Geocode: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("кандидатов=%d, ожидается 2: %+v", len(results), results)
	}
	if results[0].DisplayName != "Борисов, Минская область, Беларусь" ||
		results[0].Lat != 54.2279 || results[0].Lon != 28.5050 {
		t.Fatalf("кандидат[0]=%+v", results[0])
	}
	if *calls != 1 {
		t.Fatalf("HTTP-вызовов=%d, ожидается 1", *calls)
	}
}

func TestGeocodeViewboxBias(t *testing.T) {
	srv, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if got := q.Get("viewbox"); got != "27.5050,55.2279,29.5050,53.2279" {
			t.Errorf("viewbox = %q, ожидается смещение ±1° вокруг склада", got)
		}
		if got := q.Get("bounded"); got != "0" {
			t.Errorf("bounded = %q, ожидается 0 (смещение, но не ограничение)", got)
		}
		// Прежние параметры сохраняются вместе со смещением.
		if q.Get("countrycodes") != "by" || q.Get("limit") != "5" ||
			q.Get("accept-language") != "ru" || q.Get("format") != "jsonv2" {
			t.Errorf("параметры запроса изменились: %s", r.URL.RequestURI())
		}
		fmt.Fprintln(w, okBody)
	})

	client := New(srv.URL, "gabbro-test/1.0", time.Second).WithViewbox(54.2279, 28.5050)
	if _, err := client.Geocode(context.Background(), "Комсомольская 39"); err != nil {
		t.Fatalf("Geocode: %v", err)
	}
}

func TestGeocodeCountryCodesOverride(t *testing.T) {
	srv, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("countrycodes"); got != "ru" {
			t.Errorf("countrycodes = %q, ожидается ru (демо-профиль «Москва», TASK-265)", got)
		}
		fmt.Fprintln(w, okBody)
	})

	client := New(srv.URL, "gabbro-test/1.0", time.Second).WithCountryCodes("ru")
	if _, err := client.Geocode(context.Background(), "Мытищи"); err != nil {
		t.Fatalf("Geocode: %v", err)
	}
}

func TestGeocodeCountryCodesDisabled(t *testing.T) {
	srv, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("countrycodes") {
			t.Errorf("пустой фильтр не должен отправлять countrycodes: %s", r.URL.RequestURI())
		}
		fmt.Fprintln(w, `[]`)
	})

	client := New(srv.URL, "gabbro-test/1.0", time.Second).WithCountryCodes("")
	if _, err := client.Geocode(context.Background(), "Любой адрес"); err != nil {
		t.Fatalf("Geocode: %v", err)
	}
}

func TestGeocodeInvalidViewboxIgnored(t *testing.T) {
	srv, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("viewbox") {
			t.Errorf("некорректный склад не должен включать смещение: %s", r.URL.RequestURI())
		}
		fmt.Fprintln(w, `[]`)
	})

	client := New(srv.URL, "gabbro-test/1.0", time.Second).WithViewbox(999, 999)
	if _, err := client.Geocode(context.Background(), "Борисов"); err != nil {
		t.Fatalf("Geocode: %v", err)
	}
}

func TestGeocodeEmptyResultIsNotError(t *testing.T) {
	srv, _ := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, `[]`)
	})

	client := New(srv.URL, "gabbro-test/1.0", time.Second)
	results, err := client.Geocode(context.Background(), "нигде такой улицы нет")
	if err != nil {
		t.Fatalf("пустой ответ не должен быть ошибкой (§15): %v", err)
	}
	if results == nil || len(results) != 0 {
		t.Fatalf("ожидался пустой не-nil срез, получено %v", results)
	}
}

func TestGeocodeSkipsMalformedEntries(t *testing.T) {
	body := `[
	  {"lat":"abc","lon":"28.5","display_name":"битые координаты"},
	  {"lat":"54.2","lon":"28.5","display_name":""},
	  {"lat":"54.2","lon":"28.5","display_name":"валидный"}
	]`
	srv, _ := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, body)
	})

	client := New(srv.URL, "gabbro-test/1.0", time.Second)
	results, err := client.Geocode(context.Background(), "улица")
	if err != nil {
		t.Fatalf("Geocode: %v", err)
	}
	if len(results) != 1 || results[0].DisplayName != "валидный" {
		t.Fatalf("битые записи должны отбрасываться, получено %+v", results)
	}
}

func TestGeocodeCachesRepeatedRequests(t *testing.T) {
	srv, calls := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, okBody)
	})

	client := New(srv.URL, "gabbro-test/1.0", time.Second)
	for i := 0; i < 4; i++ {
		if _, err := client.Geocode(context.Background(), "Борисов"); err != nil {
			t.Fatalf("Geocode #%d: %v", i, err)
		}
	}
	if *calls != 1 {
		t.Fatalf("HTTP-вызовов=%d, ожидается 1 (кэш, §15)", *calls)
	}
}

func TestGeocodeCacheExpires(t *testing.T) {
	srv, calls := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, okBody)
	})

	client := New(srv.URL, "gabbro-test/1.0", time.Second).WithTTL(40 * time.Millisecond)
	if _, err := client.Geocode(context.Background(), "Борисов"); err != nil {
		t.Fatalf("Geocode: %v", err)
	}
	time.Sleep(60 * time.Millisecond)
	if _, err := client.Geocode(context.Background(), "Борисов"); err != nil {
		t.Fatalf("Geocode после TTL: %v", err)
	}
	if *calls != 2 {
		t.Fatalf("HTTP-вызовов=%d, ожидается 2 (после истечения TTL)", *calls)
	}
}

func TestGeocodeHTTPError(t *testing.T) {
	srv, _ := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusServiceUnavailable)
	})

	client := New(srv.URL, "gabbro-test/1.0", time.Second)
	_, err := client.Geocode(context.Background(), "Борисов")
	var unavailable *platform.UnavailableError
	if !errors.As(err, &unavailable) || unavailable.Service != "nominatim" {
		t.Fatalf("ожидался *platform.UnavailableError{nominatim}, получено %v", err)
	}
}

func TestGeocodeMalformedJSON(t *testing.T) {
	srv, _ := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, `not json`)
	})

	client := New(srv.URL, "gabbro-test/1.0", time.Second)
	_, err := client.Geocode(context.Background(), "Борисов")
	var unavailable *platform.UnavailableError
	if !errors.As(err, &unavailable) {
		t.Fatalf("ожидался *platform.UnavailableError, получено %v", err)
	}
}

func TestGeocodeTimeout(t *testing.T) {
	srv, _ := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(300 * time.Millisecond)
		fmt.Fprintln(w, okBody)
	})

	client := New(srv.URL, "gabbro-test/1.0", 40*time.Millisecond)
	_, err := client.Geocode(context.Background(), "Борисов")
	var unavailable *platform.UnavailableError
	if !errors.As(err, &unavailable) || unavailable.Service != "nominatim" {
		t.Fatalf("ожидался *platform.UnavailableError{nominatim} (timeout), получено %v", err)
	}
	if unavailable.Cause == nil {
		t.Fatal("причина (timeout) должна сохраняться для логов")
	}
}

func TestGeocodeEmptyQueryRejected(t *testing.T) {
	client := New("http://unused", "gabbro-test/1.0", time.Second)
	_, err := client.Geocode(context.Background(), "   ")
	if err == nil {
		t.Fatal("пустой запрос должен отклоняться до HTTP")
	}
	var unavailable *platform.UnavailableError
	if errors.As(err, &unavailable) {
		t.Fatal("пустой запрос не должен трактоваться как недоступность сервиса")
	}
}

func TestReverseSuccess(t *testing.T) {
	srv, calls := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/reverse" {
			t.Errorf("path = %s, ожидается /reverse", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("lat") != "54.043225" || q.Get("lon") != "28.085944" {
			t.Errorf("lat/lon = %q/%q", q.Get("lat"), q.Get("lon"))
		}
		if q.Get("format") != "jsonv2" || q.Get("accept-language") != "ru" || q.Get("zoom") != "18" {
			t.Errorf("параметры запроса: %s", r.URL.RequestURI())
		}
		fmt.Fprintln(w, `{"lat":"54.0432249","lon":"28.0859443","display_name":"39, Комсомольская улица, Смолевичи, Беларусь"}`)
	})

	client := New(srv.URL, "gabbro-test/1.0", time.Second)
	result, err := client.Reverse(context.Background(), domain.Coordinates{Lat: 54.043225, Lon: 28.085944})
	if err != nil {
		t.Fatalf("Reverse: %v", err)
	}
	if result.DisplayName != "39, Комсомольская улица, Смолевичи, Беларусь" || result.Lat != 54.0432249 {
		t.Fatalf("result=%+v", result)
	}
	if *calls != 1 {
		t.Fatalf("HTTP-вызовов=%d, ожидается 1", *calls)
	}
}

func TestReverseNotFoundIsEmptyResult(t *testing.T) {
	srv, _ := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		// Так Nominatim отвечает, когда рядом с точкой адреса нет.
		fmt.Fprintln(w, `{"error":"Unable to geocode"}`)
	})

	client := New(srv.URL, "gabbro-test/1.0", time.Second)
	result, err := client.Reverse(context.Background(), domain.Coordinates{Lat: 54.02, Lon: 28.1})
	if err != nil {
		t.Fatalf("«нет адреса» не должно быть ошибкой сервиса (D-034): %v", err)
	}
	if result.DisplayName != "" || result.Lat != 54.02 || result.Lon != 28.1 {
		t.Fatalf("ожидался пустой адрес с координатами запроса, получено %+v", result)
	}
}

func TestReverseCachesRepeatedRequests(t *testing.T) {
	srv, calls := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, `{"lat":"54.0432249","lon":"28.0859443","display_name":"39, Комсомольская"}`)
	})

	client := New(srv.URL, "gabbro-test/1.0", time.Second)
	for i := 0; i < 3; i++ {
		if _, err := client.Reverse(context.Background(), domain.Coordinates{Lat: 54.043225, Lon: 28.085944}); err != nil {
			t.Fatalf("Reverse #%d: %v", i, err)
		}
	}
	if *calls != 1 {
		t.Fatalf("HTTP-вызовов=%d, ожидается 1 (кэш, §15)", *calls)
	}
}

func TestReverseHTTPError(t *testing.T) {
	srv, _ := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusServiceUnavailable)
	})

	client := New(srv.URL, "gabbro-test/1.0", time.Second)
	_, err := client.Reverse(context.Background(), domain.Coordinates{Lat: 54.1, Lon: 28.5})
	var unavailable *platform.UnavailableError
	if !errors.As(err, &unavailable) || unavailable.Service != "nominatim" {
		t.Fatalf("ожидался *platform.UnavailableError{nominatim}, получено %v", err)
	}
}

func TestReverseInvalidCoordinatesRejectedBeforeHTTP(t *testing.T) {
	client := New("http://unused", "gabbro-test/1.0", time.Second)
	_, err := client.Reverse(context.Background(), domain.Coordinates{Lat: 999, Lon: 28.5})
	if err == nil {
		t.Fatal("некорректные координаты должны отклоняться до HTTP")
	}
	var unavailable *platform.UnavailableError
	if errors.As(err, &unavailable) {
		t.Fatal("некорректные координаты — не недоступность сервиса")
	}
}
