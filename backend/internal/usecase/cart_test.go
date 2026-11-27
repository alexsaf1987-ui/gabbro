package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gabbro/backend/internal/domain"
)

// fakeProductRepository — управляемая «БД» товаров для unit-тестов usecase.
type fakeProductRepository struct {
	products map[int64]domain.Product
	err      error
	calls    int
}

func (f *fakeProductRepository) ListActive(context.Context) ([]domain.Product, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	out := make([]domain.Product, 0, len(f.products))
	for _, product := range f.products {
		if product.IsActive {
			out = append(out, product)
		}
	}
	return out, nil
}

func (f *fakeProductRepository) GetByID(_ context.Context, id int64) (*domain.Product, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	product, ok := f.products[id]
	if !ok {
		return nil, nil
	}
	return &product, nil
}

func (f *fakeProductRepository) GetByIDs(_ context.Context, ids []int64) ([]domain.Product, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	out := make([]domain.Product, 0, len(ids))
	for _, id := range ids {
		if product, ok := f.products[id]; ok {
			out = append(out, product)
		}
	}
	return out, nil
}

func seedProduct() domain.Product {
	return domain.Product{
		ID:            1,
		Name:          "Плитка габбро-диабаз 80×80×50 мм",
		SizeMM:        "80x80x50",
		PcsPerM2:      121,
		WeightPerM2:   123,
		PriceBYNMinor: 220000,
		IsActive:      true,
	}
}

// fakeVATRateProvider — управляемая ставка НДС (D-039): смена rate между вызовами
// эмулирует правку настройки vat_rate_percent в админке.
type fakeVATRateProvider struct {
	rate  int64
	err   error
	calls int
}

func (f *fakeVATRateProvider) VATRatePercent(context.Context) (int64, error) {
	f.calls++
	if f.err != nil {
		return 0, f.err
	}
	return f.rate, nil
}

// seedVAT — провайдер со ставкой из seed (D-039: 10 %).
func seedVAT() *fakeVATRateProvider { return &fakeVATRateProvider{rate: 10} }

func TestCartRecalculateUsesDatabasePrice(t *testing.T) {
	ctx := context.Background()
	repo := &fakeProductRepository{products: map[int64]domain.Product{1: seedProduct()}}
	uc := NewCartUsecase(repo, seedVAT())

	summary, err := uc.Recalculate(ctx, []domain.CartItemInput{{ProductID: 1, AreaM2: 12.5}})
	if err != nil {
		t.Fatalf("первый пересчёт: %v", err)
	}
	if summary.ProductsTotalMinor != 3025000 {
		t.Fatalf("итог=%d, ожидается 3025000 (цена с НДС 10 %%)", summary.ProductsTotalMinor)
	}

	// «БД» изменилась (админ поменял цену) — повторный пересчёт обязан взять новую цену (§16, §40).
	product := repo.products[1]
	product.PriceBYNMinor = 100000
	repo.products[1] = product

	summary, err = uc.Recalculate(ctx, []domain.CartItemInput{{ProductID: 1, AreaM2: 12.5}})
	if err != nil {
		t.Fatalf("второй пересчёт: %v", err)
	}
	if summary.ProductsTotalMinor != 1375000 {
		t.Fatalf("итог=%d, ожидается 1375000 (110000 × 12.5 из БД)", summary.ProductsTotalMinor)
	}
}

// TestCartRecalculateVATRateChange — ставка берётся из провайдера при каждом пересчёте:
// 10 % → 242000/3025000, после смены на 20 % → 264000/3300000 (D-039).
func TestCartRecalculateVATRateChange(t *testing.T) {
	ctx := context.Background()
	repo := &fakeProductRepository{products: map[int64]domain.Product{1: seedProduct()}}
	vat := seedVAT()
	uc := NewCartUsecase(repo, vat)

	summary, err := uc.Recalculate(ctx, []domain.CartItemInput{{ProductID: 1, AreaM2: 12.5}})
	if err != nil {
		t.Fatalf("Recalculate (10 %%): %v", err)
	}
	if summary.Lines[0].UnitPriceMinor != 242000 || summary.ProductsTotalMinor != 3025000 {
		t.Fatalf("ставка 10 %%: unit=%d total=%d", summary.Lines[0].UnitPriceMinor, summary.ProductsTotalMinor)
	}

	vat.rate = 20
	summary, err = uc.Recalculate(ctx, []domain.CartItemInput{{ProductID: 1, AreaM2: 12.5}})
	if err != nil {
		t.Fatalf("Recalculate (20 %%): %v", err)
	}
	if summary.Lines[0].UnitPriceMinor != 264000 || summary.ProductsTotalMinor != 3300000 {
		t.Fatalf("ставка 20 %%: unit=%d total=%d (ожидается 264000/3300000)",
			summary.Lines[0].UnitPriceMinor, summary.ProductsTotalMinor)
	}
}

func TestCartRecalculateRejectsInactiveAndMissing(t *testing.T) {
	ctx := context.Background()
	inactive := seedProduct()
	inactive.IsActive = false
	repo := &fakeProductRepository{products: map[int64]domain.Product{2: inactive}}
	uc := NewCartUsecase(repo, seedVAT())

	for _, productID := range []int64{2, 999} {
		_, err := uc.Recalculate(ctx, []domain.CartItemInput{{ProductID: productID, AreaM2: 1}})
		var validationErr *domain.ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("товар %d: ожидался *domain.ValidationError, получено %v", productID, err)
		}
		message := validationErr.Fields["items"]
		if !strings.Contains(message, "недоступен") {
			t.Fatalf("товар %d: сообщение %q не сообщает о недоступности", productID, message)
		}
		if strings.Contains(message, "999") || strings.Contains(message, "2") {
			t.Fatalf("товар %d: сообщение раскрывает идентификатор: %q", productID, message)
		}
	}
}

func TestCartRecalculateValidatesBeforeRepository(t *testing.T) {
	ctx := context.Background()
	repo := &fakeProductRepository{products: map[int64]domain.Product{1: seedProduct()}}
	vat := seedVAT()
	uc := NewCartUsecase(repo, vat)

	cases := [][]domain.CartItemInput{
		nil,
		{{ProductID: 1, AreaM2: 0}},
		{{ProductID: 0, AreaM2: 1}},
		{{ProductID: 1, AreaM2: 1}, {ProductID: 1, AreaM2: 2}},
	}
	for _, items := range cases {
		if _, err := uc.Recalculate(ctx, items); err == nil {
			t.Fatalf("items=%v: ожидалась ошибка валидации", items)
		}
	}
	if repo.calls != 0 || vat.calls != 0 {
		t.Fatalf("репозиторий/провайдер вызваны %d/%d раз — валидация должна отсекать до БД", repo.calls, vat.calls)
	}
}

func TestCartRecalculateRepositoryError(t *testing.T) {
	ctx := context.Background()
	repo := &fakeProductRepository{products: map[int64]domain.Product{}, err: errors.New("db down")}
	uc := NewCartUsecase(repo, seedVAT())

	_, err := uc.Recalculate(ctx, []domain.CartItemInput{{ProductID: 1, AreaM2: 1}})
	if err == nil {
		t.Fatal("ожидалась ошибка репозитория")
	}
	var validationErr *domain.ValidationError
	if errors.As(err, &validationErr) {
		t.Fatal("ошибка БД не должна маскироваться под ошибку валидации")
	}
	if !strings.Contains(err.Error(), "db down") {
		t.Fatalf("ошибка потеряла причину: %v", err)
	}
}

// TestCartRecalculateVATProviderError — без валидных настроек расчёт невозможен (500).
func TestCartRecalculateVATProviderError(t *testing.T) {
	ctx := context.Background()
	repo := &fakeProductRepository{products: map[int64]domain.Product{1: seedProduct()}}
	uc := NewCartUsecase(repo, &fakeVATRateProvider{err: errors.New("settings down")})

	_, err := uc.Recalculate(ctx, []domain.CartItemInput{{ProductID: 1, AreaM2: 1}})
	if err == nil {
		t.Fatal("ожидалась ошибка провайдера ставки")
	}
	var validationErr *domain.ValidationError
	if errors.As(err, &validationErr) {
		t.Fatal("ошибка настроек не должна маскироваться под ошибку валидации")
	}
	if repo.calls != 0 {
		t.Fatal("при ошибке настроек товары читать не нужно")
	}
}

func TestCartRecalculateTotals(t *testing.T) {
	ctx := context.Background()
	second := domain.Product{
		ID:            2,
		Name:          "Плитка габбро-диабаз 100×100×100 мм",
		SizeMM:        "100x100x100",
		PcsPerM2:      81,
		WeightPerM2:   259,
		PriceBYNMinor: 260000,
		IsActive:      true,
	}
	repo := &fakeProductRepository{products: map[int64]domain.Product{1: seedProduct(), 2: second}}
	uc := NewCartUsecase(repo, seedVAT())

	summary, err := uc.Recalculate(ctx, []domain.CartItemInput{
		{ProductID: 1, AreaM2: 12.5},
		{ProductID: 2, AreaM2: 10},
	})
	if err != nil {
		t.Fatalf("Recalculate: %v", err)
	}
	// С НДС 10 %: 3025000 + 2860000.
	if summary.ProductsTotalMinor != 5885000 {
		t.Fatalf("products_total=%d, ожидается 5885000", summary.ProductsTotalMinor)
	}
	if summary.TotalWeightKg != 4127.5 {
		t.Fatalf("total_weight=%v, ожидается 4127.5", summary.TotalWeightKg)
	}
	if summary.TotalAreaM2 != 22.5 {
		t.Fatalf("total_area=%v, ожидается 22.5", summary.TotalAreaM2)
	}
	if len(summary.Lines) != 2 || summary.Lines[1].Quantity != 810 {
		t.Fatalf("строки/количество пересчитаны неверно: %+v", summary.Lines)
	}
}
