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

// fakeReviewRepoHTTP — in-memory ReviewRepository + AdminReviewRepository для HTTP-тестов.
type fakeReviewRepoHTTP struct {
	reviews []domain.Review
	photos  map[int64][]domain.ReviewPhoto
	nextID  int64
}

func newFakeReviewRepoHTTP() *fakeReviewRepoHTTP {
	return &fakeReviewRepoHTTP{nextID: 1, photos: map[int64][]domain.ReviewPhoto{}}
}

func (f *fakeReviewRepoHTTP) add(in domain.Review) {
	if in.Status == "" {
		in.Status = domain.ReviewStatusPending // §19: новый отзыв всегда pending
	}
	in.ID = f.nextID
	f.nextID++
	now := time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC)
	in.CreatedAt = now
	in.UpdatedAt = now
	f.reviews = append(f.reviews, in)
}

func (f *fakeReviewRepoHTTP) ListApproved(_ context.Context, page, perPage int) ([]domain.Review, int, error) {
	var out []domain.Review
	for _, r := range f.reviews {
		if r.Status == domain.ReviewStatusApproved {
			r.Photos = f.photos[r.ID]
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return pageSlice(out, page, perPage)
}

func (f *fakeReviewRepoHTTP) Create(_ context.Context, review *domain.Review) error {
	f.add(*review)
	*review = f.reviews[len(f.reviews)-1]
	return nil
}

func (f *fakeReviewRepoHTTP) AddPhotos(_ context.Context, reviewID int64, photos []domain.ReviewPhoto) error {
	for i := range photos {
		photos[i].ID = int64(len(f.photos[reviewID]) + 1)
	}
	f.photos[reviewID] = append(f.photos[reviewID], photos...)
	return nil
}

func (f *fakeReviewRepoHTTP) GetByID(_ context.Context, id int64) (*domain.Review, error) {
	for i := range f.reviews {
		if f.reviews[i].ID == id {
			rev := f.reviews[i]
			rev.Photos = f.photos[id]
			return &rev, nil
		}
	}
	return nil, nil
}

func (f *fakeReviewRepoHTTP) List(_ context.Context, status string, page, perPage int) ([]domain.Review, int, error) {
	var out []domain.Review
	for _, r := range f.reviews {
		if status == "" || string(r.Status) == status {
			r.Photos = f.photos[r.ID]
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return pageSlice(out, page, perPage)
}

func (f *fakeReviewRepoHTTP) Moderate(_ context.Context, id int64, status domain.ReviewStatus) (time.Time, error) {
	for i := range f.reviews {
		if f.reviews[i].ID == id {
			if f.reviews[i].Status != domain.ReviewStatusPending {
				return time.Time{}, repository.ErrReviewAlreadyModerated
			}
			f.reviews[i].Status = status
			mod := time.Date(2026, 9, 14, 13, 0, 0, 0, time.UTC)
			f.reviews[i].ModeratedAt = &mod
			return mod, nil
		}
	}
	return time.Time{}, repository.ErrReviewNotFound
}

func (f *fakeReviewRepoHTTP) Delete(_ context.Context, id int64) error {
	for i := range f.reviews {
		if f.reviews[i].ID == id {
			f.reviews = append(f.reviews[:i], f.reviews[i+1:]...)
			delete(f.photos, id)
			return nil
		}
	}
	return repository.ErrReviewNotFound
}

func pageSlice[T any](items []T, page, perPage int) ([]T, int, error) {
	total := len(items)
	start := (page - 1) * perPage
	if start > total {
		start = total
	}
	end := start + perPage
	if end > total {
		end = total
	}
	return items[start:end], total, nil
}

// buildReviewsRouter собирает роутер с публичными и admin-отзывами + тестовым админом.
func buildReviewsRouter(t *testing.T) (http.Handler, *fakeReviewRepoHTTP) {
	t.Helper()
	authRepo := newStubAdminRepo(t)
	authUC := usecase.NewAdminAuthUsecase(authRepo)

	reviews := newFakeReviewRepoHTTP()
	store := filestore.New(t.TempDir())
	reviewUC := usecase.NewReviewUsecase(reviews, store)
	adminReviewUC := usecase.NewAdminReviewUsecase(reviews, store)

	router := NewRouter(config.Config{AppEnv: "development"}, Dependencies{
		AdminAuthUC: authUC, ReviewUC: reviewUC, AdminReviewUC: adminReviewUC,
	})
	return router, reviews
}

// reviewMultipart — multipart-тело POST /api/reviews + его Content-Type.
type reviewMultipart struct {
	body        *bytes.Buffer
	contentType string
}

// buildReviewMultipart формирует multipart: поля + файлы photos[].
func buildReviewMultipart(t *testing.T, fields map[string]string, photos [][]byte) reviewMultipart {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	for key, value := range fields {
		_ = writer.WriteField(key, value)
	}
	for _, data := range photos {
		part, err := writer.CreateFormFile("photos[]", "photo.png")
		if err != nil {
			t.Fatalf("part: %v", err)
		}
		_, _ = part.Write(data)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("writer: %v", err)
	}
	return reviewMultipart{body: &buf, contentType: writer.FormDataContentType()}
}

var pngBytes = []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52}

var reviewFields = map[string]string{
	"name": "Анна", "phone": "+375 (29) 123-45-67", "rating": "5", "text": "Отличная плитка, рекомендую!",
}

func TestPublicReviewsList(t *testing.T) {
	router, reviews := buildReviewsRouter(t)
	reviews.add(domain.Review{Name: "Анна", Phone: "+375291234567", Rating: 5,
		Text: "Отличная плитка, рекомендую!", Status: domain.ReviewStatusApproved})
	reviews.photos[1] = []domain.ReviewPhoto{{ID: 1, FilePath: "reviews/abc.png", MimeType: "image/png", SizeBytes: 16}}
	reviews.add(domain.Review{Name: "Петя", Phone: "+375291111111", Rating: 2,
		Text: "Пока в модерации, не публиковать", Status: domain.ReviewStatusPending})

	t.Run("только approved с фотографиями", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/reviews", "", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var body struct {
			Items   []publicReviewDTO `json:"items"`
			Total   int               `json:"total"`
			Page    int               `json:"page"`
			PerPage int               `json:"per_page"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if body.Total != 1 || len(body.Items) != 1 {
			t.Fatalf("total=%d items=%d", body.Total, len(body.Items))
		}
		item := body.Items[0]
		if item.Name != "Анна" || item.Rating != 5 || !strings.HasPrefix(item.CreatedAt, "2026-") {
			t.Fatalf("item=%+v", item)
		}
		if len(item.Photos) != 1 || item.Photos[0].URL != "/uploads/reviews/abc.png" {
			t.Fatalf("photos=%+v", item.Photos)
		}
	})

	t.Run("пагинация: page=2 пуст", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/reviews?page=2&per_page=1", "", nil)
		var body struct {
			Items []publicReviewDTO `json:"items"`
			Total int               `json:"total"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if body.Total != 1 || len(body.Items) != 0 {
			t.Fatalf("page=2: total=%d items=%d", body.Total, len(body.Items))
		}
	})

	t.Run("невалидная пагинация → 400", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/reviews?per_page=101", "", nil)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})
}

func TestCreateReview(t *testing.T) {
	t.Run("201: {id, status:pending} + фото сохранены", func(t *testing.T) {
		router, reviews := buildReviewsRouter(t)
		multipart := buildReviewMultipart(t, reviewFields, [][]byte{pngBytes})
		req := httptest.NewRequest(http.MethodPost, "/api/reviews", multipart.body)
		req.Header.Set("Content-Type", multipart.contentType)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if body["status"] != "pending" || body["id"] == nil {
			t.Fatalf("body=%v", body)
		}
		if len(reviews.reviews) != 1 || reviews.reviews[0].Status != domain.ReviewStatusPending {
			t.Fatalf("отзыв не создан: %+v", reviews.reviews)
		}
		if len(reviews.photos[1]) != 1 {
			t.Fatalf("фото не привязаны: %v", reviews.photos)
		}
	})

	t.Run("невалидные поля → 400 с details", func(t *testing.T) {
		router, _ := buildReviewsRouter(t)
		bad := map[string]string{"name": "А", "phone": "abc", "rating": "0", "text": "короткий"}
		multipart := buildReviewMultipart(t, bad, nil)
		req := httptest.NewRequest(http.MethodPost, "/api/reviews", multipart.body)
		req.Header.Set("Content-Type", multipart.contentType)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		for _, key := range []string{"name", "phone", "rating", "text"} {
			if _, ok := details[key]; !ok {
				t.Fatalf("нет %q в details=%v", key, details)
			}
		}
	})

	t.Run("не-изображение → 415 (вредный файл отклонён)", func(t *testing.T) {
		router, reviews := buildReviewsRouter(t)
		multipart := buildReviewMultipart(t, reviewFields, [][]byte{[]byte("#!/bin/sh\necho pwned")})
		req := httptest.NewRequest(http.MethodPost, "/api/reviews", multipart.body)
		req.Header.Set("Content-Type", multipart.contentType)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		details := assertAPIError(t, rec, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE")
		if _, ok := details["allowed"]; !ok {
			t.Fatalf("details=%v", details)
		}
		if len(reviews.reviews) != 0 {
			t.Fatalf("вредный файл не должен создавать отзыв: %+v", reviews.reviews)
		}
	})

	t.Run("файл > 5 MiB → 413", func(t *testing.T) {
		router, _ := buildReviewsRouter(t)
		huge := make([]byte, filestore.MaxReviewPhotoBytes+1)
		copy(huge, []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a})
		multipart := buildReviewMultipart(t, reviewFields, [][]byte{huge})
		req := httptest.NewRequest(http.MethodPost, "/api/reviews", multipart.body)
		req.Header.Set("Content-Type", multipart.contentType)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		details := assertAPIError(t, rec, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE")
		if _, ok := details["max_bytes"]; !ok {
			t.Fatalf("details=%v", details)
		}
	})

	t.Run("6 файлов → 400", func(t *testing.T) {
		router, _ := buildReviewsRouter(t)
		photos := make([][]byte, 6)
		for i := range photos {
			photos[i] = pngBytes
		}
		multipart := buildReviewMultipart(t, reviewFields, photos)
		req := httptest.NewRequest(http.MethodPost, "/api/reviews", multipart.body)
		req.Header.Set("Content-Type", multipart.contentType)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("rating не число → 400", func(t *testing.T) {
		router, _ := buildReviewsRouter(t)
		bad := map[string]string{"name": "Анна", "phone": "+375291234567", "rating": "пять", "text": "Отличная плитка, рекомендую!"}
		multipart := buildReviewMultipart(t, bad, nil)
		req := httptest.NewRequest(http.MethodPost, "/api/reviews", multipart.body)
		req.Header.Set("Content-Type", multipart.contentType)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("rate limit 5/час/IP → 429 на 6-м", func(t *testing.T) {
		rateRouter, _ := buildReviewsRouter(t)
		for i := 0; i < 5; i++ {
			multipart := buildReviewMultipart(t, reviewFields, nil)
			req := httptest.NewRequest(http.MethodPost, "/api/reviews", multipart.body)
			req.Header.Set("Content-Type", multipart.contentType)
			rec := httptest.NewRecorder()
			rateRouter.ServeHTTP(rec, req)
			if rec.Code != http.StatusCreated {
				t.Fatalf("запрос %d: status=%d, тело=%s", i+1, rec.Code, rec.Body.String())
			}
		}
		multipart := buildReviewMultipart(t, reviewFields, nil)
		req := httptest.NewRequest(http.MethodPost, "/api/reviews", multipart.body)
		req.Header.Set("Content-Type", multipart.contentType)
		rec := httptest.NewRecorder()
		rateRouter.ServeHTTP(rec, req)
		details := assertAPIError(t, rec, http.StatusTooManyRequests, "RATE_LIMITED")
		if _, ok := details["retry_after_sec"]; !ok {
			t.Fatalf("details=%v", details)
		}
	})
}

func TestAdminReviews(t *testing.T) {
	router, reviews := buildReviewsRouter(t)
	cookie := loginAdmin(t, router)

	reviews.add(domain.Review{Name: "Анна", Phone: "+375291234567", Rating: 5,
		Text: "Отличная плитка, рекомендую!", Status: domain.ReviewStatusPending})
	reviews.photos[1] = []domain.ReviewPhoto{{ID: 1, FilePath: "reviews/abc.png", MimeType: "image/png", SizeBytes: 16}}
	reviews.add(domain.Review{Name: "Иван", Phone: "+375291111111", Rating: 4,
		Text: "Хорошее качество", Status: domain.ReviewStatusApproved})

	t.Run("без сессии → 401", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/reviews", "", nil)
		assertAPIError(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")
	})

	t.Run("default pending, fields §6.15", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/reviews", "", cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		var body struct {
			Items []adminReviewDTO `json:"items"`
			Total int              `json:"total"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if body.Total != 1 || len(body.Items) != 1 || body.Items[0].Status != "pending" {
			t.Fatalf("default: total=%d items=%+v", body.Total, body.Items)
		}
		item := body.Items[0]
		if item.Phone != "+375291234567" || item.ModeratedAt != nil {
			t.Fatalf("item=%+v", item)
		}
		if len(item.Photos) != 1 || item.Photos[0].URL != "/uploads/reviews/abc.png" {
			t.Fatalf("photos=%+v", item.Photos)
		}
	})

	t.Run("status=all и status=approved", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/reviews?status=all", "", cookie)
		var body struct {
			Total int `json:"total"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body.Total != 2 {
			t.Fatalf("all: total=%d", body.Total)
		}
		rec = adminProductsRequest(t, router, http.MethodGet, "/api/admin/reviews?status=approved", "", cookie)
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body.Total != 1 {
			t.Fatalf("approved: total=%d", body.Total)
		}
	})

	t.Run("неизвестный status → 400", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/reviews?status=moderated", "", cookie)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("approve → 200 {id,status,moderated_at}", func(t *testing.T) {
		rec := adminMutation(t, router, http.MethodPatch, "/api/admin/reviews/1", `{"action":"approve"}`, cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body["status"] != "approved" || body["moderated_at"] == nil {
			t.Fatalf("body=%v", body)
		}
	})

	t.Run("повторно → 409 already_moderated", func(t *testing.T) {
		rec := adminMutation(t, router, http.MethodPatch, "/api/admin/reviews/1", `{"action":"reject"}`, cookie)
		details := assertAPIError(t, rec, http.StatusConflict, "CONFLICT")
		if details["reason"] != "already_moderated" {
			t.Fatalf("reason=%v", details["reason"])
		}
	})

	t.Run("невалидное действие → 400", func(t *testing.T) {
		rec := adminMutation(t, router, http.MethodPatch, "/api/admin/reviews/2", `{"action":"publish"}`, cookie)
		details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		if _, ok := details["action"]; !ok {
			t.Fatalf("details=%v", details)
		}
	})

	t.Run("отсутствует → 404; не-число → 400", func(t *testing.T) {
		rec := adminMutation(t, router, http.MethodPatch, "/api/admin/reviews/999", `{"action":"approve"}`, cookie)
		assertAPIError(t, rec, http.StatusNotFound, "NOT_FOUND")
		rec = adminMutation(t, router, http.MethodPatch, "/api/admin/reviews/abc", `{"action":"approve"}`, cookie)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("delete → 204 → 404", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodDelete, "/api/admin/reviews/2", "", cookie)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status=%d", rec.Code)
		}
		rec = adminProductsRequest(t, router, http.MethodDelete, "/api/admin/reviews/2", "", cookie)
		assertAPIError(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("мутация без Origin → 403 (CSRF)", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPatch, "/api/admin/reviews/1",
			strings.NewReader(`{"action":"approve"}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assertAPIError(t, rec, http.StatusForbidden, "FORBIDDEN")
	})
}
