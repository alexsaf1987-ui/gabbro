package usecase

import (
	"context"
	"fmt"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
)

// AdminTariffUsecase — админ-CRUD тарифов доставки (§21, API.md §6.18–6.21).
type AdminTariffUsecase struct {
	repo repository.AdminDeliveryTariffRepository
}

// NewAdminTariffUsecase создаёт usecase тарифов.
func NewAdminTariffUsecase(repo repository.AdminDeliveryTariffRepository) *AdminTariffUsecase {
	return &AdminTariffUsecase{repo: repo}
}

// List возвращает все тарифы (§6.18).
func (uc *AdminTariffUsecase) List(ctx context.Context) ([]domain.DeliveryTariff, error) {
	return uc.repo.List(ctx)
}

// Get возвращает тариф; ErrTariffNotFound — если его нет.
func (uc *AdminTariffUsecase) Get(ctx context.Context, id int64) (*domain.DeliveryTariff, error) {
	tariff, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get tariff: %w", err)
	}
	if tariff == nil {
		return nil, repository.ErrTariffNotFound
	}
	return tariff, nil
}

// Create создаёт тариф по валидированному input (§6.19).
func (uc *AdminTariffUsecase) Create(ctx context.Context, input domain.DeliveryTariffInput) (*domain.DeliveryTariff, error) {
	if err := domain.ValidateTariffInput(input); err != nil {
		return nil, err
	}
	tariff := &domain.DeliveryTariff{
		Name:           input.Name,
		MaxWeightKg:    input.MaxWeightKg,
		BaseRateMinor:  input.BaseRateMinor,
		PerKmRateMinor: input.PerKmRateMinor,
		IsActive:       input.IsActive,
		SortOrder:      input.SortOrder,
	}
	if err := uc.repo.Create(ctx, tariff); err != nil {
		return nil, err
	}
	return tariff, nil
}

// Update применяет частичный patch (§6.20).
func (uc *AdminTariffUsecase) Update(ctx context.Context, id int64, patch domain.DeliveryTariffPatch) (*domain.DeliveryTariff, error) {
	tariff, err := uc.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	input, validationErr := patch.Apply(*tariff)
	if validationErr != nil {
		return nil, validationErr
	}
	*tariff = domain.DeliveryTariff{
		ID:             tariff.ID,
		Name:           input.Name,
		MaxWeightKg:    input.MaxWeightKg,
		BaseRateMinor:  input.BaseRateMinor,
		PerKmRateMinor: input.PerKmRateMinor,
		IsActive:       input.IsActive,
		SortOrder:      input.SortOrder,
	}
	if err := uc.repo.Update(ctx, tariff); err != nil {
		return nil, err
	}
	return tariff, nil
}

// Delete удаляет тариф (§6.21); исторические заказы не затрагиваются (снапшоты).
func (uc *AdminTariffUsecase) Delete(ctx context.Context, id int64) error {
	return uc.repo.Delete(ctx, id)
}
