package usecase

import (
	"context"
	"fmt"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform/filestore"
	"gabbro/backend/internal/repository"
)

// AdminProductUsecase — админ-сценарии товаров (§21, API.md §6.5–6.11).
// В ответах admin-товаров price_byn_vat_minor — вычисленная цена покупателя по текущей
// ставке vat_rate_percent (D-039); ввод и хранение этой цены отсутствуют.
type AdminProductUsecase struct {
	products repository.AdminProductRepository
	reads    repository.ProductRepository
	store    *filestore.Store
	vat      VATRateProvider
}

// NewAdminProductUsecase создаёт usecase админ-товаров.
func NewAdminProductUsecase(
	products repository.AdminProductRepository,
	reads repository.ProductRepository,
	store *filestore.Store,
	vat VATRateProvider,
) *AdminProductUsecase {
	return &AdminProductUsecase{products: products, reads: reads, store: store, vat: vat}
}

// List возвращает страницу товаров и общее число записей (§6.5).
func (uc *AdminProductUsecase) List(ctx context.Context, filter repository.ProductFilter) ([]domain.Product, int, error) {
	products, total, err := uc.products.List(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	rate, err := uc.vat.VATRatePercent(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("ставка НДС: %w", err)
	}
	for i := range products {
		products[i] = products[i].WithVATRate(rate)
	}
	return products, total, nil
}

// Create создаёт товар по валидированному input (§6.6); ответ — с вычисленной ценой с НДС.
func (uc *AdminProductUsecase) Create(ctx context.Context, input domain.ProductInput) (*domain.Product, error) {
	if err := domain.ValidateProductInput(input); err != nil {
		return nil, err
	}
	product := &domain.Product{
		Name:          input.Name,
		SizeMM:        input.SizeMM,
		PcsPerM2:      input.PcsPerM2,
		WeightPerM2:   input.WeightPerM2,
		PriceBYNMinor: input.PriceBYNMinor,
		Description:   input.Description,
		IsActive:      input.IsActive,
	}
	if err := uc.products.Create(ctx, product); err != nil {
		return nil, fmt.Errorf("create product: %w", err)
	}
	rate, err := uc.vat.VATRatePercent(ctx)
	if err != nil {
		return nil, fmt.Errorf("ставка НДС: %w", err)
	}
	withVAT := product.WithVATRate(rate)
	return &withVAT, nil
}

// Get возвращает товар по ID; ErrProductNotFound — если его нет (§6.7). Цена — с НДС.
func (uc *AdminProductUsecase) Get(ctx context.Context, id int64) (*domain.Product, error) {
	product, err := uc.reads.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get admin product: %w", err)
	}
	if product == nil {
		return nil, repository.ErrProductNotFound
	}
	rate, err := uc.vat.VATRatePercent(ctx)
	if err != nil {
		return nil, fmt.Errorf("ставка НДС: %w", err)
	}
	withVAT := product.WithVATRate(rate)
	return &withVAT, nil
}

// Update применяет частичный patch (§6.8). Возвращает обновлённый товар (цена — с НДС).
func (uc *AdminProductUsecase) Update(ctx context.Context, id int64, patch domain.ProductPatch) (*domain.Product, error) {
	product, err := uc.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	input, validationErr := patch.Apply(*product)
	if validationErr != nil {
		return nil, validationErr
	}
	*product = domain.Product{
		ID:            product.ID,
		Name:          input.Name,
		SizeMM:        input.SizeMM,
		PcsPerM2:      input.PcsPerM2,
		WeightPerM2:   input.WeightPerM2,
		PriceBYNMinor: input.PriceBYNMinor,
		Description:   input.Description,
		IsActive:      input.IsActive,
		Images:        product.Images,
	}
	if err := uc.products.Update(ctx, product); err != nil {
		return nil, err
	}
	rate, err := uc.vat.VATRatePercent(ctx)
	if err != nil {
		return nil, fmt.Errorf("ставка НДС: %w", err)
	}
	withVAT := product.WithVATRate(rate)
	return &withVAT, nil
}

// Delete удаляет товар (409 ErrProductUsedInOrders, если он в заказах — §6.9);
// файлы изображений удаляются best-effort.
func (uc *AdminProductUsecase) Delete(ctx context.Context, id int64) error {
	product, err := uc.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := uc.products.Delete(ctx, id); err != nil {
		return err
	}
	for _, image := range product.Images {
		_ = uc.store.Delete(image.FilePath) // best-effort (§6.9)
	}
	return nil
}

// AddImage сохраняет файл (uuid.ext) и запись изображения (§6.10).
// При ошибке БД файл удаляется best-effort, чтобы не оставлять сирот.
func (uc *AdminProductUsecase) AddImage(
	ctx context.Context,
	productID int64,
	data []byte,
	altText *string,
	sortOrder *int,
) (*domain.ProductImage, error) {
	if altText != nil && len(*altText) > 200 {
		return nil, &domain.ValidationError{Fields: map[string]string{"alt_text": "Подпись: не более 200 символов"}}
	}
	order := 0
	if sortOrder != nil {
		order = *sortOrder
	}

	relPath, mimeType, err := uc.store.Save("products", data)
	if err != nil {
		return nil, err
	}
	image := &domain.ProductImage{
		FilePath:  relPath,
		MimeType:  mimeType,
		SizeBytes: len(data),
		AltText:   altText,
		SortOrder: order,
	}
	if err := uc.products.AddImage(ctx, productID, image); err != nil {
		_ = uc.store.Delete(relPath)
		return nil, err
	}
	return image, nil
}

// DeleteImage удаляет запись и файл (best-effort, §6.11); ErrProductNotFound — если записи нет.
func (uc *AdminProductUsecase) DeleteImage(ctx context.Context, productID, imageID int64) error {
	image, err := uc.products.DeleteImage(ctx, productID, imageID)
	if err != nil {
		return err
	}
	if image == nil {
		return repository.ErrProductNotFound
	}
	_ = uc.store.Delete(image.FilePath)
	return nil
}
