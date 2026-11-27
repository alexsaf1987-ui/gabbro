package domain

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

const (
	productNameMaxLen        = 200
	productSizeMaxLen        = 50
	productDescriptionMaxLen = 5000
	productPcsPerM2Max       = 1_000_000
	productWeightPerM2Max    = 100_000
)

// ProductInput — редактируемые admin-поля товара (API.md §6.6). Деньги — копейки BYN (D-003):
// price_byn_minor — цена БЕЗ НДС (D-039); цена с НДС не вводится и вычисляется из ставки.
type ProductInput struct {
	Name          string
	SizeMM        string
	PcsPerM2      int
	WeightPerM2   float64
	PriceBYNMinor int64
	Description   string
	IsActive      bool
}

// ProductPatch — частичное обновление товара (API.md §6.8): nil-поле не меняется.
type ProductPatch struct {
	Name          *string
	SizeMM        *string
	PcsPerM2      *int
	WeightPerM2   *float64
	PriceBYNMinor *int64
	Description   *string
	IsActive      *bool
}

// InputFromProduct строит ProductInput из текущего товара (для PATCH).
func InputFromProduct(p Product) ProductInput {
	return ProductInput{
		Name:          p.Name,
		SizeMM:        p.SizeMM,
		PcsPerM2:      p.PcsPerM2,
		WeightPerM2:   p.WeightPerM2,
		PriceBYNMinor: p.PriceBYNMinor,
		Description:   p.Description,
		IsActive:      p.IsActive,
	}
}

// Apply накладывает patch на товар, валидирует итог и возвращает его (без мутации исходного).
func (patch ProductPatch) Apply(p Product) (ProductInput, *ValidationError) {
	input := InputFromProduct(p)
	if patch.Name != nil {
		input.Name = *patch.Name
	}
	if patch.SizeMM != nil {
		input.SizeMM = *patch.SizeMM
	}
	if patch.PcsPerM2 != nil {
		input.PcsPerM2 = *patch.PcsPerM2
	}
	if patch.WeightPerM2 != nil {
		input.WeightPerM2 = *patch.WeightPerM2
	}
	if patch.PriceBYNMinor != nil {
		input.PriceBYNMinor = *patch.PriceBYNMinor
	}
	if patch.Description != nil {
		input.Description = *patch.Description
	}
	if patch.IsActive != nil {
		input.IsActive = *patch.IsActive
	}
	if err := ValidateProductInput(input); err != nil {
		return ProductInput{}, err
	}
	return input, nil
}

// ValidateProductInput проверяет поля товара (§24, §9): непустые name/size_mm,
// pcs_per_m2 > 0, weight_per_m2 > 0 (≤3 знаков), цена без НДС ≥ 0 (копейки), описание ≤5000.
func ValidateProductInput(in ProductInput) *ValidationError {
	fields := make(map[string]string)

	name := strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(name); n == 0 || n > productNameMaxLen {
		fields["name"] = fmt.Sprintf("Название: от 1 до %d символов", productNameMaxLen)
	}
	size := strings.TrimSpace(in.SizeMM)
	if n := utf8.RuneCountInString(size); n == 0 || n > productSizeMaxLen {
		fields["size_mm"] = fmt.Sprintf("Размер: от 1 до %d символов", productSizeMaxLen)
	}
	if in.PcsPerM2 <= 0 || in.PcsPerM2 > productPcsPerM2Max {
		fields["pcs_per_m2"] = fmt.Sprintf("Штук на м²: целое от 1 до %d", productPcsPerM2Max)
	}
	if !validWeight(in.WeightPerM2) {
		fields["weight_per_m2"] = "Вес на м²: положительное число (не более 3 знаков)"
	}
	if in.PriceBYNMinor < 0 {
		fields["price_byn_minor"] = "Цена без НДС: целое число копеек ≥ 0"
	}
	if utf8.RuneCountInString(in.Description) > productDescriptionMaxLen {
		fields["description"] = fmt.Sprintf("Описание: не более %d символов", productDescriptionMaxLen)
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

// validWeight: конечное число > 0 и ≤ productWeightPerM2Max, не более 3 знаков после запятой.
func validWeight(weight float64) bool {
	if math.IsNaN(weight) || math.IsInf(weight, 0) || weight <= 0 || weight > productWeightPerM2Max {
		return false
	}
	scaled := weight * 1000
	return math.Abs(scaled-math.Round(scaled)) < 1e-6
}
