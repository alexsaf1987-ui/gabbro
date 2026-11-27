package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"gabbro/backend/internal/testhelper"
)

func TestAdminOrderRepositoryIntegration(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)
	testhelper.TruncateTables(ctx, t, pool, "orders", "order_items")

	seedOrder := func(number, name, phone, email, status string, minutesAgo int) {
		if _, err := pool.Exec(ctx, `
			INSERT INTO orders (order_number, customer_name, phone, email, address,
				delivery_lat, delivery_lon, distance_km, total_weight_kg,
				products_total_minor, delivery_total_minor, total_minor, status, created_at)
			VALUES ($1, $2, $3, $4, 'г. Минск, ул. Примерная, 10',
				54.1, 28.1, 1.0, 1.0, 100, 10, 110, $5, now() - ($6::int * interval '1 minute'))
		`, number, name, phone, email, status, minutesAgo); err != nil {
			t.Fatalf("seed order %s: %v", number, err)
		}
	}
	seedOrder("GBR-20260914-AAAAA1", "Иван Петров", "+375291111111", "ivan@example.com", "new", 0)
	seedOrder("GBR-20260914-AAAAA2", "Пётр Сидоров", "+375292222222", "petr@example.com", "confirmed", 10)
	seedOrder("GBR-20260914-AAAAA3", "Иван Петров", "+375293333333", "third@example.com", "new", 20)

	repo := NewAdminOrderRepository(pool)

	t.Run("list: сортировка created_at DESC", func(t *testing.T) {
		items, total, err := repo.List(ctx, repository.OrderFilter{Page: 1, PerPage: 20})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if total != 3 || len(items) != 3 {
			t.Fatalf("total=%d len=%d", total, len(items))
		}
		if items[0].Number != "GBR-20260914-AAAAA1" || items[2].Number != "GBR-20260914-AAAAA3" {
			t.Fatalf("порядок: %s … %s", items[0].Number, items[2].Number)
		}
	})

	t.Run("list: фильтр status", func(t *testing.T) {
		items, total, err := repo.List(ctx, repository.OrderFilter{Status: "new", Page: 1, PerPage: 20})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if total != 2 || len(items) != 2 {
			t.Fatalf("total=%d len=%d", total, len(items))
		}
		for _, item := range items {
			if item.Status != domain.OrderStatusNew {
				t.Fatalf("status=%s", item.Status)
			}
		}
	})

	t.Run("list: q по номеру/имени/телефону/email", func(t *testing.T) {
		items, total, err := repo.List(ctx, repository.OrderFilter{Query: "AAAAA2", Page: 1, PerPage: 20})
		if err != nil || total != 1 || items[0].CustomerName != "Пётр Сидоров" {
			t.Fatalf("q номер: total=%d err=%v", total, err)
		}
		items, total, err = repo.List(ctx, repository.OrderFilter{Query: "Иван Петров", Page: 1, PerPage: 20})
		if err != nil || total != 2 {
			t.Fatalf("q имя: total=%d err=%v", total, err)
		}
		items, total, err = repo.List(ctx, repository.OrderFilter{Query: "+375293333333", Page: 1, PerPage: 20})
		if err != nil || total != 1 {
			t.Fatalf("q телефон: total=%d err=%v", total, err)
		}
		_, total, err = repo.List(ctx, repository.OrderFilter{Query: "petr@example.com", Page: 1, PerPage: 20})
		if err != nil || total != 1 {
			t.Fatalf("q email: total=%d err=%v", total, err)
		}
	})

	t.Run("list: пагинация", func(t *testing.T) {
		items, total, err := repo.List(ctx, repository.OrderFilter{Page: 2, PerPage: 2})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if total != 3 || len(items) != 1 || items[0].Number != "GBR-20260914-AAAAA3" {
			t.Fatalf("total=%d items=%+v", total, items)
		}
	})

	t.Run("update status", func(t *testing.T) {
		var id int64
		if err := pool.QueryRow(ctx,
			`SELECT id FROM orders WHERE order_number = 'GBR-20260914-AAAAA1'`).Scan(&id); err != nil {
			t.Fatalf("select id: %v", err)
		}
		updatedAt, err := repo.UpdateStatus(ctx, id, domain.OrderStatusConfirmed)
		if err != nil {
			t.Fatalf("UpdateStatus: %v", err)
		}
		if updatedAt.IsZero() {
			t.Fatal("updated_at не заполнен")
		}
		var status string
		var cancelledFrom *string
		if err := pool.QueryRow(ctx, `SELECT status, cancelled_from FROM orders WHERE id = $1`, id).Scan(&status, &cancelledFrom); err != nil {
			t.Fatalf("select status: %v", err)
		}
		if status != "confirmed" {
			t.Fatalf("status=%s", status)
		}
		if cancelledFrom != nil {
			t.Fatalf("cancelled_from=%v, ожидается NULL при обычном переходе", *cancelledFrom)
		}

		if _, err := repo.UpdateStatus(ctx, 99999, domain.OrderStatusConfirmed); !errors.Is(err, repository.ErrOrderNotFound) {
			t.Fatalf("err=%v, ожидается ErrOrderNotFound", err)
		}
	})

	t.Run("cancelled_from: отмена заполняет, Restore очищает (D-040)", func(t *testing.T) {
		var id int64
		if err := pool.QueryRow(ctx,
			`SELECT id FROM orders WHERE order_number = 'GBR-20260914-AAAAA2'`).Scan(&id); err != nil {
			t.Fatalf("select id: %v", err)
		}

		if _, err := repo.UpdateStatus(ctx, id, domain.OrderStatusCancelled); err != nil {
			t.Fatalf("UpdateStatus(cancelled): %v", err)
		}
		var status string
		var cancelledFrom *string
		if err := pool.QueryRow(ctx, `SELECT status, cancelled_from FROM orders WHERE id = $1`, id).Scan(&status, &cancelledFrom); err != nil {
			t.Fatalf("select: %v", err)
		}
		if status != "cancelled" || cancelledFrom == nil || *cancelledFrom != "confirmed" {
			t.Fatalf("status=%s cancelled_from=%v, ожидается cancelled/confirmed", status, cancelledFrom)
		}

		order, err := NewOrderRepository(pool).GetByID(ctx, id)
		if err != nil || order == nil {
			t.Fatalf("GetByID: %v (nil=%v)", err, order == nil)
		}
		if order.Status != domain.OrderStatusCancelled || order.CancelledFrom == nil ||
			*order.CancelledFrom != domain.OrderStatusConfirmed {
			t.Fatalf("order=%+v", order)
		}

		updatedAt, err := repo.Restore(ctx, id, domain.OrderStatusConfirmed)
		if err != nil {
			t.Fatalf("Restore: %v", err)
		}
		if updatedAt.IsZero() {
			t.Fatal("updated_at не заполнен")
		}
		if err := pool.QueryRow(ctx, `SELECT status, cancelled_from FROM orders WHERE id = $1`, id).Scan(&status, &cancelledFrom); err != nil {
			t.Fatalf("select: %v", err)
		}
		if status != "confirmed" || cancelledFrom != nil {
			t.Fatalf("после Restore: status=%s cancelled_from=%v, ожидается confirmed/NULL", status, cancelledFrom)
		}

		// Повторный Restore не-отменённого заказа → ErrOrderNotFound (гонка/не cancelled).
		if _, err := repo.Restore(ctx, id, domain.OrderStatusConfirmed); !errors.Is(err, repository.ErrOrderNotFound) {
			t.Fatalf("err=%v, ожидается ErrOrderNotFound", err)
		}
	})

	t.Run("старый отменённый заказ без cancelled_from → NULL (восстановление в new)", func(t *testing.T) {
		var id int64
		if err := pool.QueryRow(ctx,
			`SELECT id FROM orders WHERE order_number = 'GBR-20260914-AAAAA3'`).Scan(&id); err != nil {
			t.Fatalf("select id: %v", err)
		}
		if _, err := pool.Exec(ctx, `UPDATE orders SET status = 'cancelled' WHERE id = $1`, id); err != nil {
			t.Fatalf("update: %v", err)
		}

		order, err := NewOrderRepository(pool).GetByID(ctx, id)
		if err != nil || order == nil {
			t.Fatalf("GetByID: %v (nil=%v)", err, order == nil)
		}
		if order.CancelledFrom != nil {
			t.Fatalf("cancelled_from=%v, ожидается NULL", *order.CancelledFrom)
		}
		target, ok := order.RestoreTarget(time.Now())
		if !ok || target != domain.OrderStatusNew {
			t.Fatalf("target=%q ok=%v, ожидается new/true", target, ok)
		}
		if _, err := repo.Restore(ctx, id, target); err != nil {
			t.Fatalf("Restore: %v", err)
		}
	})

	t.Run("окно 30 дней считается по updated_at", func(t *testing.T) {
		var id int64
		if err := pool.QueryRow(ctx,
			`SELECT id FROM orders WHERE order_number = 'GBR-20260914-AAAAA1'`).Scan(&id); err != nil {
			t.Fatalf("select id: %v", err)
		}
		if _, err := repo.UpdateStatus(ctx, id, domain.OrderStatusCancelled); err != nil {
			t.Fatalf("UpdateStatus(cancelled): %v", err)
		}
		// Триггер trg_orders_updated_at перезаписал бы updated_at — на время сдвига отключаем.
		if _, err := pool.Exec(ctx, `ALTER TABLE orders DISABLE TRIGGER trg_orders_updated_at`); err != nil {
			t.Fatalf("disable trigger: %v", err)
		}
		if _, err := pool.Exec(ctx,
			`UPDATE orders SET updated_at = now() - interval '31 days' WHERE id = $1`, id); err != nil {
			t.Fatalf("сдвиг updated_at: %v", err)
		}
		if _, err := pool.Exec(ctx, `ALTER TABLE orders ENABLE TRIGGER trg_orders_updated_at`); err != nil {
			t.Fatalf("enable trigger: %v", err)
		}

		order, err := NewOrderRepository(pool).GetByID(ctx, id)
		if err != nil || order == nil {
			t.Fatalf("GetByID: %v (nil=%v)", err, order == nil)
		}
		if _, ok := order.RestoreTarget(time.Now()); ok {
			t.Fatal("окно 30 дней истекло: восстановление должно быть недоступно")
		}
	})
}

// TestMigration000004CancelledFrom — миграция 000004 (D-040): после up колонка
// orders.cancelled_from есть (nullable, CHECK по значениям); down её убирает;
// повторный up снова добавляет (идемпотентность up/down).
func TestMigration000004CancelledFrom(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)

	columnInfo := func() (exists bool, nullable string, check string) {
		t.Helper()
		if err := pool.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_name = 'orders' AND column_name = 'cancelled_from'
			)
		`).Scan(&exists); err != nil {
			t.Fatalf("information_schema.columns: %v", err)
		}
		if !exists {
			return false, "", ""
		}
		if err := pool.QueryRow(ctx, `
			SELECT is_nullable FROM information_schema.columns
			WHERE table_name = 'orders' AND column_name = 'cancelled_from'
		`).Scan(&nullable); err != nil {
			t.Fatalf("is_nullable: %v", err)
		}
		if err := pool.QueryRow(ctx, `
			SELECT pg_get_constraintdef(oid) FROM pg_constraint
			WHERE conrelid = 'orders'::regclass AND contype = 'c'
			  AND pg_get_constraintdef(oid) LIKE '%cancelled_from%'
		`).Scan(&check); err != nil {
			t.Fatalf("CHECK constraint: %v", err)
		}
		return true, nullable, check
	}

	exists, nullable, check := columnInfo()
	if !exists {
		t.Fatal("после up (версия 4) колонки orders.cancelled_from быть не должно отсутствовать")
	}
	if nullable != "YES" {
		t.Fatalf("is_nullable=%q, ожидается YES (старые отменённые заказы)", nullable)
	}
	if check == "" {
		t.Fatal("CHECK по значениям cancelled_from не найден")
	}

	testhelper.MigrateTo(t, 3) // 000004 down
	if exists, _, _ := columnInfo(); exists {
		t.Fatal("down миграции 000004 обязан удалить колонку cancelled_from")
	}

	testhelper.MigrateTo(t, 4) // 000004 up
	if exists, _, _ := columnInfo(); !exists {
		t.Fatal("повторный up миграции 000004 обязан вернуть колонку cancelled_from")
	}

	// CHECK отклоняет недопустимое значение (completed/cancelled — не стадии отмены).
	testhelper.TruncateTables(ctx, t, pool, "orders")
	if _, err := pool.Exec(ctx, `
		INSERT INTO orders (order_number, customer_name, phone, email, address,
			delivery_lat, delivery_lon, distance_km, total_weight_kg,
			products_total_minor, delivery_total_minor, total_minor, status, cancelled_from)
		VALUES ('GBR-20260914-ZZZZZZ', 'Тест', '+375291234567', 'test@example.com', 'г. Минск, ул. Т, 1',
			54.1, 28.1, 1.0, 1.0, 100, 10, 110, 'cancelled', 'confirmed')
	`); err != nil {
		t.Fatalf("insert с cancelled_from='confirmed': %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO orders (order_number, customer_name, phone, email, address,
			delivery_lat, delivery_lon, distance_km, total_weight_kg,
			products_total_minor, delivery_total_minor, total_minor, status, cancelled_from)
		VALUES ('GBR-20260914-ZZZZZ1', 'Тест', '+375291234567', 'test@example.com', 'г. Минск, ул. Т, 1',
			54.1, 28.1, 1.0, 1.0, 100, 10, 110, 'cancelled', 'completed')
	`); err == nil {
		t.Fatal("CHECK обязан отклонить cancelled_from='completed' (D-040)")
	}
}
