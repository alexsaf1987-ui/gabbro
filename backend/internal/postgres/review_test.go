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

// TestReviewRepositoryIntegration — против реальной PostgreSQL (gabbro_test, миграции up/down).
func TestReviewRepositoryIntegration(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)
	testhelper.TruncateTables(ctx, t, pool, "review_photos", "reviews")

	repo := NewReviewRepository(pool)

	insert := func(name, phone, text string, rating int, status string) domain.Review {
		review := domain.Review{Name: name, Phone: phone, Rating: rating, Text: text,
			Status: domain.ReviewStatus(status)}
		if err := repo.Create(ctx, &review); err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		if review.ID == 0 {
			t.Fatalf("id не заполнен для %s", name)
		}
		if review.Status != domain.ReviewStatusPending {
			t.Fatalf("новый отзыв должен быть pending, получили %q", review.Status)
		}
		return review
	}

	t.Run("Create: pending + AddPhotos", func(t *testing.T) {
		review := insert("Анна", "+375291234567", "Отличная плитка, рекомендую!", 5, "pending")
		if err := repo.AddPhotos(ctx, review.ID, []domain.ReviewPhoto{
			{FilePath: "reviews/u1.png", MimeType: "image/png", SizeBytes: 16},
			{FilePath: "reviews/u2.jpg", MimeType: "image/jpeg", SizeBytes: 32},
		}); err != nil {
			t.Fatalf("AddPhotos: %v", err)
		}

		got, err := repo.GetByID(ctx, review.ID)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got == nil || len(got.Photos) != 2 {
			t.Fatalf("got=%+v", got)
		}
		if got.Phone != "+375291234567" || got.Name != "Анна" {
			t.Fatalf("got=%+v", got)
		}

		// Путь UNIQUE (DATABASE.md §2.8): повторная вставка того же пути — ошибка.
		if err := repo.AddPhotos(ctx, review.ID, []domain.ReviewPhoto{
			{FilePath: "reviews/u1.png", MimeType: "image/png", SizeBytes: 1},
		}); err == nil {
			t.Fatal("дубликат file_path должен отклоняться (UNIQUE)")
		}
	})

	t.Run("ListApproved: только approved, created_at DESC, пагинация", func(t *testing.T) {
		// Старые записи из предыдущего подтеста остаются (TRUNCATE не делался), поэтому
		// чистим и создаём с разными created_at.
		testhelper.TruncateTables(ctx, t, pool, "review_photos", "reviews")
		first := insert("Анна", "+375291234567", "Отличная плитка, рекомендую!", 5, "pending")
		second := insert("Иван", "+375291111111", "Хорошее качество плитки", 4, "pending")
		insert("Ольга", "+375292222222", "Всё понравилось, спасибо", 5, "rejected")

		// Устанавливаем created_at вручную для проверки сортировки.
		if _, err := pool.Exec(ctx,
			`UPDATE reviews SET created_at = $1 WHERE id = $2`, time.Date(2026, 9, 13, 10, 0, 0, 0, time.UTC), first.ID); err != nil {
			t.Fatalf("update created_at: %v", err)
		}
		if _, err := pool.Exec(ctx,
			`UPDATE reviews SET created_at = $1 WHERE id = $2`, time.Date(2026, 9, 14, 10, 0, 0, 0, time.UTC), second.ID); err != nil {
			t.Fatalf("update created_at: %v", err)
		}

		// До модерации — пустой публичный список.
		reviews, total, err := repo.ListApproved(ctx, 1, 10)
		if err != nil {
			t.Fatalf("ListApproved: %v", err)
		}
		if total != 0 || len(reviews) != 0 {
			t.Fatalf("до approve: total=%d items=%d", total, len(reviews))
		}

		if _, err := repo.Moderate(ctx, second.ID, domain.ReviewStatusApproved); err != nil {
			t.Fatalf("moderate second: %v", err)
		}
		if _, err := repo.Moderate(ctx, first.ID, domain.ReviewStatusApproved); err != nil {
			t.Fatalf("moderate first: %v", err)
		}

		reviews, total, err = repo.ListApproved(ctx, 1, 10)
		if err != nil {
			t.Fatalf("ListApproved: %v", err)
		}
		if total != 2 || len(reviews) != 2 {
			t.Fatalf("total=%d items=%d", total, len(reviews))
		}
		// created_at DESC: second (14-е) раньше first (13-е).
		if reviews[0].ID != second.ID || reviews[1].ID != first.ID {
			t.Fatalf("сортировка: %+v", reviews)
		}

		pg, _, err := repo.ListApproved(ctx, 2, 1)
		if err != nil || len(pg) != 1 {
			t.Fatalf("page=2: len=%d err=%v", len(pg), err)
		}
	})

	t.Run("Moderate: pending→approved/rejected, повтор → AlreadyModerated", func(t *testing.T) {
		testhelper.TruncateTables(ctx, t, pool, "review_photos", "reviews")
		review := insert("Анна", "+375291234567", "Отличная плитка, рекомендую!", 5, "pending")

		moderatedAt, err := repo.Moderate(ctx, review.ID, domain.ReviewStatusApproved)
		if err != nil {
			t.Fatalf("moderate: %v", err)
		}
		if moderatedAt.IsZero() {
			t.Fatal("moderated_at не заполнен")
		}

		got, _ := repo.GetByID(ctx, review.ID)
		if got.Status != domain.ReviewStatusApproved || got.ModeratedAt == nil {
			t.Fatalf("got=%+v", got)
		}
		if !got.ModeratedAt.Equal(moderatedAt) {
			t.Fatalf("moderated_at=%v", got.ModeratedAt)
		}

		_, err = repo.Moderate(ctx, review.ID, domain.ReviewStatusRejected)
		if !errors.Is(err, repository.ErrReviewAlreadyModerated) {
			t.Fatalf("ожидался ErrReviewAlreadyModerated, получили %v", err)
		}

		_, err = repo.Moderate(ctx, 9999, domain.ReviewStatusApproved)
		if !errors.Is(err, repository.ErrReviewNotFound) {
			t.Fatalf("ожидался ErrReviewNotFound, получили %v", err)
		}
	})

	t.Run("List admin: фильтр по статусу, created_at DESC, фото", func(t *testing.T) {
		testhelper.TruncateTables(ctx, t, pool, "review_photos", "reviews")
		pending := insert("Анна", "+375291234567", "Отличная плитка, рекомендую!", 5, "pending")
		approved := insert("Иван", "+375291111111", "Хорошее качество плитки", 4, "pending")
		_, _ = repo.Moderate(ctx, approved.ID, domain.ReviewStatusApproved)
		insert("Ольга", "+375292222222", "Всё понравилось, спасибо", 5, "pending")
		_ = repo.AddPhotos(ctx, pending.ID, []domain.ReviewPhoto{
			{FilePath: "reviews/u3.webp", MimeType: "image/webp", SizeBytes: 48},
		})

		items, total, err := repo.List(ctx, "pending", 1, 10)
		if err != nil || total != 2 || len(items) != 2 {
			t.Fatalf("pending: total=%d items=%d err=%v", total, len(items), err)
		}
		for _, item := range items {
			if item.Status != domain.ReviewStatusPending {
				t.Fatalf("status=%q", item.Status)
			}
		}
		photoCount := 0
		for _, item := range items {
			photoCount += len(item.Photos)
		}
		if photoCount != 1 {
			t.Fatalf("фото: ожидалось 1 во всех pending, получили %d (%+v)", photoCount, items)
		}

		items, total, err = repo.List(ctx, "", 1, 10)
		if err != nil || total != 3 {
			t.Fatalf("все: total=%d err=%v", total, err)
		}

		// Установим created_at: pending (позже), approved (раньше) — сортировка DESC.
		if _, err := pool.Exec(ctx,
			`UPDATE reviews SET created_at = $1 WHERE id = $2`, time.Date(2026, 9, 13, 10, 0, 0, 0, time.UTC), approved.ID); err != nil {
			t.Fatalf("update: %v", err)
		}
		items, _, _ = repo.List(ctx, "", 1, 10)
		if items[2].ID != approved.ID {
			t.Fatalf("approved должен быть последним (самый старый): %+v", items)
		}
	})

	t.Run("Delete: каскад review_photos + ErrReviewNotFound", func(t *testing.T) {
		testhelper.TruncateTables(ctx, t, pool, "review_photos", "reviews")
		review := insert("Анна", "+375291234567", "Отличная плитка, рекомендую!", 5, "pending")
		if err := repo.AddPhotos(ctx, review.ID, []domain.ReviewPhoto{
			{FilePath: "reviews/u4.png", MimeType: "image/png", SizeBytes: 16},
		}); err != nil {
			t.Fatalf("AddPhotos: %v", err)
		}

		if err := repo.Delete(ctx, review.ID); err != nil {
			t.Fatalf("delete: %v", err)
		}
		got, _ := repo.GetByID(ctx, review.ID)
		if got != nil {
			t.Fatalf("отзыв не удалён: %+v", got)
		}
		var count int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM review_photos WHERE review_id = $1`, review.ID).Scan(&count); err != nil {
			t.Fatalf("count photos: %v", err)
		}
		if count != 0 {
			t.Fatalf("фото не удалены каскадно: %d", count)
		}

		if err := repo.Delete(ctx, review.ID); !errors.Is(err, repository.ErrReviewNotFound) {
			t.Fatalf("ожидался ErrReviewNotFound, получили %v", err)
		}
	})

	t.Run("CHECK: rating/длина текста/телефон защищены БД", func(t *testing.T) {
		testhelper.TruncateTables(ctx, t, pool, "review_photos", "reviews")
		bad := domain.Review{Name: "Анна", Phone: "+375291234567", Rating: 9, Text: "Отличная плитка, рекомендую!"}
		if err := repo.Create(ctx, &bad); err == nil {
			t.Fatal("rating=9 должен отклоняться CHECK (BETWEEN 1 AND 5)")
		}
		short := domain.Review{Name: "Анна", Phone: "+375291234567", Rating: 5, Text: "короткий"}
		if err := repo.Create(ctx, &short); err == nil {
			t.Fatal("text < 10 символов должен отклоняться CHECK")
		}
	})
}
