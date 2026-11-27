// Package usecase содержит application services (сценарии).
package usecase

import (
	"context"
	"fmt"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
)

// ProductUsecase — сценарии работы с каталогом. Публичные товары отдаются с ценой
// покупателя: price_byn_vat_minor вычисляется по текущей ставке vat_rate_percent (D-039).
type ProductUsecase struct {
	repo repository.ProductRepository
	vat  VATRateProvider
}

// NewProductUsecase создаёт usecase товаров.
func NewProductUsecase(repo repository.ProductRepository, vat VATRateProvider) *ProductUsecase {
	return &ProductUsecase{repo: repo, vat: vat}
}

// ListActive возвращает активные товары для публичного каталога (с вычисленной ценой с НДС).
func (uc *ProductUsecase) ListActive(ctx context.Context) ([]domain.Product, error) {
	products, err := uc.repo.ListActive(ctx)
	if err != nil {
		return nil, err
	}
	rate, err := uc.vat.VATRatePercent(ctx)
	if err != nil {
		return nil, fmt.Errorf("ставка НДС: %w", err)
	}
	for i := range products {
		products[i] = products[i].WithVATRate(rate)
	}
	return products, nil
}

// GetPublic возвращает товар по ID только если он активен (с вычисленной ценой с НДС).
func (uc *ProductUsecase) GetPublic(ctx context.Context, id int64) (*domain.Product, error) {
	p, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get product: %w", err)
	}
	if p == nil || !p.IsActive {
		return nil, nil
	}
	rate, err := uc.vat.VATRatePercent(ctx)
	if err != nil {
		return nil, fmt.Errorf("ставка НДС: %w", err)
	}
	withVAT := p.WithVATRate(rate)
	return &withVAT, nil
}
