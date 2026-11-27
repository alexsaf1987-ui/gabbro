package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
)

// --- AdminOrderUsecase ---

type fakeAdminOrderRepo struct {
	items   []domain.OrderSummary
	total   int
	updated map[int64]domain.OrderStatus
	missing bool
}

func (f *fakeAdminOrderRepo) List(_ context.Context, filter repository.OrderFilter) ([]domain.OrderSummary, int, error) {
	var out []domain.OrderSummary
	for _, item := range f.items {
		if filter.Status != "" && string(item.Status) != filter.Status {
			continue
		}
		if filter.Query != "" && item.Number != filter.Query && item.CustomerName != filter.Query {
			continue
		}
		out = append(out, item)
	}
	return out, f.total, nil
}

func (f *fakeAdminOrderRepo) UpdateStatus(_ context.Context, id int64, status domain.OrderStatus) (time.Time, error) {
	if f.missing {
		return time.Time{}, repository.ErrOrderNotFound
	}
	if f.updated == nil {
		f.updated = map[int64]domain.OrderStatus{}
	}
	f.updated[id] = status
	return time.Date(2026, 9, 14, 13, 0, 0, 0, time.UTC), nil
}

// fakeOrderReads — управляемый OrderRepository (только чтение для admin get).
type fakeOrderReads struct {
	order *domain.Order
}

func (f *fakeOrderReads) Create(context.Context, *domain.Order) error { return nil }
func (f *fakeOrderReads) GetByID(context.Context, int64) (*domain.Order, error) {
	return f.order, nil
}
func (f *fakeOrderReads) GetByNumber(context.Context, string) (*domain.Order, error) {
	return f.order, nil
}

func TestAdminOrderUsecaseList(t *testing.T) {
	uc := NewAdminOrderUsecase(&fakeAdminOrderRepo{total: 2}, &fakeOrderReads{})

	t.Run("невалидный статус", func(t *testing.T) {
		_, _, err := uc.List(context.Background(), repository.OrderFilter{Status: "unknown"})
		var validationErr *domain.ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("err=%v, ожидается ValidationError", err)
		}
		if _, ok := validationErr.Fields["status"]; !ok {
			t.Fatalf("fields=%v", validationErr.Fields)
		}
	})

	t.Run("валидный статус", func(t *testing.T) {
		items, total, err := uc.List(context.Background(), repository.OrderFilter{Status: "new"})
		if err != nil || total != 2 || len(items) != 0 {
			t.Fatalf("items=%v total=%d err=%v", items, total, err)
		}
	})
}

func TestAdminOrderUsecaseUpdateStatus(t *testing.T) {
	newOrder := func(status domain.OrderStatus) *domain.Order {
		return &domain.Order{ID: 1, Number: "GBR-20260914-AAAAAA", Status: status}
	}

	t.Run("new → confirmed", func(t *testing.T) {
		repo := &fakeAdminOrderRepo{}
		uc := NewAdminOrderUsecase(repo, &fakeOrderReads{order: newOrder(domain.OrderStatusNew)})
		order, err := uc.UpdateStatus(context.Background(), 1, "confirmed")
		if err != nil {
			t.Fatalf("UpdateStatus: %v", err)
		}
		if order.Status != domain.OrderStatusConfirmed {
			t.Fatalf("status=%s", order.Status)
		}
		if repo.updated[1] != domain.OrderStatusConfirmed {
			t.Fatalf("репозиторий не обновлён: %v", repo.updated)
		}
	})

	t.Run("new → in_progress запрещён", func(t *testing.T) {
		repo := &fakeAdminOrderRepo{}
		uc := NewAdminOrderUsecase(repo, &fakeOrderReads{order: newOrder(domain.OrderStatusNew)})
		_, err := uc.UpdateStatus(context.Background(), 1, "in_progress")
		var validationErr *domain.ValidationError
		if !errors.As(err, &validationErr) || validationErr.Fields["status"] == "" {
			t.Fatalf("err=%v, ожидается ValidationError по status", err)
		}
		if len(repo.updated) != 0 {
			t.Fatal("статус не должен меняться при запрещённом переходе")
		}
	})

	t.Run("completed терминален", func(t *testing.T) {
		repo := &fakeAdminOrderRepo{}
		uc := NewAdminOrderUsecase(repo, &fakeOrderReads{order: newOrder(domain.OrderStatusCompleted)})
		if _, err := uc.UpdateStatus(context.Background(), 1, "cancelled"); err == nil {
			t.Fatal("из completed переходы запрещены")
		}
	})

	t.Run("неизвестный статус", func(t *testing.T) {
		uc := NewAdminOrderUsecase(&fakeAdminOrderRepo{}, &fakeOrderReads{order: newOrder(domain.OrderStatusNew)})
		if _, err := uc.UpdateStatus(context.Background(), 1, "shipped"); err == nil {
			t.Fatal("неизвестный статус должен отклоняться")
		}
	})

	t.Run("заказ не найден", func(t *testing.T) {
		uc := NewAdminOrderUsecase(&fakeAdminOrderRepo{}, &fakeOrderReads{order: nil})
		if _, err := uc.UpdateStatus(context.Background(), 1, "confirmed"); !errors.Is(err, repository.ErrOrderNotFound) {
			t.Fatalf("err=%v, ожидается ErrOrderNotFound", err)
		}
	})
}

// --- AdminTariffUsecase ---

type fakeAdminTariffRepo struct {
	tariffs map[int64]domain.DeliveryTariff
	nextID  int64
}

func newFakeAdminTariffRepo() *fakeAdminTariffRepo {
	return &fakeAdminTariffRepo{tariffs: map[int64]domain.DeliveryTariff{}}
}

func (f *fakeAdminTariffRepo) List(context.Context) ([]domain.DeliveryTariff, error) {
	var out []domain.DeliveryTariff
	for _, t := range f.tariffs {
		out = append(out, t)
	}
	return out, nil
}

func (f *fakeAdminTariffRepo) GetByID(_ context.Context, id int64) (*domain.DeliveryTariff, error) {
	t, ok := f.tariffs[id]
	if !ok {
		return nil, nil
	}
	return &t, nil
}

func (f *fakeAdminTariffRepo) Create(_ context.Context, tariff *domain.DeliveryTariff) error {
	f.nextID++
	tariff.ID = f.nextID
	f.tariffs[tariff.ID] = *tariff
	return nil
}

func (f *fakeAdminTariffRepo) Update(_ context.Context, tariff *domain.DeliveryTariff) error {
	if _, ok := f.tariffs[tariff.ID]; !ok {
		return repository.ErrTariffNotFound
	}
	f.tariffs[tariff.ID] = *tariff
	return nil
}

func (f *fakeAdminTariffRepo) Delete(_ context.Context, id int64) error {
	if _, ok := f.tariffs[id]; !ok {
		return repository.ErrTariffNotFound
	}
	delete(f.tariffs, id)
	return nil
}

func TestAdminTariffUsecase(t *testing.T) {
	repo := newFakeAdminTariffRepo()
	uc := NewAdminTariffUsecase(repo)

	t.Run("create + validation", func(t *testing.T) {
		tariff, err := uc.Create(context.Background(), domain.DeliveryTariffInput{
			Name: "До 5 т", MaxWeightKg: 5000, BaseRateMinor: 10000, PerKmRateMinor: 150,
			IsActive: true, SortOrder: 20,
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if tariff.ID != 1 {
			t.Fatalf("id=%d", tariff.ID)
		}

		if _, err := uc.Create(context.Background(), domain.DeliveryTariffInput{Name: ""}); err == nil {
			t.Fatal("невалидный тариф должен отклоняться")
		}
	})

	t.Run("update partial", func(t *testing.T) {
		active := false
		base := int64(20000)
		tariff, err := uc.Update(context.Background(), 1, domain.DeliveryTariffPatch{IsActive: &active, BaseRateMinor: &base})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if tariff.IsActive || tariff.BaseRateMinor != 20000 || tariff.Name != "До 5 т" {
			t.Fatalf("tariff=%+v", tariff)
		}
	})

	t.Run("not found", func(t *testing.T) {
		if _, err := uc.Update(context.Background(), 99, domain.DeliveryTariffPatch{}); !errors.Is(err, repository.ErrTariffNotFound) {
			t.Fatalf("err=%v, ожидается ErrTariffNotFound", err)
		}
		if err := uc.Delete(context.Background(), 99); !errors.Is(err, repository.ErrTariffNotFound) {
			t.Fatalf("err=%v, ожидается ErrTariffNotFound", err)
		}
	})

	t.Run("delete", func(t *testing.T) {
		if err := uc.Delete(context.Background(), 1); err != nil {
			t.Fatalf("Delete: %v", err)
		}
		if len(repo.tariffs) != 0 {
			t.Fatal("тариф должен быть удалён")
		}
	})
}

// --- AdminSettingsUsecase ---

type fakeSettingsRepo struct {
	values map[string]json.RawMessage
	upsert int
}

func newFakeSettingsRepo(t *testing.T) *fakeSettingsRepo {
	t.Helper()
	return &fakeSettingsRepo{values: map[string]json.RawMessage{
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

func (f *fakeSettingsRepo) GetAll(context.Context) (map[string]json.RawMessage, error) {
	return f.values, nil
}

func (f *fakeSettingsRepo) Upsert(_ context.Context, key string, value []byte) error {
	f.values[key] = value
	f.upsert++
	return nil
}

func TestAdminSettingsUsecase(t *testing.T) {
	repo := newFakeSettingsRepo(t)
	uc := NewAdminSettingsUsecase(repo)

	t.Run("get и ставка НДС из полного набора 9 ключей", func(t *testing.T) {
		settings, err := uc.Get(context.Background())
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if settings.CompanyName != "Габбро-диабаз" || settings.WarehouseLat != 54.2279 {
			t.Fatalf("settings=%+v", settings)
		}
		if settings.VATRatePercent != 10 {
			t.Fatalf("vat_rate_percent=%d, ожидается 10 (seed)", settings.VATRatePercent)
		}
		rate, err := uc.VATRatePercent(context.Background())
		if err != nil || rate != 10 {
			t.Fatalf("VATRatePercent=%d err=%v, ожидается 10/nil", rate, err)
		}
	})

	t.Run("update vat_rate_percent читается обратно", func(t *testing.T) {
		settings, err := uc.Update(context.Background(), map[string]any{"vat_rate_percent": 20.0})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if settings.VATRatePercent != 20 {
			t.Fatalf("vat_rate_percent=%d, ожидается 20", settings.VATRatePercent)
		}
		var stored float64
		if err := json.Unmarshal(repo.values["vat_rate_percent"], &stored); err != nil || stored != 20 {
			t.Fatalf("в БД vat_rate_percent=%s (err=%v)", repo.values["vat_rate_percent"], err)
		}
	})

	t.Run("update partial сохраняет только затронутые ключи", func(t *testing.T) {
		before := repo.upsert
		settings, err := uc.Update(context.Background(), map[string]any{
			"company_name": "Новое имя",
			"messengers":   []any{map[string]any{"type": "telegram", "url": "https://t.me/gabbro"}},
		})
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if settings.CompanyName != "Новое имя" || len(settings.Messengers) != 1 {
			t.Fatalf("settings=%+v", settings)
		}
		if repo.upsert-before != 2 {
			t.Fatalf("upsert=%d, ожидается 2", repo.upsert)
		}
		var stored []map[string]string
		if err := json.Unmarshal(repo.values["messengers"], &stored); err != nil {
			t.Fatalf("messengers JSON: %v", err)
		}
		if stored[0]["type"] != "telegram" {
			t.Fatalf("stored=%v", stored)
		}
	})

	t.Run("неизвестный ключ", func(t *testing.T) {
		_, err := uc.Update(context.Background(), map[string]any{"drop_table": true})
		var validationErr *domain.ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("err=%v, ожидается ValidationError", err)
		}
	})

	t.Run("битое значение в БД → ошибка чтения", func(t *testing.T) {
		repo.values["warehouse_lat"] = json.RawMessage(`"не число"`)
		if _, err := uc.Get(context.Background()); err == nil {
			t.Fatal("ожидалась ошибка при некорректном значении в БД")
		}
		repo.values["warehouse_lat"] = json.RawMessage(`54.2279`)
	})
}
