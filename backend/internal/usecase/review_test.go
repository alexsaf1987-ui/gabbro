package usecase

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform/filestore"
	"gabbro/backend/internal/repository"
)

// fakeReviewRepo — in-memory реализация ReviewRepository + AdminReviewRepository.
type fakeReviewRepo struct {
	reviews    []domain.Review
	nextID     int64
	photos     map[int64][]domain.ReviewPhoto // reviewID → фото
	failCreate bool
}

func newFakeReviewRepo() *fakeReviewRepo {
	return &fakeReviewRepo{nextID: 1, photos: map[int64][]domain.ReviewPhoto{}}
}

func (f *fakeReviewRepo) add(review domain.Review) domain.Review {
	if review.Status == "" {
		review.Status = domain.ReviewStatusPending // §19: новый отзыв всегда pending
	}
	review.ID = f.nextID
	f.nextID++
	now := time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC)
	review.CreatedAt = now
	review.UpdatedAt = now
	f.reviews = append(f.reviews, review)
	return review
}

func (f *fakeReviewRepo) find(id int64) *domain.Review {
	for i := range f.reviews {
		if f.reviews[i].ID == id {
			rev := f.reviews[i]
			rev.Photos = f.photos[id]
			return &rev
		}
	}
	return nil
}

func (f *fakeReviewRepo) ListApproved(_ context.Context, page, perPage int) ([]domain.Review, int, error) {
	var out []domain.Review
	for _, r := range f.reviews {
		if r.Status == domain.ReviewStatusApproved {
			copy := r
			copy.Photos = f.photos[r.ID]
			out = append(out, copy)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	total := len(out)
	start := (page - 1) * perPage
	if start > total {
		start = total
	}
	end := start + perPage
	if end > total {
		end = total
	}
	return out[start:end], total, nil
}

func (f *fakeReviewRepo) Create(_ context.Context, review *domain.Review) error {
	if f.failCreate {
		return fmt.Errorf("db error")
	}
	*review = f.add(*review)
	return nil
}

func (f *fakeReviewRepo) AddPhotos(_ context.Context, reviewID int64, photos []domain.ReviewPhoto) error {
	for i := range photos {
		photos[i].ID = int64(len(f.photos[reviewID]) + 1)
	}
	f.photos[reviewID] = append(f.photos[reviewID], photos...)
	return nil
}

func (f *fakeReviewRepo) GetByID(_ context.Context, id int64) (*domain.Review, error) {
	rev := f.find(id)
	if rev == nil {
		return nil, nil
	}
	return rev, nil
}

func (f *fakeReviewRepo) List(_ context.Context, status string, page, perPage int) ([]domain.Review, int, error) {
	var out []domain.Review
	for _, r := range f.reviews {
		if status == "" || string(r.Status) == status {
			copy := r
			copy.Photos = f.photos[r.ID]
			out = append(out, copy)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	total := len(out)
	start := (page - 1) * perPage
	if start > total {
		start = total
	}
	end := start + perPage
	if end > total {
		end = total
	}
	return out[start:end], total, nil
}

func (f *fakeReviewRepo) Moderate(_ context.Context, id int64, status domain.ReviewStatus) (time.Time, error) {
	for i := range f.reviews {
		if f.reviews[i].ID == id {
			if f.reviews[i].Status != domain.ReviewStatusPending {
				return time.Time{}, repository.ErrReviewAlreadyModerated
			}
			f.reviews[i].Status = status
			moderated := time.Date(2026, 9, 14, 13, 0, 0, 0, time.UTC)
			f.reviews[i].ModeratedAt = &moderated
			return moderated, nil
		}
	}
	return time.Time{}, repository.ErrReviewNotFound
}

func (f *fakeReviewRepo) Delete(_ context.Context, id int64) error {
	for i := range f.reviews {
		if f.reviews[i].ID == id {
			f.reviews = append(f.reviews[:i], f.reviews[i+1:]...)
			delete(f.photos, id)
			return nil
		}
	}
	return repository.ErrReviewNotFound
}

var (
	pngBytes = []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52}
	shBytes  = []byte("#!/bin/sh\necho pwned")
)

func TestReviewUsecaseCreate(t *testing.T) {
	t.Run("валидный отзыв → pending, фото привязаны", func(t *testing.T) {
		repo := newFakeReviewRepo()
		store := filestore.New(t.TempDir())
		uc := NewReviewUsecase(repo, store)

		review, err := uc.Create(context.Background(), domain.ReviewInput{
			Name: " Анна ", Phone: "+375 (29) 123-45-67", Rating: 5, Text: "Отличная плитка, рекомендую!",
		}, [][]byte{pngBytes})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		if review.ID == 0 || review.Status != domain.ReviewStatusPending {
			t.Fatalf("review=%+v", review)
		}
		if review.Name != "Анна" || review.Phone != "+375291234567" {
			t.Fatalf("normalized review=%+v", review)
		}
		if len(repo.photos[review.ID]) != 1 {
			t.Fatalf("фото не сохранены: %d", len(repo.photos[review.ID]))
		}
	})

	t.Run("невалидные поля → ValidationError без создания", func(t *testing.T) {
		repo := newFakeReviewRepo()
		uc := NewReviewUsecase(repo, filestore.New(t.TempDir()))
		_, err := uc.Create(context.Background(), domain.ReviewInput{
			Name: "А", Phone: "abc", Rating: 0, Text: "короткий",
		}, nil)
		if err == nil {
			t.Fatal("ожидалась ошибка валидации")
		}
		if _, ok := err.(*domain.ValidationError); !ok {
			t.Fatalf("не ValidationError: %T", err)
		}
		if len(repo.reviews) != 0 {
			t.Fatal("отзыв не должен создаваться при невалидных полях")
		}
	})

	t.Run("не-изображение → ErrUnsupportedReviewPhoto", func(t *testing.T) {
		repo := newFakeReviewRepo()
		uc := NewReviewUsecase(repo, filestore.New(t.TempDir()))
		_, err := uc.Create(context.Background(), domain.ReviewInput{
			Name: "Анна", Phone: "+375291234567", Rating: 5, Text: "Отличная плитка, рекомендую!",
		}, [][]byte{shBytes})
		if err != ErrUnsupportedReviewPhoto {
			t.Fatalf("ожидался ErrUnsupportedReviewPhoto, получили %v", err)
		}
		if len(repo.reviews) != 0 {
			t.Fatal("отзыв не должен создаваться с вредным файлом")
		}
	})

	t.Run("более 5 фото → ValidationError", func(t *testing.T) {
		repo := newFakeReviewRepo()
		uc := NewReviewUsecase(repo, filestore.New(t.TempDir()))
		photos := make([][]byte, 6)
		for i := range photos {
			photos[i] = pngBytes
		}
		_, err := uc.Create(context.Background(), domain.ReviewInput{
			Name: "Анна", Phone: "+375291234567", Rating: 5, Text: "Отличная плитка, рекомендую!",
		}, photos)
		if err == nil {
			t.Fatal("ожидалась ошибка: больше 5 фото")
		}
	})

	t.Run("ошибка БД при создании → файлы удалены (без сирот)", func(t *testing.T) {
		repo := newFakeReviewRepo()
		repo.failCreate = true
		dir := t.TempDir()
		store := filestore.New(dir)
		uc := NewReviewUsecase(repo, store)

		_, err := uc.Create(context.Background(), domain.ReviewInput{
			Name: "Анна", Phone: "+375291234567", Rating: 5, Text: "Отличная плитка, рекомендую!",
		}, [][]byte{pngBytes})
		if err == nil {
			t.Fatal("ожидалась ошибка БД")
		}
		// Сиротских файлов не должно остаться (каталог reviews/ может быть пустым после clean).
		reviewsDir := filepath.Join(dir, "reviews")
		entries, listErr := os.ReadDir(reviewsDir)
		if listErr != nil {
			t.Fatalf("readdir: %v", listErr)
		}
		if len(entries) != 0 {
			t.Fatalf("остались файлы: %v", entries)
		}
	})
}

func TestReviewUsecaseListApproved(t *testing.T) {
	repo := newFakeReviewRepo()
	uc := NewReviewUsecase(repo, filestore.New(t.TempDir()))
	repo.add(domain.Review{Name: "Анна", Rating: 5, Status: domain.ReviewStatusApproved, CreatedAt: time.Date(2026, 9, 14, 12, 0, 0, 0, time.UTC)})
	repo.add(domain.Review{Name: "Иван", Rating: 4, Status: domain.ReviewStatusPending, CreatedAt: time.Date(2026, 9, 14, 11, 0, 0, 0, time.UTC)})
	repo.add(domain.Review{Name: "Ольга", Rating: 5, Status: domain.ReviewStatusApproved, CreatedAt: time.Date(2026, 9, 14, 10, 0, 0, 0, time.UTC)})

	reviews, total, err := uc.ListApproved(context.Background(), 1, 20)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 2 || len(reviews) != 2 {
		t.Fatalf("total=%d len=%d", total, len(reviews))
	}
	if reviews[0].Name != "Анна" || reviews[1].Name != "Ольга" {
		t.Fatalf("сортировка created_at DESC нарушена: %+v", reviews)
	}
}

func TestAdminReviewUsecase(t *testing.T) {
	repo := newFakeReviewRepo()
	dir := t.TempDir()
	uc := NewAdminReviewUsecase(repo, filestore.New(dir))

	created := repo.add(domain.Review{Name: "Анна", Phone: "+375291234567", Rating: 5,
		Text: "Отличная плитка, рекомендую!", Status: domain.ReviewStatusPending})
	repo.photos[created.ID] = []domain.ReviewPhoto{{ID: 1, FilePath: "reviews/abc.png", MimeType: "image/png", SizeBytes: 16}}

	t.Run("List: статус-фильтр и валидация", func(t *testing.T) {
		reviews, total, err := uc.List(context.Background(), "", 1, 20)
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if total != 1 || reviews[0].Status != domain.ReviewStatusPending {
			t.Fatalf("list=%+v", reviews)
		}
		reviews, total, err = uc.List(context.Background(), "approved", 1, 20)
		if err != nil || total != 0 {
			t.Fatalf("approved: total=%d err=%v", total, err)
		}
		reviews, total, err = uc.List(context.Background(), "all", 1, 20)
		if err != nil || total != 1 {
			t.Fatalf("all: total=%d err=%v", total, err)
		}
		_, _, err = uc.List(context.Background(), "moderated", 1, 20)
		if _, ok := err.(*domain.ValidationError); !ok {
			t.Fatalf("неизвестный статус: ожидался ValidationError, получили %v", err)
		}
	})

	t.Run("Moderate: approve из pending → approved", func(t *testing.T) {
		review, err := uc.Moderate(context.Background(), created.ID, "approve")
		if err != nil {
			t.Fatalf("approve: %v", err)
		}
		if review.Status != domain.ReviewStatusApproved || review.ModeratedAt == nil {
			t.Fatalf("review=%+v", review)
		}
	})

	t.Run("Moderate: повторно → ErrReviewAlreadyModerated", func(t *testing.T) {
		_, err := uc.Moderate(context.Background(), created.ID, "reject")
		if err != repository.ErrReviewAlreadyModerated {
			t.Fatalf("ожидался ErrReviewAlreadyModerated, получили %v", err)
		}
	})

	t.Run("Moderate: невалидное действие → ValidationError", func(t *testing.T) {
		_, err := uc.Moderate(context.Background(), created.ID, "publish")
		if _, ok := err.(*domain.ValidationError); !ok {
			t.Fatalf("ожидался ValidationError, получили %v", err)
		}
	})

	t.Run("Moderate: отсутствует → ErrReviewNotFound", func(t *testing.T) {
		_, err := uc.Moderate(context.Background(), 999, "approve")
		if err != repository.ErrReviewNotFound {
			t.Fatalf("ожидался ErrReviewNotFound, получили %v", err)
		}
	})

	t.Run("Delete: удаляет отзыв и файл фото", func(t *testing.T) {
		// Создаём реальный файл в каталоге загрузок (как после успешного Save).
		photoRel := "reviews/abc.png"
		photoFull := filepath.Join(dir, filepath.FromSlash(photoRel))
		if err := os.MkdirAll(filepath.Dir(photoFull), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(photoFull, []byte("png"), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}

		if err := verifyFileExists(t, dir, photoRel); err != nil {
			t.Fatalf("фото должно существовать до удаления: %v", err)
		}
		if err := uc.Delete(context.Background(), created.ID); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if err := verifyFileExists(t, dir, photoRel); err == nil {
			t.Fatal("файл должен быть удалён (best-effort)")
		}
		if repo.find(created.ID) != nil {
			t.Fatal("отзыв должен быть удалён")
		}
	})

	t.Run("Delete: отсутствует → ErrReviewNotFound", func(t *testing.T) {
		if err := uc.Delete(context.Background(), 999); err != repository.ErrReviewNotFound {
			t.Fatalf("ожидался ErrReviewNotFound, получили %v", err)
		}
	})
}

func verifyFileExists(t *testing.T, dir, rel string) error {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(rel))
	_, err := os.Stat(full)
	return err
}
