package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gabbro/backend/internal/config"
	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform"
	"gabbro/backend/internal/usecase"
)

// stubTariffRepo — фиксированный список тарифов (§14).
type stubTariffRepo struct {
	tariffs []domain.DeliveryTariff
	err     error
}

func (s *stubTariffRepo) ListActive(context.Context) ([]domain.DeliveryTariff, error) {
	return s.tariffs, s.err
}

// stubRouter — управляемый OSRM.
type stubRouter struct {
	distanceMeters float64
	geometry       string
	err            error
}

func (s *stubRouter) Route(context.Context, domain.Coordinates, domain.Coordinates) (domain.RouteResult, error) {
	if s.err != nil {
		return domain.RouteResult{}, s.err
	}
	return domain.RouteResult{DistanceMeters: s.distanceMeters, Geometry: s.geometry}, nil
}

func seededTariffList() []domain.DeliveryTariff {
	return []domain.DeliveryTariff{
		{ID: 1, Name: "До 1.5 т", MaxWeightKg: 1500, BaseRateMinor: 5000, PerKmRateMinor: 100, IsActive: true, SortOrder: 10},
		{ID: 2, Name: "До 5 т", MaxWeightKg: 5000, BaseRateMinor: 10000, PerKmRateMinor: 150, IsActive: true, SortOrder: 20},
		{ID: 3, Name: "До 20 т", MaxWeightKg: 20000, BaseRateMinor: 20000, PerKmRateMinor: 250, IsActive: true, SortOrder: 30},
	}
}

func buildQuoteRouter(
	product *mockProductRepo,
	tariffs *stubTariffRepo,
	router *stubRouter,
) http.Handler {
	productUC := usecase.NewProductUsecase(product, seedVAT())
	cartUC := usecase.NewCartUsecase(product, seedVAT())
	deliveryUC := usecase.NewDeliveryUsecase(
		cartUC,
		tariffs,
		router,
		domain.Coordinates{Lat: 54.2279, Lon: 28.5050},
	)
	return NewRouter(config.Config{}, Dependencies{ProductUC: productUC, DeliveryUC: deliveryUC})
}

func seedProductRepo() *mockProductRepo {
	return &mockProductRepo{byID: map[int64]domain.Product{
		1: {ID: 1, Name: "Плитка габбро-диабаз 80×80×50 мм", SizeMM: "80x80x50",
			PcsPerM2: 121, WeightPerM2: 123, PriceBYNMinor: 220000, IsActive: true},
	}}
}

const exampleQuoteBody = `{"items":[{"product_id":1,"area_m2":12.5}],"destination":{"lat":54.123456,"lon":28.654321}}`

func postQuote(t *testing.T, router http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/delivery/quote", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// TestQuoteExample — пример API.md §5.4 с НДС 10 % (3025000/11563/3036563), DTO-ответ
// и аддитивная геометрия (D-035).
func TestQuoteExample(t *testing.T) {
	const geometry = "_p~iF~ps|U_ulLnnqC"
	router := buildQuoteRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()},
		&stubRouter{distanceMeters: 10420, geometry: geometry})

	rec := postQuote(t, router, exampleQuoteBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
	}

	var body struct {
		Currency           string  `json:"currency"`
		ProductsTotalMinor int64   `json:"products_total_minor"`
		TotalWeightKg      float64 `json:"total_weight_kg"`
		DistanceKm         float64 `json:"distance_km"`
		RouteGeometry      string  `json:"route_geometry"`
		DeliveryTotalMinor int64   `json:"delivery_total_minor"`
		TotalMinor         int64   `json:"total_minor"`
		Transport          struct {
			TariffID    int64   `json:"tariff_id"`
			Name        string  `json:"name"`
			MaxWeightKg float64 `json:"max_weight_kg"`
		} `json:"transport"`
		Lines []struct {
			ProductID      int64   `json:"product_id"`
			Quantity       int64   `json:"quantity"`
			WeightKg       float64 `json:"weight_kg"`
			UnitPriceMinor int64   `json:"unit_price_minor"`
			LineTotalMinor int64   `json:"line_total_minor"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("ответ не JSON: %v", err)
	}
	if body.Currency != "BYN" {
		t.Fatalf("currency=%q", body.Currency)
	}
	if body.ProductsTotalMinor != 3025000 || body.TotalWeightKg != 1537.5 {
		t.Fatalf("products_total=%d weight=%v (ожидается 3025000 — цена с НДС)", body.ProductsTotalMinor, body.TotalWeightKg)
	}
	if body.DistanceKm != 10.42 {
		t.Fatalf("distance_km=%v, ожидается 10.42", body.DistanceKm)
	}
	if body.RouteGeometry != geometry {
		t.Fatalf("route_geometry=%q, ожидается %q (аддитивное поле §5.4, D-035)", body.RouteGeometry, geometry)
	}
	if body.Transport.TariffID != 2 || body.Transport.Name != "До 5 т" || body.Transport.MaxWeightKg != 5000 {
		t.Fatalf("transport=%+v", body.Transport)
	}
	if body.DeliveryTotalMinor != 11563 || body.TotalMinor != 3036563 {
		t.Fatalf("delivery=%d total=%d (ожидается 11563/3036563)", body.DeliveryTotalMinor, body.TotalMinor)
	}
	if len(body.Lines) != 1 || body.Lines[0].Quantity != 1513 ||
		body.Lines[0].WeightKg != 1537.5 || body.Lines[0].UnitPriceMinor != 242000 ||
		body.Lines[0].LineTotalMinor != 3025000 {
		t.Fatalf("lines=%+v", body.Lines)
	}
}

func assertAPIError(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) map[string]any {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status=%d, ожидается %d (тело=%s)", rec.Code, wantStatus, rec.Body.String())
	}
	var body struct {
		Error struct {
			Code    string         `json:"code"`
			Message string         `json:"message"`
			Details map[string]any `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("ответ не JSON §26: %v", err)
	}
	if body.Error.Code != wantCode {
		t.Fatalf("code=%q, ожидается %q", body.Error.Code, wantCode)
	}
	return body.Error.Details
}

func TestQuoteEmptyItems(t *testing.T) {
	router := buildQuoteRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()}, &stubRouter{distanceMeters: 10420})

	rec := postQuote(t, router, `{"items":[],"destination":{"lat":54,"lon":28}}`)
	details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	if _, ok := details["items"]; !ok {
		t.Fatalf("details без ключа items: %v", details)
	}
}

func TestQuoteDuplicates(t *testing.T) {
	router := buildQuoteRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()}, &stubRouter{distanceMeters: 10420})

	rec := postQuote(t, router, `{"items":[{"product_id":1,"area_m2":5},{"product_id":1,"area_m2":5}],"destination":{"lat":54,"lon":28}}`)
	assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
}

func TestQuoteValidationDestination(t *testing.T) {
	router := buildQuoteRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()}, &stubRouter{distanceMeters: 10420})

	rec := postQuote(t, router, `{"items":[{"product_id":1,"area_m2":1}],"destination":{"lat":91,"lon":28}}`)
	details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	if _, ok := details["destination"]; !ok {
		t.Fatalf("details без ключа destination: %v", details)
	}
}

func TestQuoteValidationItemArea(t *testing.T) {
	router := buildQuoteRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()}, &stubRouter{distanceMeters: 10420})

	rec := postQuote(t, router, `{"items":[{"product_id":1,"area_m2":0}],"destination":{"lat":54,"lon":28}}`)
	details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	if _, ok := details["items.0.area_m2"]; !ok {
		t.Fatalf("details без ключа items.0.area_m2: %v", details)
	}
}

func TestQuoteOverweight(t *testing.T) {
	router := buildQuoteRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()}, &stubRouter{distanceMeters: 10420})

	// 100000 м² × 123 кг/м² = 12 300 000 кг > 20 т.
	rec := postQuote(t, router, `{"items":[{"product_id":1,"area_m2":100000}],"destination":{"lat":54,"lon":28}}`)
	details := assertAPIError(t, rec, http.StatusUnprocessableEntity, "OVERWEIGHT")
	if _, ok := details["total_weight_kg"]; !ok {
		t.Fatalf("details без total_weight_kg: %v", details)
	}
	if _, ok := details["max_weight_kg"]; !ok {
		t.Fatalf("details без max_weight_kg: %v", details)
	}
}

func TestQuoteExternalServiceUnavailable(t *testing.T) {
	router := buildQuoteRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()},
		&stubRouter{err: &platform.UnavailableError{Service: "osrm", Cause: context.DeadlineExceeded}})

	rec := postQuote(t, router, exampleQuoteBody)
	details := assertAPIError(t, rec, http.StatusBadGateway, "EXTERNAL_SERVICE_UNAVAILABLE")
	if details["service"] != "osrm" {
		t.Fatalf("details.service=%v, ожидается osrm", details["service"])
	}
	if strings.Contains(rec.Body.String(), "total_minor") {
		t.Fatal("при 502 не должно быть цены")
	}
	if strings.Contains(rec.Body.String(), "route_geometry") {
		t.Fatal("при 502 не должно быть геометрии маршрута")
	}
}

func TestQuoteMalformedJSON(t *testing.T) {
	router := buildQuoteRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()}, &stubRouter{distanceMeters: 10420})

	rec := postQuote(t, router, `{not json`)
	assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
}

func TestQuoteRateLimit(t *testing.T) {
	limit := quoteRateLimitPerHour
	router := buildQuoteRouter(seedProductRepo(), &stubTariffRepo{tariffs: seededTariffList()}, &stubRouter{distanceMeters: 10420})

	for i := 0; i < limit; i++ {
		rec := postQuote(t, router, exampleQuoteBody)
		if rec.Code != http.StatusOK {
			t.Fatalf("запрос %d: status=%d, ожидается 200", i+1, rec.Code)
		}
	}
	rec := postQuote(t, router, exampleQuoteBody)
	details := assertAPIError(t, rec, http.StatusTooManyRequests, "RATE_LIMITED")
	if _, ok := details["retry_after_sec"]; !ok {
		t.Fatalf("details без retry_after_sec: %v", details)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("ожидался заголовок Retry-After")
	}
}
