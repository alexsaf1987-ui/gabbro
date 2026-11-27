package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"gabbro/backend/internal/testhelper"
)

func TestAdminDeliveryTariffRepositoryIntegration(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)
	testhelper.TruncateTables(ctx, t, pool, "delivery_tariffs")
	repo := NewAdminDeliveryTariffRepository(pool)

	t.Run("create/get/update/delete", func(t *testing.T) {
		tariff := &domain.DeliveryTariff{Name: "До 5 т", MaxWeightKg: 5000, BaseRateMinor: 10000,
			PerKmRateMinor: 150, IsActive: true, SortOrder: 20}
		if err := repo.Create(ctx, tariff); err != nil {
			t.Fatalf("Create: %v", err)
		}
		if tariff.ID == 0 {
			t.Fatal("ID не заполнен")
		}

		got, err := repo.GetByID(ctx, tariff.ID)
		if err != nil || got == nil || got.Name != "До 5 т" {
			t.Fatalf("GetByID: %v %+v", err, got)
		}

		got.IsActive = false
		got.BaseRateMinor = 20000
		if err := repo.Update(ctx, got); err != nil {
			t.Fatalf("Update: %v", err)
		}
		got, _ = repo.GetByID(ctx, tariff.ID)
		if got.IsActive || got.BaseRateMinor != 20000 {
			t.Fatalf("после update: %+v", got)
		}

		if err := repo.Delete(ctx, tariff.ID); err != nil {
			t.Fatalf("Delete: %v", err)
		}
		if got, _ := repo.GetByID(ctx, tariff.ID); got != nil {
			t.Fatal("тариф должен быть удалён")
		}
		if err := repo.Delete(ctx, tariff.ID); !errors.Is(err, repository.ErrTariffNotFound) {
			t.Fatalf("err=%v, ожидается ErrTariffNotFound", err)
		}
	})

	t.Run("list: сортировка sort_order, id", func(t *testing.T) {
		seed := []struct {
			name      string
			sortOrder int
		}{
			{"До 20 т", 30},
			{"До 1.5 т", 10},
			{"До 5 т", 20},
		}
		for i, item := range seed {
			tariff := &domain.DeliveryTariff{Name: item.name, MaxWeightKg: float64(1000 * (i + 1)),
				BaseRateMinor: 5000, IsActive: true, SortOrder: item.sortOrder}
			if err := repo.Create(ctx, tariff); err != nil {
				t.Fatalf("Create: %v", err)
			}
		}
		items, err := repo.List(ctx)
		if err != nil || len(items) != 3 {
			t.Fatalf("List: %v len=%d", err, len(items))
		}
		if items[0].Name != "До 1.5 т" || items[1].Name != "До 5 т" || items[2].Name != "До 20 т" {
			t.Fatalf("порядок: %+v", items)
		}
	})
}

func TestSettingsRepositoryIntegration(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)
	testhelper.TruncateTables(ctx, t, pool, "settings")
	repo := NewSettingsRepository(pool)

	values := map[string]string{
		"company_name":      `"Габбро-диабаз"`,
		"warehouse_lat":     `54.2279`,
		"messengers":        `[{"type":"telegram","url":"https://t.me/gabbro"}]`,
		"warehouse_address": `"г. Борисов (заглушка)"`,
	}
	for key, value := range values {
		if err := repo.Upsert(ctx, key, []byte(value)); err != nil {
			t.Fatalf("Upsert %s: %v", key, err)
		}
	}

	got, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(got) != len(values) {
		t.Fatalf("ключей=%d", len(got))
	}
	var messengers []map[string]string
	if err := json.Unmarshal(got["messengers"], &messengers); err != nil {
		t.Fatalf("messengers: %v", err)
	}
	if messengers[0]["type"] != "telegram" {
		t.Fatalf("messengers=%v", messengers)
	}

	// Upsert перезаписывает значение
	if err := repo.Upsert(ctx, "company_name", []byte(`"Новое"`)); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	got, _ = repo.GetAll(ctx)
	if string(got["company_name"]) != `"Новое"` {
		t.Fatalf("company_name=%s", got["company_name"])
	}
}
