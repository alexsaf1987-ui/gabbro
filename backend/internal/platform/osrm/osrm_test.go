package osrm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform"
)

const okGeometry = "_p~iF~ps|U_ulLnnqC_mqNvxq`@"

// D-043: длинная (быстрейшая) альтернатива — первой, короткая — второй; выбрать нужно короткую.
const longGeometry = "kk~iIgk~lDjdFc_Hn_E__IzeFcdI"

const okBody = `{"code":"Ok","routes":[{"distance":10420.34,"geometry":"` + okGeometry + `"}]}`

const twoAlternativesBody = `{"code":"Ok","routes":[
	{"distance":52240.5,"duration":2556,"geometry":"` + longGeometry + `"},
	{"distance":10420.34,"duration":2670,"geometry":"` + okGeometry + `"}]}`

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

func wantRoutePath(t *testing.T) string {
	t.Helper()
	return "/route/v1/driving/28.505000,54.227900;28.654321,54.123456?overview=full&geometries=polyline&alternatives=true&steps=false"
}

func TestRouteSuccess(t *testing.T) {
	srv, calls := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.RequestURI(); got != wantRoutePath(t) {
			t.Errorf("URI = %s", got)
		}
		if ct := r.Header.Get("Accept"); ct != "application/json" {
			t.Errorf("Accept = %q", ct)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, okBody)
	})

	client := New(srv.URL, 3*time.Second)
	result, err := client.Route(context.Background(),
		domain.Coordinates{Lat: 54.2279, Lon: 28.5050},
		domain.Coordinates{Lat: 54.123456, Lon: 28.654321})
	if err != nil {
		t.Fatalf("Route: %v", err)
	}
	if result.DistanceMeters != 10420.34 {
		t.Fatalf("distance=%v, ожидается 10420.34", result.DistanceMeters)
	}
	if result.Geometry != okGeometry {
		t.Fatalf("geometry=%q, ожидается %q", result.Geometry, okGeometry)
	}
	if *calls != 1 {
		t.Fatalf("HTTP-вызовов=%d, ожидается 1", *calls)
	}
}

// D-043: из нескольких альтернатив выбирается минимальный distance — короткая вторая,
// а не первая (быстрейшая, но длинная); геометрия — выбранной альтернативы.
func TestRouteSelectsShortestAlternative(t *testing.T) {
	srv, calls := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.RequestURI(); got != wantRoutePath(t) {
			t.Errorf("URI = %s", got)
		}
		if got := r.URL.Query().Get("alternatives"); got != "true" {
			t.Errorf("alternatives = %q, ожидается true (D-043)", got)
		}
		fmt.Fprintln(w, twoAlternativesBody)
	})

	client := New(srv.URL, 3*time.Second)
	result, err := client.Route(context.Background(),
		domain.Coordinates{Lat: 54.2279, Lon: 28.5050},
		domain.Coordinates{Lat: 54.123456, Lon: 28.654321})
	if err != nil {
		t.Fatalf("Route: %v", err)
	}
	if result.DistanceMeters != 10420.34 {
		t.Fatalf("distance=%v, ожидается кратчайшая 10420.34 (не 52240.5)", result.DistanceMeters)
	}
	if result.Geometry != okGeometry {
		t.Fatalf("geometry=%q, ожидается геометрия выбранной короткой альтернативы %q", result.Geometry, okGeometry)
	}
	if *calls != 1 {
		t.Fatalf("HTTP-вызовов=%d, ожидается 1", *calls)
	}
}

// D-043: невалидные альтернативы (отрицательная дистанция, пустая/отсутствующая геометрия)
// пропускаются — выбирается следующая валидная.
func TestRouteSkipsInvalidAlternatives(t *testing.T) {
	bodies := map[string]string{
		"отрицательная дистанция": `{"code":"Ok","routes":[{"distance":-1,"geometry":"bad"},{"distance":10420.34,"geometry":"` + okGeometry + `"}]}`,
		"пустая геометрия":        `{"code":"Ok","routes":[{"distance":5000,"geometry":"   "},{"distance":10420.34,"geometry":"` + okGeometry + `"}]}`,
		"геометрии нет":           `{"code":"Ok","routes":[{"distance":5000},{"distance":10420.34,"geometry":"` + okGeometry + `"}]}`,
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			srv, _ := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprintln(w, body)
			})
			client := New(srv.URL, 3*time.Second)
			result, err := client.Route(context.Background(),
				domain.Coordinates{Lat: 54.2279, Lon: 28.5050},
				domain.Coordinates{Lat: 54.123456, Lon: 28.654321})
			if err != nil {
				t.Fatalf("Route: %v", err)
			}
			if result.DistanceMeters != 10420.34 {
				t.Fatalf("distance=%v, ожидается валидная 10420.34", result.DistanceMeters)
			}
			if result.Geometry != okGeometry {
				t.Fatalf("geometry=%q, ожидается %q", result.Geometry, okGeometry)
			}
		})
	}
}

// D-043: все альтернативы невалидны → 502 UnavailableError{osrm} без «ложной» цены (§15).
func TestRouteAllAlternativesInvalid(t *testing.T) {
	body := `{"code":"Ok","routes":[{"distance":-5,"geometry":"abc"},{"distance":10,"geometry":"   "},{"distance":42}]}`
	srv, _ := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, body)
	})

	client := New(srv.URL, 3*time.Second)
	_, err := client.Route(context.Background(),
		domain.Coordinates{Lat: 54.2279, Lon: 28.5050},
		domain.Coordinates{Lat: 54.123456, Lon: 28.654321})

	var unavailable *platform.UnavailableError
	if !errors.As(err, &unavailable) || unavailable.Service != "osrm" {
		t.Fatalf("ожидался *platform.UnavailableError{osrm}, получено %v", err)
	}
}

func TestRouteCachesRepeatedRequests(t *testing.T) {
	srv, calls := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, twoAlternativesBody)
	})

	client := New(srv.URL, 3*time.Second)
	from := domain.Coordinates{Lat: 54.2279, Lon: 28.5050}
	to := domain.Coordinates{Lat: 54.123456, Lon: 28.654321}

	for i := 0; i < 5; i++ {
		result, err := client.Route(context.Background(), from, to)
		if err != nil {
			t.Fatalf("Route #%d: %v", i, err)
		}
		// Кэш хранит выбранный кратчайший маршрут: и расстояние, и геометрию (D-035, D-043).
		if result.Geometry != okGeometry {
			t.Fatalf("Route #%d: geometry=%q, ожидается из кэша %q", i, result.Geometry, okGeometry)
		}
		if result.DistanceMeters != 10420.34 {
			t.Fatalf("Route #%d: distance=%v из кэша", i, result.DistanceMeters)
		}
	}
	if *calls != 1 {
		t.Fatalf("HTTP-вызовов=%d, ожидается 1 (кэш повторных маршрутов, §15)", *calls)
	}
}

func TestRouteCacheExpires(t *testing.T) {
	srv, calls := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintln(w, okBody)
	})

	client := New(srv.URL, 3*time.Second).WithTTL(40 * time.Millisecond)
	from := domain.Coordinates{Lat: 54.2279, Lon: 28.5050}
	to := domain.Coordinates{Lat: 54.123456, Lon: 28.654321}

	if _, err := client.Route(context.Background(), from, to); err != nil {
		t.Fatalf("Route: %v", err)
	}
	time.Sleep(60 * time.Millisecond)
	if _, err := client.Route(context.Background(), from, to); err != nil {
		t.Fatalf("Route после TTL: %v", err)
	}
	if *calls != 2 {
		t.Fatalf("HTTP-вызовов=%d, ожидается 2 (после истечения TTL)", *calls)
	}
}

func TestRouteHTTPError(t *testing.T) {
	srv, _ := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusBadGateway)
	})

	client := New(srv.URL, 3*time.Second)
	_, err := client.Route(context.Background(),
		domain.Coordinates{Lat: 54.2279, Lon: 28.5050},
		domain.Coordinates{Lat: 54.123456, Lon: 28.654321})

	var unavailable *platform.UnavailableError
	if !errors.As(err, &unavailable) || unavailable.Service != "osrm" {
		t.Fatalf("ожидался *platform.UnavailableError{osrm}, получено %v", err)
	}
}

func TestRouteBadPayloads(t *testing.T) {
	bodies := []string{
		`{"code":"NoRoute","routes":[]}`,
		`{"code":"Ok","routes":[]}`,
		`not json at all`,
		`{"code":"Ok","routes":[{"distance":-5,"geometry":"abc"}]}`,
		// Отсутствующая/пустая геометрия — не выдумываем маршрут (D-035).
		`{"code":"Ok","routes":[{"distance":10420}]}`,
		`{"code":"Ok","routes":[{"distance":10420,"geometry":"   "}]}`,
	}
	for _, body := range bodies {
		srv, _ := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprintln(w, body)
		})
		client := New(srv.URL, 3*time.Second)
		_, err := client.Route(context.Background(),
			domain.Coordinates{Lat: 54.2279, Lon: 28.5050},
			domain.Coordinates{Lat: 54.123456, Lon: 28.654321})
		var unavailable *platform.UnavailableError
		if !errors.As(err, &unavailable) {
			t.Fatalf("тело %q: ожидался *platform.UnavailableError, получено %v", body, err)
		}
	}
}

func TestRouteTimeout(t *testing.T) {
	srv, _ := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(300 * time.Millisecond)
		fmt.Fprintln(w, okBody)
	})

	client := New(srv.URL, 40*time.Millisecond)
	_, err := client.Route(context.Background(),
		domain.Coordinates{Lat: 54.2279, Lon: 28.5050},
		domain.Coordinates{Lat: 54.123456, Lon: 28.654321})

	var unavailable *platform.UnavailableError
	if !errors.As(err, &unavailable) || unavailable.Service != "osrm" {
		t.Fatalf("ожидался *platform.UnavailableError{osrm} (timeout), получено %v", err)
	}
	if unavailable.Cause == nil {
		t.Fatal("причина (timeout) должна сохраняться для логов")
	}
}

func TestRouteRejectsInvalidCoordinates(t *testing.T) {
	client := New("http://unused", time.Second)
	_, err := client.Route(context.Background(),
		domain.Coordinates{Lat: 91, Lon: 0},
		domain.Coordinates{Lat: 54, Lon: 28})
	if err == nil {
		t.Fatal("ожидалась ошибка невалидных координат")
	}
	var unavailable *platform.UnavailableError
	if errors.As(err, &unavailable) {
		t.Fatal("невалидные координаты не должны трактоваться как недоступность сервиса")
	}
	if !strings.Contains(err.Error(), "координат") {
		t.Fatalf("ошибка не объясняет причину: %v", err)
	}
}
