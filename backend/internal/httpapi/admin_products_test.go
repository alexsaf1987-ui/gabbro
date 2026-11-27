package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"gabbro/backend/internal/config"
	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform/filestore"
	"gabbro/backend/internal/repository"
	"gabbro/backend/internal/usecase"
)

// fakeAdminProductRepo — in-memory реализация ProductRepository + AdminProductRepository.
type fakeAdminProductRepo struct {
	products   map[int64]domain.Product
	nextID     int64
	deleteUsed bool
}

func newFakeAdminProductRepo() *fakeAdminProductRepo {
	return &fakeAdminProductRepo{products: map[int64]domain.Product{}}
}

func (f *fakeAdminProductRepo) add(p domain.Product) domain.Product {
	f.nextID++
	p.ID = f.nextID
	f.products[p.ID] = p
	return p
}

func (f *fakeAdminProductRepo) ListActive(_ context.Context) ([]domain.Product, error) {
	var out []domain.Product
	for _, p := range f.products {
		if p.IsActive {
			out = append(out, p)
		}
	}
	f.sortByID(out)
	return out, nil
}

func (f *fakeAdminProductRepo) GetByID(_ context.Context, id int64) (*domain.Product, error) {
	p, ok := f.products[id]
	if !ok {
		return nil, nil
	}
	return &p, nil
}

func (f *fakeAdminProductRepo) GetByIDs(_ context.Context, ids []int64) ([]domain.Product, error) {
	var out []domain.Product
	for _, id := range ids {
		if p, ok := f.products[id]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *fakeAdminProductRepo) sortByID(items []domain.Product) {
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
}

func (f *fakeAdminProductRepo) List(_ context.Context, filter repository.ProductFilter) ([]domain.Product, int, error) {
	var out []domain.Product
	for _, p := range f.products {
		if filter.IsActive != nil && p.IsActive != *filter.IsActive {
			continue
		}
		if filter.Query != "" && !strings.Contains(p.Name, filter.Query) && !strings.Contains(p.SizeMM, filter.Query) {
			continue
		}
		out = append(out, p)
	}
	f.sortByID(out)
	total := len(out)
	start := (filter.Page - 1) * filter.PerPage
	if start > total {
		start = total
	}
	end := start + filter.PerPage
	if end > total {
		end = total
	}
	return out[start:end], total, nil
}

func (f *fakeAdminProductRepo) Create(_ context.Context, product *domain.Product) error {
	*product = f.add(*product)
	return nil
}

func (f *fakeAdminProductRepo) Update(_ context.Context, product *domain.Product) error {
	if _, ok := f.products[product.ID]; !ok {
		return repository.ErrProductNotFound
	}
	f.products[product.ID] = *product
	return nil
}

func (f *fakeAdminProductRepo) Delete(_ context.Context, id int64) error {
	if f.deleteUsed {
		return repository.ErrProductUsedInOrders
	}
	if _, ok := f.products[id]; !ok {
		return repository.ErrProductNotFound
	}
	delete(f.products, id)
	return nil
}

func (f *fakeAdminProductRepo) AddImage(_ context.Context, productID int64, image *domain.ProductImage) error {
	p, ok := f.products[productID]
	if !ok {
		return repository.ErrProductNotFound
	}
	image.ID = int64(len(p.Images) + 1)
	p.Images = append(p.Images, *image)
	f.products[productID] = p
	return nil
}

func (f *fakeAdminProductRepo) DeleteImage(_ context.Context, productID, imageID int64) (*domain.ProductImage, error) {
	p, ok := f.products[productID]
	if !ok {
		return nil, repository.ErrProductNotFound
	}
	for i, image := range p.Images {
		if image.ID == imageID {
			removed := image
			p.Images = append(p.Images[:i], p.Images[i+1:]...)
			f.products[productID] = p
			return &removed, nil
		}
	}
	return nil, nil
}

type fakeDashboardRepo struct {
	stats *domain.DashboardStats
}

func (f *fakeDashboardRepo) Stats(context.Context) (*domain.DashboardStats, error) {
	return f.stats, nil
}

func buildAdminProductsRouter(t *testing.T) (http.Handler, *fakeAdminProductRepo) {
	t.Helper()
	authRepo := newStubAdminRepo(t)
	authUC := usecase.NewAdminAuthUsecase(authRepo)

	products := newFakeAdminProductRepo()
	store := filestore.New(t.TempDir())
	productUC := usecase.NewAdminProductUsecase(products, products, store, seedVAT())
	dashboardUC := usecase.NewAdminDashboardUsecase(&fakeDashboardRepo{stats: &domain.DashboardStats{
		NewOrders: 3, PendingReviews: 2, ActiveProducts: 4, TotalOrders: 12,
		RecentOrders: []domain.OrderSummary{
			{ID: 12, Number: "GBR-20260914-7K2M4Q", CustomerName: "Иван", TotalMinor: 2761563,
				Status: domain.OrderStatusNew, CreatedAt: time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC)},
		},
	}})

	router := NewRouter(config.Config{AppEnv: "development"}, Dependencies{
		AdminAuthUC: authUC, AdminProductUC: productUC, AdminDashboardUC: dashboardUC,
	})
	return router, products
}

func adminProductsRequest(
	t *testing.T,
	router http.Handler,
	method, path, body string,
	cookie *http.Cookie,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://example.com")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func loginAdmin(t *testing.T, router http.Handler) *http.Cookie {
	t.Helper()
	rec := adminMutation(t, router, http.MethodPost, "/api/admin/login", adminLoginBody, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login: status=%d", rec.Code)
	}
	return sessionCookie(t, rec)
}

func TestAdminDashboard(t *testing.T) {
	router, _ := buildAdminProductsRouter(t)

	t.Run("без сессии → 401", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/dashboard", "", nil)
		assertAPIError(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")
	})

	t.Run("DTO §6.4", func(t *testing.T) {
		cookie := loginAdmin(t, router)
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/dashboard", "", cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		for _, key := range []string{"new_orders", "pending_reviews", "active_products", "total_orders"} {
			if _, ok := body[key]; !ok {
				t.Fatalf("нет %q в %v", key, body)
			}
		}
		recent, ok := body["recent_orders"].([]any)
		if !ok || len(recent) != 1 {
			t.Fatalf("recent_orders=%v", body["recent_orders"])
		}
		first := recent[0].(map[string]any)
		if first["order_number"] != "GBR-20260914-7K2M4Q" || first["total_minor"] != float64(2761563) {
			t.Fatalf("first=%v", first)
		}
		created, _ := first["created_at"].(string)
		if !strings.HasSuffix(created, "Z") {
			t.Fatalf("created_at=%q (RFC3339 UTC)", created)
		}
	})
}

func TestAdminProductsList(t *testing.T) {
	router, products := buildAdminProductsRouter(t)
	products.add(domain.Product{Name: "Плитка A", SizeMM: "80x80x50", PcsPerM2: 121,
		WeightPerM2: 123, PriceBYNMinor: 220000, IsActive: true})
	products.add(domain.Product{Name: "Плитка B", SizeMM: "100x100x50", PcsPerM2: 81,
		WeightPerM2: 130, PriceBYNMinor: 220000, IsActive: false})
	cookie := loginAdmin(t, router)

	t.Run("все товары (включая неактивные) с is_active", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/products", "", cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		var body struct {
			Items []adminProductDTO `json:"items"`
			Total int               `json:"total"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if body.Total != 2 || len(body.Items) != 2 {
			t.Fatalf("total=%d items=%d", body.Total, len(body.Items))
		}
		if body.Items[1].IsActive {
			t.Fatalf("неактивный товар должен прийти с is_active=false: %+v", body.Items[1])
		}
		// В списке админки обе цены (D-039): без НДС 220000 и вычисленная с НДС 242000.
		for _, item := range body.Items {
			if item.PriceBYNMinor != 220000 || item.PriceBYNVATMinor != 242000 {
				t.Fatalf("цены в списке: %+v", item)
			}
		}
	})

	t.Run("q и is_active", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/products?q=Плитка+A&is_active=true", "", cookie)
		var body struct {
			Items []adminProductDTO `json:"items"`
			Total int               `json:"total"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if body.Total != 1 || body.Items[0].Name != "Плитка A" {
			t.Fatalf("total=%d items=%+v", body.Total, body.Items)
		}
	})

	t.Run("невалидные параметры → 400", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/products?is_active=yes", "", cookie)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		rec = adminProductsRequest(t, router, http.MethodGet, "/api/admin/products?per_page=101", "", cookie)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		rec = adminProductsRequest(t, router, http.MethodGet, "/api/admin/products?page=0", "", cookie)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})
}

func TestAdminProductCRUD(t *testing.T) {
	router, products := buildAdminProductsRouter(t)
	cookie := loginAdmin(t, router)

	t.Run("create → 201 по §6.6, поле с НДС в запросе игнорируется", func(t *testing.T) {
		// price_byn_vat_minor в запросе — мусор: ответ обязан содержать вычисленное значение (D-039).
		body := `{"name":"Плитка новая","size_mm":"60x60x30","pcs_per_m2":100,
			"weight_per_m2":90.5,"price_byn_minor":150000,"price_byn_vat_minor":999999,"is_active":true}`
		rec := adminProductsRequest(t, router, http.MethodPost, "/api/admin/products", body, cookie)
		if rec.Code != http.StatusCreated {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var dto adminProductDTO
		if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if dto.ID == 0 || dto.PriceBYNMinor != 150000 || !dto.IsActive {
			t.Fatalf("dto=%+v", dto)
		}
		if dto.PriceBYNVATMinor != 165000 {
			t.Fatalf("price_byn_vat_minor=%d, ожидается вычисленные 165000 (150000 + 10 %%)", dto.PriceBYNVATMinor)
		}
		if len(products.products) != 1 {
			t.Fatalf("товаров в репо: %d", len(products.products))
		}
	})

	t.Run("create: невалидно → 400 с details", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodPost, "/api/admin/products",
			`{"name":"","size_mm":"","pcs_per_m2":-1,"weight_per_m2":0,"price_byn_minor":-5}`, cookie)
		details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		if _, ok := details["name"]; !ok {
			t.Fatalf("details=%v", details)
		}
	})

	t.Run("get → 200/404/400", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/products/1", "", cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		rec = adminProductsRequest(t, router, http.MethodGet, "/api/admin/products/999", "", cookie)
		assertAPIError(t, rec, http.StatusNotFound, "NOT_FOUND")
		rec = adminProductsRequest(t, router, http.MethodGet, "/api/admin/products/abc", "", cookie)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("patch: частичное обновление, поле с НДС игнорируется", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodPatch, "/api/admin/products/1",
			`{"price_byn_minor":250000,"price_byn_vat_minor":null,"is_active":false}`, cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var dto adminProductDTO
		if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if dto.PriceBYNMinor != 250000 || dto.IsActive || dto.Name != "Плитка новая" {
			t.Fatalf("dto=%+v", dto)
		}
		if dto.PriceBYNVATMinor != 275000 {
			t.Fatalf("price_byn_vat_minor=%d, ожидается 275000 (250000 + 10 %%)", dto.PriceBYNVATMinor)
		}

		rec = adminProductsRequest(t, router, http.MethodPatch, "/api/admin/products/999",
			`{"is_active":true}`, cookie)
		assertAPIError(t, rec, http.StatusNotFound, "NOT_FOUND")
		rec = adminProductsRequest(t, router, http.MethodPatch, "/api/admin/products/1",
			`{"pcs_per_m2":0}`, cookie)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("delete: 204 → 404; в заказе → 409", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodDelete, "/api/admin/products/1", "", cookie)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		rec = adminProductsRequest(t, router, http.MethodDelete, "/api/admin/products/1", "", cookie)
		assertAPIError(t, rec, http.StatusNotFound, "NOT_FOUND")

		products.add(domain.Product{Name: "В заказе", SizeMM: "80x80x50", PcsPerM2: 1,
			WeightPerM2: 1, PriceBYNMinor: 1, IsActive: true})
		products.deleteUsed = true
		rec = adminProductsRequest(t, router, http.MethodDelete, "/api/admin/products/2", "", cookie)
		details := assertAPIError(t, rec, http.StatusConflict, "CONFLICT")
		if details["reason"] != "product_used_in_orders" {
			t.Fatalf("reason=%v", details["reason"])
		}
	})

	t.Run("мутация без Origin → 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/admin/products",
			strings.NewReader(`{"name":"x","size_mm":"1x1","pcs_per_m2":1,"weight_per_m2":1,"price_byn_minor":1}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertAPIError(t, rec, http.StatusForbidden, "FORBIDDEN")
	})
}

func TestAdminProductImages(t *testing.T) {
	router, products := buildAdminProductsRouter(t)
	products.add(domain.Product{Name: "С фото", SizeMM: "80x80x50", PcsPerM2: 121,
		WeightPerM2: 123, PriceBYNMinor: 220000, IsActive: true})
	cookie := loginAdmin(t, router)

	upload := func(t *testing.T, path string, data []byte, fields map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		var buf bytes.Buffer
		writer := multipart.NewWriter(&buf)
		part, err := writer.CreateFormFile("file", "photo.png")
		if err != nil {
			t.Fatalf("part: %v", err)
		}
		_, _ = part.Write(data)
		for key, value := range fields {
			_ = writer.WriteField(key, value)
		}
		if err := writer.Close(); err != nil {
			t.Fatalf("writer: %v", err)
		}
		req := httptest.NewRequest(http.MethodPost, path, &buf)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Origin", "http://example.com")
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	t.Run("upload png → 201 с url /uploads/products/<uuid>.png", func(t *testing.T) {
		png := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
			0x49, 0x48, 0x44, 0x52}
		rec := upload(t, "/api/admin/products/1/images", png, map[string]string{"alt_text": "Фото"})
		if rec.Code != http.StatusCreated {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var dto productImageDTO
		if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if dto.ID == 0 || !strings.HasPrefix(dto.URL, "/uploads/products/") ||
			!strings.HasSuffix(dto.URL, ".png") {
			t.Fatalf("dto=%+v", dto)
		}
		if dto.AltText == nil || *dto.AltText != "Фото" {
			t.Fatalf("alt=%v", dto.AltText)
		}

		rec = adminProductsRequest(t, router, http.MethodGet, "/api/admin/products/1", "", cookie)
		var product adminProductDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &product)
		if len(product.Images) != 1 || product.Images[0].URL != dto.URL {
			t.Fatalf("images=%+v", product.Images)
		}
	})

	t.Run("не-картинка → 415", func(t *testing.T) {
		rec := upload(t, "/api/admin/products/1/images", []byte("#!/bin/sh\necho pwned"), nil)
		details := assertAPIError(t, rec, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE")
		if _, ok := details["allowed"]; !ok {
			t.Fatalf("details=%v", details)
		}
	})

	t.Run(">10 MiB → 413", func(t *testing.T) {
		huge := make([]byte, filestore.MaxProductImageBytes+1)
		copy(huge, []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a})
		rec := upload(t, "/api/admin/products/1/images", huge, nil)
		assertAPIError(t, rec, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE")
	})

	t.Run("товар не найден → 404", func(t *testing.T) {
		png := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d}
		rec := upload(t, "/api/admin/products/999/images", png, nil)
		assertAPIError(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("delete → 204, повторно → 404", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodDelete, "/api/admin/products/1/images/1", "", cookie)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status=%d", rec.Code)
		}
		rec = adminProductsRequest(t, router, http.MethodDelete, "/api/admin/products/1/images/1", "", cookie)
		assertAPIError(t, rec, http.StatusNotFound, "NOT_FOUND")
	})
}
