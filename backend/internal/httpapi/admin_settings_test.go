package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"gabbro/backend/internal/config"
	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"gabbro/backend/internal/usecase"
)

// stubTariffAdminRepo — in-memory AdminDeliveryTariffRepository.
type stubTariffAdminRepo struct {
	tariffs map[int64]domain.DeliveryTariff
	nextID  int64
}

func newStubTariffAdminRepo() *stubTariffAdminRepo {
	return &stubTariffAdminRepo{tariffs: map[int64]domain.DeliveryTariff{}}
}

func (s *stubTariffAdminRepo) List(context.Context) ([]domain.DeliveryTariff, error) {
	var out []domain.DeliveryTariff
	for id := int64(1); id <= s.nextID; id++ {
		if t, ok := s.tariffs[id]; ok {
			out = append(out, t)
		}
	}
	return out, nil
}

func (s *stubTariffAdminRepo) GetByID(_ context.Context, id int64) (*domain.DeliveryTariff, error) {
	t, ok := s.tariffs[id]
	if !ok {
		return nil, nil
	}
	return &t, nil
}

func (s *stubTariffAdminRepo) Create(_ context.Context, tariff *domain.DeliveryTariff) error {
	s.nextID++
	tariff.ID = s.nextID
	s.tariffs[tariff.ID] = *tariff
	return nil
}

func (s *stubTariffAdminRepo) Update(_ context.Context, tariff *domain.DeliveryTariff) error {
	if _, ok := s.tariffs[tariff.ID]; !ok {
		return repository.ErrTariffNotFound
	}
	s.tariffs[tariff.ID] = *tariff
	return nil
}

func (s *stubTariffAdminRepo) Delete(_ context.Context, id int64) error {
	if _, ok := s.tariffs[id]; !ok {
		return repository.ErrTariffNotFound
	}
	delete(s.tariffs, id)
	return nil
}

// stubSettingsRepo — in-memory SettingsRepository.
type stubSettingsRepo struct {
	values map[string]json.RawMessage
}

func newStubSettingsRepo() *stubSettingsRepo {
	return &stubSettingsRepo{values: map[string]json.RawMessage{
		"company_name":      json.RawMessage(`"Габбро-диабаз"`),
		"contact_phone":     json.RawMessage(`"+375 (00) 000-00-00"`),
		"contact_email":     json.RawMessage(`"info@example.by"`),
		"contact_address":   json.RawMessage(`"г. Борисов, ул. Примерная, 1"`),
		"messengers":        json.RawMessage(`[]`),
		"warehouse_lat":     json.RawMessage(`54.2279`),
		"warehouse_lon":     json.RawMessage(`28.5050`),
		"warehouse_address": json.RawMessage(`"г. Борисов (заглушка)"`),
		"vat_rate_percent":  json.RawMessage(`10`),
	}}
}

func (s *stubSettingsRepo) GetAll(context.Context) (map[string]json.RawMessage, error) {
	return s.values, nil
}

func (s *stubSettingsRepo) Upsert(_ context.Context, key string, value []byte) error {
	s.values[key] = value
	return nil
}

func buildAdminSettingsRouter(t *testing.T) (http.Handler, *stubTariffAdminRepo, *stubSettingsRepo) {
	t.Helper()
	authUC := usecase.NewAdminAuthUsecase(newStubAdminRepo(t))
	tariffs := newStubTariffAdminRepo()
	settings := newStubSettingsRepo()
	router := NewRouter(config.Config{AppEnv: "development"}, Dependencies{
		AdminAuthUC:     authUC,
		AdminTariffUC:   usecase.NewAdminTariffUsecase(tariffs),
		AdminSettingsUC: usecase.NewAdminSettingsUsecase(settings),
	})
	return router, tariffs, settings
}

func TestAdminTariffsHandlers(t *testing.T) {
	router, _, _ := buildAdminSettingsRouter(t)
	cookie := loginAdmin(t, router)

	t.Run("create → 201 и list", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodPost, "/api/admin/delivery-tariffs",
			`{"name":"До 5 т","max_weight_kg":5000,"base_rate_minor":10000,"per_km_rate_minor":150,"sort_order":20}`,
			cookie)
		if rec.Code != http.StatusCreated {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var dto deliveryTariffDTO
		if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if dto.ID == 0 || !dto.IsActive || dto.SortOrder != 20 {
			t.Fatalf("dto=%+v", dto)
		}

		rec = adminProductsRequest(t, router, http.MethodGet, "/api/admin/delivery-tariffs", "", cookie)
		var body struct {
			Items []deliveryTariffDTO `json:"items"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if len(body.Items) != 1 || body.Items[0].Name != "До 5 т" {
			t.Fatalf("items=%+v", body.Items)
		}
	})

	t.Run("create: невалидно → 400", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodPost, "/api/admin/delivery-tariffs",
			`{"name":"","max_weight_kg":0,"base_rate_minor":-1,"per_km_rate_minor":-1}`, cookie)
		details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		if _, ok := details["name"]; !ok {
			t.Fatalf("details=%v", details)
		}
	})

	t.Run("patch → 200; 404", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodPatch, "/api/admin/delivery-tariffs/1",
			`{"is_active":false,"base_rate_minor":20000}`, cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var dto deliveryTariffDTO
		_ = json.Unmarshal(rec.Body.Bytes(), &dto)
		if dto.IsActive || dto.BaseRateMinor != 20000 || dto.Name != "До 5 т" {
			t.Fatalf("dto=%+v", dto)
		}

		rec = adminProductsRequest(t, router, http.MethodPatch, "/api/admin/delivery-tariffs/99",
			`{"is_active":true}`, cookie)
		assertAPIError(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("delete → 204; повторно → 404", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodDelete, "/api/admin/delivery-tariffs/1", "", cookie)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status=%d", rec.Code)
		}
		rec = adminProductsRequest(t, router, http.MethodDelete, "/api/admin/delivery-tariffs/1", "", cookie)
		assertAPIError(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("без сессии → 401", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/delivery-tariffs", "", nil)
		assertAPIError(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")
	})
}

func TestAdminSettingsHandlers(t *testing.T) {
	router, _, settingsRepo := buildAdminSettingsRouter(t)
	cookie := loginAdmin(t, router)

	t.Run("GET §6.22 — 9 ключей, включая ставку НДС", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodGet, "/api/admin/settings", "", cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		var dto settingsDTO
		if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if dto.CompanyName != "Габбро-диабаз" || dto.WarehouseLat != 54.2279 || dto.ContactEmail != "info@example.by" {
			t.Fatalf("dto=%+v", dto)
		}
		if dto.VATRatePercent != 10 {
			t.Fatalf("vat_rate_percent=%d, ожидается 10 (seed)", dto.VATRatePercent)
		}
		if dto.Messengers == nil {
			t.Fatal("messengers должен быть массивом (не null)")
		}
	})

	t.Run("PATCH: vat_rate_percent — целое 0…100", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodPatch, "/api/admin/settings",
			`{"vat_rate_percent":20}`, cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var dto settingsDTO
		if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if dto.VATRatePercent != 20 {
			t.Fatalf("vat_rate_percent=%d, ожидается 20", dto.VATRatePercent)
		}

		for _, body := range []string{
			`{"vat_rate_percent":"10"}`,
			`{"vat_rate_percent":10.5}`,
			`{"vat_rate_percent":-1}`,
			`{"vat_rate_percent":101}`,
		} {
			rec := adminProductsRequest(t, router, http.MethodPatch, "/api/admin/settings", body, cookie)
			details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
			if _, ok := details["vat_rate_percent"]; !ok {
				t.Fatalf("body=%s: details=%v", body, details)
			}
		}
	})

	t.Run("PATCH §6.23: partial + полный набор в ответе", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodPatch, "/api/admin/settings",
			`{"company_name":"Новое имя","warehouse_lat":54.5,
			  "messengers":[{"type":"telegram","url":"https://t.me/gabbro"}]}`, cookie)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
		}
		var dto settingsDTO
		if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
			t.Fatalf("не JSON: %v", err)
		}
		if dto.CompanyName != "Новое имя" || dto.WarehouseLat != 54.5 || len(dto.Messengers) != 1 {
			t.Fatalf("dto=%+v", dto)
		}
		if dto.ContactPhone != "+375 (00) 000-00-00" {
			t.Fatalf("незатронутый ключ изменился: %+v", dto)
		}
		if _, ok := settingsRepo.values["company_name"]; !ok {
			t.Fatal("значение не сохранено")
		}
	})

	t.Run("PATCH: неизвестный ключ → 400", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodPatch, "/api/admin/settings",
			`{"hacked":true}`, cookie)
		details := assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		if _, ok := details["hacked"]; !ok {
			t.Fatalf("details=%v", details)
		}
	})

	t.Run("PATCH: неверный тип → 400", func(t *testing.T) {
		rec := adminProductsRequest(t, router, http.MethodPatch, "/api/admin/settings",
			`{"warehouse_lat":"54.2"}`, cookie)
		assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})
}

func TestPublicSettingsHandler(t *testing.T) {
	router, _, _ := buildAdminSettingsRouter(t)

	rec := adminProductsRequest(t, router, http.MethodGet, "/api/settings/public", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, тело=%s", rec.Code, rec.Body.String())
	}
	var dto struct {
		CompanyName string `json:"company_name"`
		Warehouse   struct {
			Lat     float64 `json:"lat"`
			Lon     float64 `json:"lon"`
			Address string  `json:"address"`
		} `json:"warehouse"`
		Messengers []messengerDTO `json:"messengers"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
		t.Fatalf("не JSON: %v", err)
	}
	if dto.CompanyName != "Габбро-диабаз" || dto.Warehouse.Lat != 54.2279 || dto.Warehouse.Address == "" {
		t.Fatalf("dto=%+v", dto)
	}
	if dto.Messengers == nil {
		t.Fatal("messengers должен быть []")
	}
}
