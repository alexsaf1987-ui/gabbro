package usecase

import (
	"context"
	"fmt"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
)

// CartUsecase — серверная валидация и пересчёт корзины по данным БД (§12, §16, D-004).
// Запрос содержит только {product_id, area_m2} (API.md §5.4): ценовых/тарифных полей нет,
// поэтому подмена цены или тарифа клиентом структурно невозможна (§40).
// Цена позиции — с НДС по текущей ставке vat_rate_percent (D-039).
type CartUsecase struct {
	products repository.ProductRepository
	vat      VATRateProvider
}

// NewCartUsecase создаёт usecase пересчёта корзины.
func NewCartUsecase(products repository.ProductRepository, vat VATRateProvider) *CartUsecase {
	return &CartUsecase{products: products, vat: vat}
}

// Recalculate валидирует items, читает актуальные товары из БД и пересчитывает строки/итоги (§4).
// Несуществующий или неактивный товар → *domain.ValidationError (без раскрытия, какой именно).
func (uc *CartUsecase) Recalculate(ctx context.Context, items []domain.CartItemInput) (*domain.CartSummary, error) {
	if validationErr := domain.ValidateCartItems(items); validationErr != nil {
		return nil, validationErr
	}

	vatRate, err := uc.vat.VATRatePercent(ctx)
	if err != nil {
		return nil, fmt.Errorf("ставка НДС: %w", err)
	}

	ids := make([]int64, len(items))
	for i, item := range items {
		ids[i] = item.ProductID
	}
	products, err := uc.products.GetByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("пересчёт корзины: %w", err)
	}

	byID := make(map[int64]domain.Product, len(products))
	for _, product := range products {
		byID[product.ID] = product
	}

	lines := make([]domain.CartLine, 0, len(items))
	for _, item := range items {
		product, ok := byID[item.ProductID]
		if !ok || !product.IsActive {
			return nil, &domain.ValidationError{
				Fields: map[string]string{"items": "Один из товаров недоступен"},
			}
		}
		lines = append(lines, domain.CalcCartLine(item, product, vatRate))
	}

	summary := domain.SummarizeCart(lines)
	return &summary, nil
}
