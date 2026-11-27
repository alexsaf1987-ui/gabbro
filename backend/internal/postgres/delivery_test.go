package postgres

import (
	"context"
	"testing"

	"gabbro/backend/internal/testhelper"
)

// TestDeliveryTariffRepositoryIntegration — ListActive против реальной PostgreSQL (§14).
func TestDeliveryTariffRepositoryIntegration(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)
	testhelper.TruncateTables(ctx, t, pool, "delivery_tariffs")

	if _, err := pool.Exec(ctx, `
		INSERT INTO delivery_tariffs (name, max_weight_kg, base_rate_minor, per_km_rate_minor, is_active, sort_order)
		VALUES ('До 20 т', 20000.0, 20000, 250, true, 30),
		       ('До 1.5 т', 1500.0, 5000, 100, true, 10),
		       ('До 5 т', 5000.0, 10000, 150, true, 20),
		       ('Выключенный', 1000.0, 100, 10, false, 5)
	`); err != nil {
		t.Fatalf("insert tariffs: %v", err)
	}

	tariffs, err := NewDeliveryTariffRepository(pool).ListActive(ctx)
	if err != nil {
		t.Fatalf("ListActive: %v", err)
	}
	if len(tariffs) != 3 {
		t.Fatalf("тарифов=%d, ожидается 3 (неактивный исключён)", len(tariffs))
	}
	wantOrder := []string{"До 1.5 т", "До 5 т", "До 20 т"}
	for i, want := range wantOrder {
		if tariffs[i].Name != want {
			t.Fatalf("tariffs[%d]=%q, ожидается %q (сортировка по max_weight_kg)", i, tariffs[i].Name, want)
		}
		if !tariffs[i].IsActive {
			t.Fatalf("tariffs[%d] неактивен", i)
		}
	}
	if tariffs[1].MaxWeightKg != 5000 || tariffs[1].BaseRateMinor != 10000 || tariffs[1].PerKmRateMinor != 150 {
		t.Fatalf("тариф «До 5 т» прочитан неверно: %+v", tariffs[1])
	}
}
