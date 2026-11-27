package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
	"time"

	"gabbro/backend/internal/config"
	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/usecase"
)

// fakeContactRepo — in-memory ContactRepository для HTTP-тестов.
type fakeContactRepo struct {
	items  []domain.ContactMessage
	nextID int64
}

func (f *fakeContactRepo) Create(_ context.Context, message *domain.ContactMessage) error {
	f.nextID++
	message.ID = f.nextID
	message.CreatedAt = time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC)
	f.items = append(f.items, *message)
	return nil
}

func (f *fakeContactRepo) List(_ context.Context, page, perPage int) ([]domain.ContactMessage, int, error) {
	out := make([]domain.ContactMessage, len(f.items))
	copy(out, f.items)
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID > out[j].ID
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return pageSlice(out, page, perPage)
}

// buildContactsRouter собирает роутер с публичным POST /api/contact и admin-списком.
func buildContactsRouter(t *testing.T) (http.Handler, *fakeContactRepo) {
	t.Helper()
	authRepo := newStubAdminRepo(t)
	authUC := usecase.NewAdminAuthUsecase(authRepo)

	contacts := &fakeContactRepo{}
	contactUC := usecase.NewContactUsecase(contacts)

	router := NewRouter(config.Config{AppEnv: "development"}, Dependencies{
		AdminAuthUC: authUC, ContactUC: contactUC,
	})
	return router, contacts
}

func postContactJSON(t *testing.T, router http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/contact", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestCreateContact(t *testing.T) {
	valid := `{"name":"Иван","phone":"+375 (29) 123-45-67","email":"ivan@example.by","message":"Хочу заказать плитку 80×80, подскажите сроки."}`

	t.Run("201 {id} + запись в репозитории нормализована", func(t *testing.T) {
		router, contacts := buildContactsRouter(t)
		rec := postContactJSON(t, router, valid)
		if rec.Code != http.StatusCreated {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if body["id"] == nil {
			t.Fatalf("body=%v", body)
		}
		if len(contacts.items) != 1 {
			t.Fatalf("сообщение не сохранено: %+v", contacts.items)
		}
		got := contacts.items[0]
		if got.Phone != "+375291234567" {
			t.Fatalf("phone не нормализован: %q", got.Phone)
		}
		if got.Email == nil || *got.Email != "ivan@example.by" {
			t.Fatalf("email: %v", got.Email)
		}
	})

	t.Run("без email (null) → 201; email пустой строкой → 201 и nil", func(t *testing.T) {
		router, contacts := buildContactsRouter(t)
		for i, body := range []string{
			`{"name":"Иван","phone":"+375291234567","email":null,"message":"Хочу заказать плитку."}`,
			`{"name":"Иван","phone":"+375291234567","email":"  ","message":"Хочу заказать плитку."}`,
		} {
			rec := postContactJSON(t, router, body)
			if rec.Code != http.StatusCreated {
				t.Fatalf("кейс %d: status=%d, тело=%s", i, rec.Code, rec.Body.String())
			}
			if contacts.items[i].Email != nil {
				t.Fatalf("кейс %d: email должен быть nil: %v", i, contacts.items[i].Email)
			}
		}
	})

	t.Run("невалидные поля → 400 с details", func(t *testing.T) {
		router, _ := buildContactsRouter(t)
		rec := postContactJSON(t, router,
			`{"name":"И","phone":"abc","email":"без-собаки","message":"коротко"}`)
		details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		for _, key := range []string{"name", "phone", "email", "message"} {
			if _, ok := details[key]; !ok {
				t.Fatalf("нет %q в details=%v", key, details)
			}
		}
	})

	t.Run("не JSON → 400", func(t *testing.T) {
		router, _ := buildContactsRouter(t)
		rec := postContactJSON(t, router, `{не json`)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("тело > 32 KiB → 413", func(t *testing.T) {
		router, _ := buildContactsRouter(t)
		big := `{"name":"Иван","phone":"+375291234567","message":"` + string(bytes.Repeat([]byte("а"), 40<<10)) + `"}`
		rec := postContactJSON(t, router, string(big))
		details := assertAPIError(t, rec, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE")
		if _, ok := details["max_bytes"]; !ok {
			t.Fatalf("details=%v", details)
		}
	})

	t.Run("rate limit 5/час/IP → 429 на 6-м", func(t *testing.T) {
		rateRouter, _ := buildContactsRouter(t)
		for i := 0; i < 5; i++ {
			rec := postContactJSON(t, rateRouter, valid)
			if rec.Code != http.StatusCreated {
				t.Fatalf("запрос %d: status=%d, тело=%s", i+1, rec.Code, rec.Body.String())
			}
		}
		rec := postContactJSON(t, rateRouter, valid)
		details := assertAPIError(t, rec, http.StatusTooManyRequests, "RATE_LIMITED")
		if _, ok := details["retry_after_sec"]; !ok {
			t.Fatalf("details=%v", details)
		}
	})
}

func TestAdminContactMessages(t *testing.T) {
	router, contacts := buildContactsRouter(t)
	cookie := loginAdmin(t, router)

	email := "a@b.by"
	contacts.Create(context.Background(), &domain.ContactMessage{
		Name: "Иван", Phone: "+375291234567", Email: &email, Message: "Первое сообщение",
	})
	contacts.Create(context.Background(), &domain.ContactMessage{
		Name: "Пётр", Phone: "+375291111111", Message: "Второе сообщение",
	})

	t.Run("без сессии → 401", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/contact-messages", "", nil)
		assertAPIError(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")
	})

	t.Run("список §6.24: DESC, пагинация, email null", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/contact-messages", "", cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var body struct {
			Items []contactMessageDTO `json:"items"`
			Total int                 `json:"total"`
			Page  int                 `json:"page"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if body.Total != 2 || len(body.Items) != 2 || body.Page != 1 {
			t.Fatalf("total=%d items=%d page=%d", body.Total, len(body.Items), body.Page)
		}
		if body.Items[0].Message != "Второе сообщение" || body.Items[1].Message != "Первое сообщение" {
			t.Fatalf("порядок DESC нарушен: %+v", body.Items)
		}
		if body.Items[0].Email != nil || body.Items[1].Email == nil || *body.Items[1].Email != "a@b.by" {
			t.Fatalf("email: %+v", body.Items)
		}
		if body.Items[0].CreatedAt == "" {
			t.Fatalf("created_at пуст: %+v", body.Items[0])
		}
		if body.Items[0].Phone != "+375291111111" || body.Items[1].Name != "Иван" {
			t.Fatalf("поля: %+v", body.Items)
		}
	})

	t.Run("пагинация per_page=1 → 2 страницы", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/contact-messages?page=2&per_page=1", "", cookie)
		var body struct {
			Items []contactMessageDTO `json:"items"`
			Total int                 `json:"total"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body.Total != 2 || len(body.Items) != 1 || body.Items[0].Message != "Первое сообщение" {
			t.Fatalf("total=%d items=%+v", body.Total, body.Items)
		}
	})
}
