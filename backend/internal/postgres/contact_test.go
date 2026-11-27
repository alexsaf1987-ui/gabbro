package postgres

import (
	"context"
	"strings"
	"testing"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/testhelper"
)

// TestContactRepositoryIntegration — создание сообщения обратной связи и админ-список
// (§5.8, §6.24) против реальной PostgreSQL (DATABASE.md §2.11).
func TestContactRepositoryIntegration(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)
	testhelper.TruncateTables(ctx, t, pool, "contact_messages")

	repo := NewContactRepository(pool)

	t.Run("Create: возвращает id/created_at, нормализованные значения", func(t *testing.T) {
		email := "buyer@example.by"
		msg := &domain.ContactMessage{Name: "Иван", Phone: "+375291234567", Email: &email, Message: "Хочу заказать плитку 80×80."}
		if err := repo.Create(ctx, msg); err != nil {
			t.Fatalf("create: %v", err)
		}
		if msg.ID == 0 || msg.CreatedAt.IsZero() {
			t.Fatalf("id/created_at не заполнены: %+v", msg)
		}
		var fromDB struct {
			Name    string
			Phone   string
			Email   *string
			Message string
		}
		err := pool.QueryRow(ctx, `SELECT name, phone, email, message FROM contact_messages WHERE id=$1`, msg.ID).
			Scan(&fromDB.Name, &fromDB.Phone, &fromDB.Email, &fromDB.Message)
		if err != nil {
			t.Fatalf("select: %v", err)
		}
		if fromDB.Name != "Иван" || fromDB.Phone != "+375291234567" || fromDB.Message != "Хочу заказать плитку 80×80." {
			t.Fatalf("строки расходятся: %+v", fromDB)
		}
		if fromDB.Email == nil || *fromDB.Email != "buyer@example.by" {
			t.Fatalf("email: %v", fromDB.Email)
		}
	})

	t.Run("CHECK-ограничения БД §2.11: phone/message/name", func(t *testing.T) {
		for name, bad := range map[string]*domain.ContactMessage{
			"короткий телефон":   {Name: "Иван", Phone: "123456", Message: strings.Repeat("а", 10)},
			"короткое сообщение": {Name: "Иван", Phone: "+375291234567", Message: "короткое"},
			"длинное имя":        {Name: strings.Repeat("и", 101), Phone: "+375291234567", Message: strings.Repeat("а", 10)},
			"email без @ в начале": {Name: "Иван", Phone: "+375291234567", Message: strings.Repeat("а", 10),
				Email: strPtr("@example.by")},
		} {
			if err := repo.Create(ctx, bad); err == nil {
				t.Errorf("%s: CHECK должен отклонить %+v", name, bad)
			}
		}
	})

	t.Run("List: DESC + пагинация + total", func(t *testing.T) {
		var firstID int64
		_ = pool.QueryRow(ctx, `SELECT id FROM contact_messages ORDER BY id LIMIT 1`).Scan(&firstID)
		for i := 0; i < 3; i++ {
			msg := &domain.ContactMessage{Name: "Пётр", Phone: "+375291111111", Message: strings.Repeat("сообщение ", 2)}
			if err := repo.Create(ctx, msg); err != nil {
				t.Fatalf("create %d: %v", i, err)
			}
		}
		items, total, err := repo.List(ctx, 1, 2)
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if total != 4 {
			t.Fatalf("total=%d, ждали 4", total)
		}
		if len(items) != 2 {
			t.Fatalf("len(items)=%d", len(items))
		}
		if items[0].CreatedAt.Before(items[1].CreatedAt) {
			t.Fatalf("порядок не DESC: %v → %v", items[0].CreatedAt, items[1].CreatedAt)
		}
		// id у последнего созданного больше, чем у первого (все created_at — NOW()).
		if items[0].ID < firstID {
			t.Fatalf("ожидали свежие первыми: got %d (first=%d)", items[0].ID, firstID)
		}
		if items[1].Email != nil {
			t.Fatalf("email должен быть nil: %v", items[1].Email)
		}
	})
}
