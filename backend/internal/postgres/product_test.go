package postgres

import (
	"context"
	"testing"

	"gabbro/backend/internal/testhelper"
)

// TestMigration000003DropVATColumn — миграция 000003 (D-039): после up колонки
// price_byn_vat_minor нет; down возвращает колонку; повторный up снова удаляет.
func TestMigration000003DropVATColumn(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)

	vatColumnExists := func() bool {
		t.Helper()
		var exists bool
		if err := pool.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_name = 'products' AND column_name = 'price_byn_vat_minor'
			)
		`).Scan(&exists); err != nil {
			t.Fatalf("information_schema: %v", err)
		}
		return exists
	}

	if vatColumnExists() {
		t.Fatal("после up (версия 3) колонки price_byn_vat_minor быть не должно")
	}

	testhelper.MigrateTo(t, 2) // 000003 down
	if !vatColumnExists() {
		t.Fatal("down миграции 000003 обязан вернуть колонку price_byn_vat_minor")
	}

	testhelper.MigrateTo(t, 3) // 000003 up
	if vatColumnExists() {
		t.Fatal("повторный up миграции 000003 обязан снова удалить колонку")
	}

	// Товары читаются/пишутся без удалённой колонки.
	testhelper.TruncateTables(ctx, t, pool, "product_images", "products")
	if _, err := pool.Exec(ctx, `
		INSERT INTO products (name, size_mm, pcs_per_m2, weight_per_m2, price_byn_minor, description, is_active)
		VALUES ('Плитка после 000003', '80x80x50', 121, 123.000, 220000, 'Описание', true)
	`); err != nil {
		t.Fatalf("insert без колонки price_byn_vat_minor: %v", err)
	}
	products, err := NewProductRepository(pool).ListActive(ctx)
	if err != nil || len(products) != 1 || products[0].PriceBYNMinor != 220000 {
		t.Fatalf("ListActive после 000003: err=%v products=%+v", err, products)
	}
}

func TestProductRepositoryIntegration(t *testing.T) {

	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)
	testhelper.TruncateTables(ctx, t, pool, "product_images", "products")

	repo := NewProductRepository(pool)

	// Seed data
	if _, err := pool.Exec(ctx, `
		INSERT INTO products (id, name, size_mm, pcs_per_m2, weight_per_m2, price_byn_minor, description, is_active)
		VALUES (1, 'Плитка A', '80x80x50', 121, 123.000, 220000, 'Описание A', true),
		       (2, 'Плитка B', '100x100x100', 81, 259.000, 260000, 'Описание B', false)
	`); err != nil {
		t.Fatalf("insert products: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO product_images (product_id, file_path, mime_type, size_bytes, sort_order)
		VALUES (1, 'products/a1.jpg', 'image/jpeg', 1024, 0),
		       (1, 'products/a2.jpg', 'image/jpeg', 2048, 1)
	`); err != nil {
		t.Fatalf("insert images: %v", err)
	}

	t.Run("ListActive returns only active products with images", func(t *testing.T) {
		products, err := repo.ListActive(ctx)
		if err != nil {
			t.Fatalf("ListActive: %v", err)
		}
		if len(products) != 1 {
			t.Fatalf("len=%d, ожидается 1", len(products))
		}
		p := products[0]
		if p.Name != "Плитка A" {
			t.Fatalf("name=%q", p.Name)
		}
		if len(p.Images) != 2 {
			t.Fatalf("images=%d, ожидается 2", len(p.Images))
		}
		if p.Images[0].FilePath != "products/a1.jpg" {
			t.Fatalf("first image=%q", p.Images[0].FilePath)
		}
	})

	t.Run("GetByID returns product including inactive", func(t *testing.T) {
		p, err := repo.GetByID(ctx, 2)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if p == nil {
			t.Fatal("ожидается товар, получен nil")
		}
		if p.Name != "Плитка B" {
			t.Fatalf("name=%q", p.Name)
		}
	})

	t.Run("GetByID missing returns nil", func(t *testing.T) {
		p, err := repo.GetByID(ctx, 999)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if p != nil {
			t.Fatal("ожидается nil")
		}
	})

	t.Run("GetByIDs returns active and inactive without duplicates", func(t *testing.T) {
		products, err := repo.GetByIDs(ctx, []int64{2, 1, 1})
		if err != nil {
			t.Fatalf("GetByIDs: %v", err)
		}
		if len(products) != 2 {
			t.Fatalf("len=%d, ожидается 2", len(products))
		}
		if products[0].ID != 1 || products[1].ID != 2 {
			t.Fatalf("ожидалась сортировка id ASC: %d, %d", products[0].ID, products[1].ID)
		}
		if products[0].IsActive != true || products[1].IsActive != false {
			t.Fatal("GetByIDs обязан включать и неактивные товары (фильтр — в usecase)")
		}
	})

	t.Run("GetByIDs missing and empty input", func(t *testing.T) {
		products, err := repo.GetByIDs(ctx, []int64{999})
		if err != nil {
			t.Fatalf("GetByIDs: %v", err)
		}
		if len(products) != 0 {
			t.Fatalf("len=%d, ожидается 0", len(products))
		}

		empty, err := repo.GetByIDs(ctx, nil)
		if err != nil {
			t.Fatalf("GetByIDs(nil): %v", err)
		}
		if len(empty) != 0 {
			t.Fatalf("GetByIDs(nil) len=%d, ожидается 0", len(empty))
		}
	})
}
