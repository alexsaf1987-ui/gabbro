package domain

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

const (
	tariffNameMaxLen     = 100
	tariffMaxWeightKgMax = 1_000_000_000 // NUMERIC(10,1)
	tariffSortOrderMax   = 1_000_000
)

// DeliveryTariffInput — редактируемые admin-поля тарифа (API.md §6.19).
type DeliveryTariffInput struct {
	Name           string
	MaxWeightKg    float64
	BaseRateMinor  int64
	PerKmRateMinor int64
	IsActive       bool
	SortOrder      int
}

// DeliveryTariffPatch — частичное обновление тарифа (API.md §6.20).
type DeliveryTariffPatch struct {
	Name           *string
	MaxWeightKg    *float64
	BaseRateMinor  *int64
	PerKmRateMinor *int64
	IsActive       *bool
	SortOrder      *int
}

// InputFromTariff строит Input из текущего тарифа.
func InputFromTariff(t DeliveryTariff) DeliveryTariffInput {
	return DeliveryTariffInput{
		Name:           t.Name,
		MaxWeightKg:    t.MaxWeightKg,
		BaseRateMinor:  t.BaseRateMinor,
		PerKmRateMinor: t.PerKmRateMinor,
		IsActive:       t.IsActive,
		SortOrder:      t.SortOrder,
	}
}

// Apply накладывает patch и валидирует итог (без мутации исходного).
func (patch DeliveryTariffPatch) Apply(t DeliveryTariff) (DeliveryTariffInput, *ValidationError) {
	input := InputFromTariff(t)
	if patch.Name != nil {
		input.Name = *patch.Name
	}
	if patch.MaxWeightKg != nil {
		input.MaxWeightKg = *patch.MaxWeightKg
	}
	if patch.BaseRateMinor != nil {
		input.BaseRateMinor = *patch.BaseRateMinor
	}
	if patch.PerKmRateMinor != nil {
		input.PerKmRateMinor = *patch.PerKmRateMinor
	}
	if patch.IsActive != nil {
		input.IsActive = *patch.IsActive
	}
	if patch.SortOrder != nil {
		input.SortOrder = *patch.SortOrder
	}
	if err := ValidateTariffInput(input); err != nil {
		return DeliveryTariffInput{}, err
	}
	return input, nil
}

// ValidateTariffInput проверяет поля тарифа (DATABASE.md §2.9): name 1…100,
// max_weight_kg > 0 (≤1 знак), ставки ≥ 0, sort_order ≥ 0.
func ValidateTariffInput(in DeliveryTariffInput) *ValidationError {
	fields := make(map[string]string)

	name := strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(name); n == 0 || n > tariffNameMaxLen {
		fields["name"] = fmt.Sprintf("Название: от 1 до %d символов", tariffNameMaxLen)
	}
	if math.IsNaN(in.MaxWeightKg) || math.IsInf(in.MaxWeightKg, 0) || in.MaxWeightKg <= 0 ||
		in.MaxWeightKg > tariffMaxWeightKgMax {
		fields["max_weight_kg"] = fmt.Sprintf("Грузоподъёмность: число > 0, не более %d", tariffMaxWeightKgMax)
	} else if scaled := in.MaxWeightKg * 10; math.Abs(scaled-math.Round(scaled)) > 1e-6 {
		fields["max_weight_kg"] = "Грузоподъёмность: не более 1 знака после запятой"
	}
	if in.BaseRateMinor < 0 {
		fields["base_rate_minor"] = "Базовая ставка: целое число копеек ≥ 0"
	}
	if in.PerKmRateMinor < 0 {
		fields["per_km_rate_minor"] = "Ставка за км: целое число копеек ≥ 0"
	}
	if in.SortOrder < 0 || in.SortOrder > tariffSortOrderMax {
		fields["sort_order"] = fmt.Sprintf("Порядок сортировки: целое от 0 до %d", tariffSortOrderMax)
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}
