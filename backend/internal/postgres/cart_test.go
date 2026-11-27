package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/seed"
	"gabbro/backend/internal/testhelper"
	"gabbro/backend/internal/usecase"
	"github.com/jackc/pgx/v5/pgxpool"
)

// seedSettings — полный набор настроек (9 ключей), включая ставку НДС (D-039).
func seedSettings(ctx context.Context, t *testing.T, pool *pgxpool.Pool, vatRate int) {
	t.Helper()
	repo := NewSettingsRepository(pool)
	for key, value := range map[string]any{
		"company_name":      "Габбро-диабаз",
		"contact_phone":     "+375 (29) 123-45-67",
		"contact_email":     "sales@gabbro.by",
		"contact_address":   "г. Борисов, ул. Складская, 1",
		"messengers":        []any{},
		"warehouse_lat":     54.2279,
		"warehouse_lon":     28.5050,
		"warehouse_address": "г. Борисов, ул. Складская, 1",
		"vat_rate_percent":  vatRate,
	} {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("json %s: %v", key, err)
		}
		if err := repo.Upsert(ctx, key, raw); err != nil {
			t.Fatalf("upsert %s: %v", key, err)
		}
	}
}

// TestSeedSettingsIntegration — seed кладёт vat_rate_percent = 10, все 9 ключей
// читаются через AdminSettingsUsecase (round-trip, D-039/DATABASE.md §2.10).
func TestSeedSettingsIntegration(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)
	testhelper.TruncateTables(ctx, t, pool, "admins", "products", "product_images", "delivery_tariffs", "settings")

	if _, err := seed.Run(ctx, pool, "TestPassword123"); err != nil {
		t.Fatalf("seed.Run: %v", err)
	}

	settingsUC := usecase.NewAdminSettingsUsecase(NewSettingsRepository(pool))
	settings, err := settingsUC.Get(ctx)
	if err != nil {
		t.Fatalf("настройки после seed не читаются: %v", err)
	}
	if settings.VATRatePercent != 10 {
		t.Fatalf("vat_rate_percent=%d, ожидается 10", settings.VATRatePercent)
	}
	rate, err := settingsUC.VATRatePercent(ctx)
	if err != nil || rate != 10 {
		t.Fatalf("VATRatePercent=%d err=%v, ожидается 10/nil", rate, err)
	}
}

// TestCartUsecaseIntegration — серверный пересчёт корзины против реальной PostgreSQL (§40).
func TestCartUsecaseIntegration(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)
	testhelper.TruncateTables(ctx, t, pool, "product_images", "products", "settings")
	seedSettings(ctx, t, pool, 10)

	if _, err := pool.Exec(ctx, `
		INSERT INTO products (id, name, size_mm, pcs_per_m2, weight_per_m2, price_byn_minor, description, is_active)
		VALUES (1, 'Плитка 80x80x50', '80x80x50', 121, 123.000, 220000, 'Пример §5.4', true),
		       (2, 'Плитка неактивная', '100x100x100', 81, 259.000, 260000, 'Снята с продажи', false)
	`); err != nil {
		t.Fatalf("insert products: %v", err)
	}

	repo := NewProductRepository(pool)
	settingsUC := usecase.NewAdminSettingsUsecase(NewSettingsRepository(pool))
	uc := usecase.NewCartUsecase(repo, settingsUC)

	t.Run("пример §5.4 с НДС 10 %% пересчитывается по БД", func(t *testing.T) {
		summary, err := uc.Recalculate(ctx, []domain.CartItemInput{{ProductID: 1, AreaM2: 12.5}})
		if err != nil {
			t.Fatalf("Recalculate: %v", err)
		}
		if len(summary.Lines) != 1 {
			t.Fatalf("lines=%d, ожидается 1", len(summary.Lines))
		}
		line := summary.Lines[0]
		if line.Quantity != 1513 || line.WeightKg != 1537.5 ||
			line.UnitPriceMinor != 242000 || line.LineTotalMinor != 3025000 {
			t.Fatalf("строка не совпала с §5.4 (с НДС): %+v", line)
		}
		if summary.ProductsTotalMinor != 3025000 || summary.TotalWeightKg != 1537.5 {
			t.Fatalf("итоги: %+v", summary)
		}
	})

	t.Run("смена ставки в БД меняет суммы без правки кода (D-039)", func(t *testing.T) {
		repo := NewSettingsRepository(pool)
		if err := repo.Upsert(ctx, "vat_rate_percent", []byte(`20`)); err != nil {
			t.Fatalf("upsert vat: %v", err)
		}
		t.Cleanup(func() {
			if err := repo.Upsert(ctx, "vat_rate_percent", []byte(`10`)); err != nil {
				t.Fatalf("restore vat: %v", err)
			}
		})

		summary, err := uc.Recalculate(ctx, []domain.CartItemInput{{ProductID: 1, AreaM2: 12.5}})
		if err != nil {
			t.Fatalf("Recalculate: %v", err)
		}
		if summary.Lines[0].UnitPriceMinor != 264000 || summary.ProductsTotalMinor != 3300000 {
			t.Fatalf("ставка 20 %%: unit=%d total=%d", summary.Lines[0].UnitPriceMinor, summary.ProductsTotalMinor)
		}
	})

	t.Run("цена берётся из БД, а не от клиента (§40 подмена цены невозможна)", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `UPDATE products SET price_byn_minor = 100000 WHERE id = 1`); err != nil {
			t.Fatalf("update price: %v", err)
		}
		t.Cleanup(func() {
			if _, err := pool.Exec(ctx, `UPDATE products SET price_byn_minor = 220000 WHERE id = 1`); err != nil {
				t.Fatalf("restore price: %v", err)
			}
		})

		summary, err := uc.Recalculate(ctx, []domain.CartItemInput{{ProductID: 1, AreaM2: 12.5}})
		if err != nil {
			t.Fatalf("Recalculate: %v", err)
		}
		if summary.ProductsTotalMinor != 1375000 {
			t.Fatalf("итог=%d, ожидается 1375000 (110000 × 12.5 из БД)", summary.ProductsTotalMinor)
		}
	})

	t.Run("неактивный товар заказать нельзя (§40)", func(t *testing.T) {
		_, err := uc.Recalculate(ctx, []domain.CartItemInput{{ProductID: 2, AreaM2: 1}})
		var validationErr *domain.ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("ожидался *domain.ValidationError, получено %v", err)
		}
		if _, ok := validationErr.Fields["items"]; !ok {
			t.Fatalf("details без ключа items: %v", validationErr.Fields)
		}
	})

	t.Run("несуществующий товар заказать нельзя (§40)", func(t *testing.T) {
		_, err := uc.Recalculate(ctx, []domain.CartItemInput{{ProductID: 999, AreaM2: 1}})
		var validationErr *domain.ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("ожидался *domain.ValidationError, получено %v", err)
		}
	})

	t.Run("невалидная площадь отсекается до БД", func(t *testing.T) {
		_, err := uc.Recalculate(ctx, []domain.CartItemInput{{ProductID: 1, AreaM2: 100000.5}})
		var validationErr *domain.ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("ожидался *domain.ValidationError, получено %v", err)
		}
		if _, ok := validationErr.Fields["items.0.area_m2"]; !ok {
			t.Fatalf("details без ключа items.0.area_m2: %v", validationErr.Fields)
		}
	})

	t.Run("две позиции: строки и итоги", func(t *testing.T) {
		if _, err := pool.Exec(ctx, `
			INSERT INTO products (id, name, size_mm, pcs_per_m2, weight_per_m2, price_byn_minor, description, is_active)
			VALUES (3, 'Плитка 100x100x100', '100x100x100', 81, 259.000, 260000, 'Вторая', true)
			ON CONFLICT (id) DO NOTHING
		`); err != nil {
			t.Fatalf("insert third product: %v", err)
		}

		summary, err := uc.Recalculate(ctx, []domain.CartItemInput{
			{ProductID: 1, AreaM2: 12.5},
			{ProductID: 3, AreaM2: 10},
		})
		if err != nil {
			t.Fatalf("Recalculate: %v", err)
		}
		if summary.ProductsTotalMinor != 3025000+2860000 {
			t.Fatalf("products_total=%d", summary.ProductsTotalMinor)
		}
		if summary.TotalWeightKg != 1537.5+2590 {
			t.Fatalf("total_weight=%v", summary.TotalWeightKg)
		}
	})
}
