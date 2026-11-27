package domain

import (
	"fmt"
	"math"
)

const (
	// MaxCartItems — максимум позиций корзины (API.md §5.4: items 1…50).
	MaxCartItems = 50
	// MaxAreaM2 — максимум площади одной позиции (API.md §9).
	MaxAreaM2 = 100000.0
	// areaScale — площадь хранится в тысячных долях м² (не более 3 знаков).
	areaScale = 1000
	// weightScale — вес округляется до 3 знаков.
	weightScale = 1000
)

// CartItemInput — позиция корзины от клиента: ТОЛЬКО идентификатор товара и площадь (API.md §5.4).
// Цены/веса/тарифы клиент не передаёт — их сервер берёт из БД (D-004, §40: подмена невозможна).
type CartItemInput struct {
	ProductID int64
	AreaM2    float64
}

// CartLine — пересчитанная сервером позиция корзины (API.md §5.4, поле lines).
type CartLine struct {
	ProductID      int64
	Name           string
	SizeMM         string
	PcsPerM2       int
	WeightPerM2    float64
	AreaM2         float64
	Quantity       int64
	WeightKg       float64
	UnitPriceMinor int64
	LineTotalMinor int64

	// Точные значения в тысячных долях — для суммирования без float-погрешностей.
	areaMilli   int64
	weightMilli int64
}

// CartSummary — итог пересчёта корзины (без доставки; доставка — этап 5).
type CartSummary struct {
	Lines              []CartLine
	ProductsTotalMinor int64
	TotalWeightKg      float64
	TotalAreaM2        float64
}

// ValidationError — ошибка валидации: 400 VALIDATION_ERROR, details = Fields (§26, API.md §3).
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("ошибка валидации: %v", e.Fields)
}

// IsValidAreaM2 — площадь > 0, ≤ 100000 м², не NaN/Inf, не более 3 знаков (§9, §40).
func IsValidAreaM2(areaM2 float64) bool {
	if math.IsNaN(areaM2) || math.IsInf(areaM2, 0) {
		return false
	}
	if areaM2 <= 0 || areaM2 > MaxAreaM2 {
		return false
	}
	scaled := areaM2 * areaScale
	return math.Abs(scaled-math.Round(scaled)) < 1e-6
}

// ValidateCartItems проверяет items по API.md §5.4/§9: 1…50 позиций, без дублей,
// product_id > 0, area_m2 > 0 и ≤ 100000 (до 3 знаков). nil — ошибок нет.
func ValidateCartItems(items []CartItemInput) *ValidationError {
	switch {
	case len(items) == 0:
		return &ValidationError{Fields: map[string]string{"items": "Добавьте хотя бы один товар"}}
	case len(items) > MaxCartItems:
		return &ValidationError{
			Fields: map[string]string{"items": fmt.Sprintf("Не более %d позиций в корзине", MaxCartItems)},
		}
	}

	fields := make(map[string]string)
	seen := make(map[int64]struct{}, len(items))
	for i, item := range items {
		if item.ProductID <= 0 {
			fields[fmt.Sprintf("items.%d.product_id", i)] = "Некорректный идентификатор товара"
		} else if _, duplicate := seen[item.ProductID]; duplicate {
			fields["items"] = "Товары не должны повторяться"
		} else {
			seen[item.ProductID] = struct{}{}
		}
		if !IsValidAreaM2(item.AreaM2) {
			fields[fmt.Sprintf("items.%d.area_m2", i)] = "Площадь: больше 0, не более 100000 м², до 3 знаков"
		}
	}
	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

// CalcCartLine пересчитывает позицию по актуальным данным товара из БД (формулы API.md §4,
// D-039): цена единицы — ЦЕНА С НДС (округлённая half-up), от неё считается сумма строки.
//
//	quantity = ceil(area × pcs_per_m2); weight_kg = round_half_up(area × weight_per_m2, 3);
//	unit_price_minor = round_half_up(price_byn_minor × (100 + vatRatePercent) / 100);
//	line_total_minor = round_half_up(area × unit_price_minor).
//
// Площадь должна быть провалидирована заранее (ValidateCartItems). Арифметика — целочисленная
// в тысячных долях (площадь/вес), деньги — в копейках; float64 только для представления.
func CalcCartLine(item CartItemInput, product Product, vatRatePercent int64) CartLine {
	areaMilli := int64(math.Round(item.AreaM2 * areaScale))
	weightPerM2Milli := int64(math.Round(product.WeightPerM2 * weightScale))

	quantity := (areaMilli*int64(product.PcsPerM2) + areaScale - 1) / areaScale
	weightMilli := (2*areaMilli*weightPerM2Milli + weightScale) / (2 * weightScale)
	unitPrice := NewFromMinor(product.PriceBYNMinor).WithVATPercent(vatRatePercent)
	lineTotal := unitPrice.MultiplyFraction(areaMilli, areaScale)

	return CartLine{
		ProductID:      product.ID,
		Name:           product.Name,
		SizeMM:         product.SizeMM,
		PcsPerM2:       product.PcsPerM2,
		WeightPerM2:    product.WeightPerM2,
		AreaM2:         item.AreaM2,
		Quantity:       quantity,
		WeightKg:       float64(weightMilli) / weightScale,
		UnitPriceMinor: unitPrice.Minor(),
		LineTotalMinor: lineTotal.Minor(),
		areaMilli:      areaMilli,
		weightMilli:    weightMilli,
	}
}

// SummarizeCart собирает итоги (§4): Σ line_total_minor, Σ weight_kg, Σ area_m2.
func SummarizeCart(lines []CartLine) CartSummary {
	summary := CartSummary{Lines: lines}
	var weightMilli, areaMilli int64
	for _, line := range lines {
		summary.ProductsTotalMinor += line.LineTotalMinor
		weightMilli += line.weightMilli
		areaMilli += line.areaMilli
	}
	summary.TotalWeightKg = float64(weightMilli) / weightScale
	summary.TotalAreaM2 = float64(areaMilli) / areaScale
	return summary
}
