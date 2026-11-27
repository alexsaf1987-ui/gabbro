package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"gabbro/backend/internal/config"
	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/usecase"
)

// mockProductRepo — заглушка репозитория для unit-тестов HTTP.
type mockProductRepo struct {
	products []domain.Product
	byID     map[int64]domain.Product
}

func (m *mockProductRepo) ListActive(_ context.Context) ([]domain.Product, error) {
	return m.products, nil
}

func (m *mockProductRepo) GetByID(_ context.Context, id int64) (*domain.Product, error) {
	if p, ok := m.byID[id]; ok {
		return &p, nil
	}
	return nil, nil
}

func (m *mockProductRepo) GetByIDs(_ context.Context, ids []int64) ([]domain.Product, error) {
	out := make([]domain.Product, 0, len(ids))
	for _, id := range ids {
		if p, ok := m.byID[id]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

// stubVATRate — фиксированная ставка НДС для HTTP-тестов (D-039).
type stubVATRate struct{ rate int64 }

func (s stubVATRate) VATRatePercent(context.Context) (int64, error) { return s.rate, nil }

// seedVAT — провайдер ставки из seed-настроек (D-039: 10 %).
func seedVAT() stubVATRate { return stubVATRate{rate: 10} }

func newTestRouter() http.Handler {
	repo := &mockProductRepo{}
	uc := usecase.NewProductUsecase(repo, seedVAT())
	return NewRouter(config.Config{}, Dependencies{ProductUC: uc})
}

func newTestRouterWithStatic(dir string) http.Handler {
	repo := &mockProductRepo{}
	uc := usecase.NewProductUsecase(repo, seedVAT())
	return NewRouter(config.Config{StaticDir: dir}, Dependencies{ProductUC: uc})
}

// TestHealth — GET /api/health должен возвращать {"status":"ok"} (API.md §5.1).
func TestHealth(t *testing.T) {
	router := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, ожидается 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q, ожидается application/json", ct)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("ответ не JSON: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("status = %q, ожидается \"ok\"", body["status"])
	}
}

// TestSpaServesIndex — при наличии STATIC_DIR "/" отдаёт index.html (D-002).
func TestSpaServesIndex(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>gabbro</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	router := newTestRouterWithStatic(dir)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, ожидается 200", rec.Code)
	}
	if rec.Body.String() != "<html>gabbro</html>" {
		t.Fatalf("тело = %q", rec.Body.String())
	}
}

// TestSpaAPINotFound — неизвестный /api/* при статике возвращает 404 в формате §26.
func TestSpaAPINotFound(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>gabbro</html>"), 0o644)
	router := newTestRouterWithStatic(dir)

	req := httptest.NewRequest(http.MethodGet, "/api/nope", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, ожидается 404", rec.Code)
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("ответ не JSON формата §26: %v", err)
	}
	if body.Error.Code != "NOT_FOUND" {
		t.Fatalf("code = %q, ожидается NOT_FOUND", body.Error.Code)
	}
}

// TestListProducts — GET /api/products возвращает товары с вычисленной ценой с НДС (§5.2, D-039).
func TestListProducts(t *testing.T) {
	repo := &mockProductRepo{
		products: []domain.Product{
			{ID: 1, Name: "Плитка 80×80×50", SizeMM: "80x80x50", PcsPerM2: 121, WeightPerM2: 123.0, PriceBYNMinor: 220000, IsActive: true},
		},
	}
	uc := usecase.NewProductUsecase(repo, seedVAT())
	router := NewRouter(config.Config{}, Dependencies{ProductUC: uc})

	req := httptest.NewRequest(http.MethodGet, "/api/products", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, ожидается 200", rec.Code)
	}
	var body struct {
		Items []productDTO `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("ответ не JSON: %v", err)
	}
	if len(body.Items) != 1 {
		t.Fatalf("items=%d, ожидается 1", len(body.Items))
	}
	if body.Items[0].Name != "Плитка 80×80×50" {
		t.Fatalf("name=%q", body.Items[0].Name)
	}
	if body.Items[0].PriceBYNVATMinor != 242000 {
		t.Fatalf("price_byn_vat_minor=%d, ожидается 242000 (10 %%)", body.Items[0].PriceBYNVATMinor)
	}
}

// TestGetProduct — GET /api/products/{id} возвращает товар или 404 (API.md §5.3).
func TestGetProduct(t *testing.T) {
	repo := &mockProductRepo{
		byID: map[int64]domain.Product{
			1: {ID: 1, Name: "Плитка 80×80×50", SizeMM: "80x80x50", PcsPerM2: 121, WeightPerM2: 123.0, PriceBYNMinor: 220000, IsActive: true},
		},
	}
	uc := usecase.NewProductUsecase(repo, seedVAT())
	router := NewRouter(config.Config{}, Dependencies{ProductUC: uc})

	req := httptest.NewRequest(http.MethodGet, "/api/products/1", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, ожидается 200", rec.Code)
	}
	var p productDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("ответ не JSON: %v", err)
	}
	if p.ID != 1 {
		t.Fatalf("id=%d, ожидается 1", p.ID)
	}
	if p.PriceBYNVATMinor != 242000 {
		t.Fatalf("price_byn_vat_minor=%d, ожидается 242000 (число, не null)", p.PriceBYNVATMinor)
	}

	// Неактивный/несуществующий → 404
	req2 := httptest.NewRequest(http.MethodGet, "/api/products/99", nil)
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusNotFound {
		t.Fatalf("status = %d, ожидается 404", rec2.Code)
	}

	// Невалидный id → 400
	req3 := httptest.NewRequest(http.MethodGet, "/api/products/abc", nil)
	rec3 := httptest.NewRecorder()
	router.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, ожидается 400", rec3.Code)
	}
}
