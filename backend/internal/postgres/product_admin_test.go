package postgres

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"gabbro/backend/internal/testhelper"
)

func TestAdminProductRepositoryIntegration(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)
	testhelper.TruncateTables(ctx, t, pool, "product_images", "products", "orders", "order_items")

	repo := NewAdminProductRepository(pool)

	seed := func(id int64, name string, active bool) {
		if _, err := pool.Exec(ctx, `
			INSERT INTO products (id, name, size_mm, pcs_per_m2, weight_per_m2, price_byn_minor, description, is_active)
			VALUES ($1, $2, '80x80x50', 121, 123.0, 220000, 'Описание', $3)
		`, id, name, active); err != nil {
			t.Fatalf("seed product: %v", err)
		}
	}
	seed(1, "Плитка А", true)
	seed(2, "Плитка Б", false)
	if _, err := pool.Exec(ctx, `SELECT setval('products_id_seq', (SELECT max(id) FROM products))`); err != nil {
		t.Fatalf("setval: %v", err)
	}

	t.Run("List с фильтрами и пагинацией", func(t *testing.T) {
		all, total, err := repo.List(ctx, repository.ProductFilter{Page: 1, PerPage: 20})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if total != 2 || len(all) != 2 {
			t.Fatalf("total=%d len=%d", total, len(all))
		}

		onlyActive, total, err := repo.List(ctx, repository.ProductFilter{
			IsActive: boolPtr(true), Page: 1, PerPage: 20,
		})
		if err != nil {
			t.Fatalf("List active: %v", err)
		}
		if total != 1 || onlyActive[0].Name != "Плитка А" {
			t.Fatalf("total=%d items=%+v", total, onlyActive)
		}

		byQuery, total, err := repo.List(ctx, repository.ProductFilter{Query: "Плитка Б", Page: 1, PerPage: 20})
		if err != nil {
			t.Fatalf("List q: %v", err)
		}
		if total != 1 || byQuery[0].Name != "Плитка Б" {
			t.Fatalf("total=%d items=%+v", total, byQuery)
		}

		page2, total, err := repo.List(ctx, repository.ProductFilter{Page: 2, PerPage: 1})
		if err != nil {
			t.Fatalf("List page2: %v", err)
		}
		if total != 2 || len(page2) != 1 {
			t.Fatalf("total=%d len=%d", total, len(page2))
		}
	})

	t.Run("Create заполняет ID и читается", func(t *testing.T) {
		product := &domain.Product{
			Name: "Новый товар", SizeMM: "60x60x30", PcsPerM2: 100, WeightPerM2: 90.5,
			PriceBYNMinor: 150000, Description: "Новинка", IsActive: true,
		}
		if err := repo.Create(ctx, product); err != nil {
			t.Fatalf("Create: %v", err)
		}
		if product.ID == 0 {
			t.Fatal("ID не заполнен")
		}
		got, total, err := repo.List(ctx, repository.ProductFilter{Page: 1, PerPage: 100})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		_ = total
		var found bool
		for _, p := range got {
			if p.ID == product.ID && p.Name == "Новый товар" && p.PriceBYNMinor == 150000 {
				found = true
			}
		}
		if !found {
			t.Fatal("созданный товар не найден")
		}
	})

	t.Run("Update обновляет поля и возвращает 404-сигнал для отсутствующего", func(t *testing.T) {
		product := &domain.Product{
			ID: 2, Name: "Плитка Б2", SizeMM: "80x80x80", PcsPerM2: 121, WeightPerM2: 198.0,
			PriceBYNMinor: 250000, Description: "Обновлено", IsActive: false,
		}
		if err := repo.Update(ctx, product); err != nil {
			t.Fatalf("Update: %v", err)
		}
		got, total, err := repo.List(ctx, repository.ProductFilter{Query: "Плитка Б2", Page: 1, PerPage: 20})
		if err != nil || len(got) != 1 {
			t.Fatalf("List после update: %v %d", err, len(got))
		}
		_ = total
		if got[0].PriceBYNMinor != 250000 || got[0].Description != "Обновлено" {
			t.Fatalf("поля не обновились: %+v", got[0])
		}

		missing := &domain.Product{ID: 999, Name: "x", SizeMM: "y", PcsPerM2: 1, WeightPerM2: 1,
			PriceBYNMinor: 1, IsActive: true}
		if err := repo.Update(ctx, missing); !errors.Is(err, repository.ErrProductNotFound) {
			t.Fatalf("err=%v, ожидается ErrProductNotFound", err)
		}
	})

	t.Run("Delete: 409 для товара в заказе, 404 для отсутствующего", func(t *testing.T) {
		// товар 1 входит в заказ → удаление запрещено (§7)
		if _, err := pool.Exec(ctx, `
			INSERT INTO orders (order_number, customer_name, phone, email, address,
				delivery_lat, delivery_lon, distance_km, total_weight_kg,
				products_total_minor, delivery_total_minor, total_minor)
			VALUES ('GBR-20260914-AAAAAA', 'Иван', '+375291234567', 'a@b.c', 'г. Минск, ул. А, 1',
				54.1, 28.1, 1.0, 1.0, 1, 1, 2)
		`); err != nil {
			t.Fatalf("seed order: %v", err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO order_items (order_id, product_id, product_name, size_mm, pcs_per_m2,
				weight_per_m2, area_m2, quantity, unit_price_minor, line_total_minor, weight_kg)
			SELECT id, 1, 'Плитка А', '80x80x50', 121, 123.0, 1.0, 121, 220000, 220000, 123.0
			FROM orders WHERE order_number = 'GBR-20260914-AAAAAA'
		`); err != nil {
			t.Fatalf("seed order item: %v", err)
		}

		if err := repo.Delete(ctx, 1); !errors.Is(err, repository.ErrProductUsedInOrders) {
			t.Fatalf("err=%v, ожидается ErrProductUsedInOrders", err)
		}
		if err := repo.Delete(ctx, 999); !errors.Is(err, repository.ErrProductNotFound) {
			t.Fatalf("err=%v, ожидается ErrProductNotFound", err)
		}
	})

	t.Run("изображения: add/delete", func(t *testing.T) {
		image := &domain.ProductImage{
			FilePath: "products/uuid1.jpg", MimeType: "image/jpeg", SizeBytes: 100, AltText: nil, SortOrder: 0,
		}
		if err := repo.AddImage(ctx, 1, image); err != nil {
			t.Fatalf("AddImage: %v", err)
		}
		if image.ID == 0 {
			t.Fatal("image ID не заполнен")
		}

		got, total, err := repo.List(ctx, repository.ProductFilter{Query: "Плитка А", Page: 1, PerPage: 20})
		if err != nil || len(got) != 1 || len(got[0].Images) != 1 {
			t.Fatalf("images: err=%v products=%+v", err, got)
		}
		_ = total
		if got[0].Images[0].FilePath != "products/uuid1.jpg" {
			t.Fatalf("image path=%q", got[0].Images[0].FilePath)
		}

		deleted, err := repo.DeleteImage(ctx, 1, image.ID)
		if err != nil {
			t.Fatalf("DeleteImage: %v", err)
		}
		if deleted == nil || deleted.FilePath != "products/uuid1.jpg" {
			t.Fatalf("deleted=%+v", deleted)
		}

		missing, err := repo.DeleteImage(ctx, 1, image.ID)
		if err != nil {
			t.Fatalf("DeleteImage повторно: %v", err)
		}
		if missing != nil {
			t.Fatal("повторное удаление → nil")
		}

		// изображение для несуществующего товара → ErrProductNotFound (FK)
		orphan := &domain.ProductImage{FilePath: "products/uuid2.png", MimeType: "image/png", SizeBytes: 10}
		if err := repo.AddImage(ctx, 999, orphan); !errors.Is(err, repository.ErrProductNotFound) {
			t.Fatalf("err=%v, ожидается ErrProductNotFound", err)
		}
	})
}

func TestDashboardRepositoryIntegration(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)
	testhelper.TruncateTables(ctx, t, pool, "orders", "products", "reviews")

	if _, err := pool.Exec(ctx, `INSERT INTO products (name, size_mm, pcs_per_m2, weight_per_m2, price_byn_minor, is_active)
		VALUES ('A', '1x1', 1, 1.0, 1, TRUE), ('B', '1x1', 1, 1.0, 1, FALSE)`); err != nil {
		t.Fatalf("seed products: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO reviews (name, phone, rating, text, status)
		VALUES ('А', '+375291234567', 5, 'отличный отзыв длиной больше десяти символов', 'pending')`); err != nil {
		t.Fatalf("seed review: %v", err)
	}
	for i := 0; i < 7; i++ {
		status := "confirmed"
		if i == 0 {
			status = "new"
		}
		number := fmt.Sprintf("GBR-20260914-%06d", i)
		if _, err := pool.Exec(ctx, `
			INSERT INTO orders (order_number, customer_name, phone, email, address,
				delivery_lat, delivery_lon, distance_km, total_weight_kg,
				products_total_minor, delivery_total_minor, total_minor, status)
			VALUES ($1, 'Иван', '+375291234567', 'a@b.c', 'г. Минск, ул. А, 1',
				54.1, 28.1, 1.0, 1.0, 1, 1, 2, $2)
		`, number, status); err != nil {
			t.Fatalf("seed order %d: %v", i, err)
		}
		// created_at монотонно растёт для проверки сортировки recent (свежий — i=0)
		if _, err := pool.Exec(ctx, `UPDATE orders SET created_at = now() - ($1::int * interval '1 minute') WHERE order_number = $2`,
			i, number); err != nil {
			t.Fatalf("created_at: %v", err)
		}
	}

	stats, err := NewDashboardRepository(pool).Stats(ctx)
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	if stats.NewOrders != 1 {
		t.Fatalf("new_orders=%d", stats.NewOrders)
	}
	if stats.PendingReviews != 1 {
		t.Fatalf("pending_reviews=%d", stats.PendingReviews)
	}
	if stats.ActiveProducts != 1 {
		t.Fatalf("active_products=%d", stats.ActiveProducts)
	}
	if stats.TotalOrders != 7 {
		t.Fatalf("total_orders=%d", stats.TotalOrders)
	}
	if len(stats.RecentOrders) != 5 {
		t.Fatalf("recent_orders=%d, ожидается 5", len(stats.RecentOrders))
	}
	// самый свежий (i=0, новый) — первым
	if stats.RecentOrders[0].Status != "new" {
		t.Fatalf("первый recent: %+v", stats.RecentOrders[0])
	}
	if stats.RecentOrders[0].Number != "GBR-20260914-000000" {
		t.Fatalf("первый recent number=%q", stats.RecentOrders[0].Number)
	}
}

func boolPtr(v bool) *bool { return &v }
