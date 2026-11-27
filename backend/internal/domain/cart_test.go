package domain

import (
	"math"
	"testing"
)

// seedVATRate — ставка НДС из seed-настроек (D-039): 10 %.
const seedVATRate = 10

// productFromSeed — товар 80×80×50 из seed §11.2 (как в примере API.md §5.4).
func productFromSeed() Product {
	return Product{
		ID:            1,
		Name:          "Плитка габбро-диабаз 80×80×50 мм",
		SizeMM:        "80x80x50",
		PcsPerM2:      121,
		WeightPerM2:   123,
		PriceBYNMinor: 220000,
		IsActive:      true,
	}
}

func TestValidateCartItems(t *testing.T) {
	valid := []CartItemInput{{ProductID: 1, AreaM2: 12.5}}

	if err := ValidateCartItems(valid); err != nil {
		t.Fatalf("валидные items: неожиданная ошибка %v", err)
	}

	items := func(n int) []CartItemInput {
		out := make([]CartItemInput, 0, n)
		for i := 1; i <= n; i++ {
			out = append(out, CartItemInput{ProductID: int64(i), AreaM2: 1})
		}
		return out
	}

	cases := []struct {
		name   string
		items  []CartItemInput
		fields []string // ожидаемые ключи details
	}{
		{"пусто", nil, []string{"items"}},
		{"51 позиция", items(51), []string{"items"}},
		{"50 позиций — граница", items(50), nil},
		{"дубль товара", []CartItemInput{{1, 1}, {1, 2}}, []string{"items"}},
		{"product_id = 0", []CartItemInput{{0, 1}}, []string{"items.0.product_id"}},
		{"product_id < 0", []CartItemInput{{-5, 1}}, []string{"items.0.product_id"}},
		{"площадь 0", []CartItemInput{{1, 0}}, []string{"items.0.area_m2"}},
		{"отрицательная площадь", []CartItemInput{{1, -1}}, []string{"items.0.area_m2"}},
		{"NaN", []CartItemInput{{1, math.NaN()}}, []string{"items.0.area_m2"}},
		{"Infinity", []CartItemInput{{1, math.Inf(1)}}, []string{"items.0.area_m2"}},
		{"больше 100000", []CartItemInput{{1, 100000.001}}, []string{"items.0.area_m2"}},
		{"4 знака", []CartItemInput{{1, 12.3456}}, []string{"items.0.area_m2"}},
		{"границы: 0.001 / 100000 / 12.345", []CartItemInput{{1, 0.001}, {2, 100000}, {3, 12.345}}, nil},
		{"ошибка во второй позиции", []CartItemInput{{1, 1}, {2, -1}}, []string{"items.1.area_m2"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateCartItems(tc.items)
			if len(tc.fields) == 0 {
				if err != nil {
					t.Fatalf("ожидалось без ошибок, получено %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("ожидалась ошибка валидации")
			}
			for _, field := range tc.fields {
				if _, ok := err.Fields[field]; !ok {
					t.Fatalf("нет ключа %q в details: %v", field, err.Fields)
				}
			}
		})
	}
}

func TestProductWithVATRate(t *testing.T) {
	// D-039: цена покупателя = round_half_up(price_byn_minor × (100 + ставка) / 100).
	cases := []struct {
		net     int64
		percent int64
		want    int64
	}{
		{220000, 10, 242000},
		{250000, 10, 275000},
		{260000, 10, 286000},
		{220000, 0, 220000},
		{220000, 100, 440000},
	}
	for _, tc := range cases {
		product := Product{PriceBYNMinor: tc.net}
		got := product.WithVATRate(tc.percent)
		if got.PriceBYNVATMinor != tc.want {
			t.Fatalf("WithVATRate(%d, %d) = %d, ожидается %d", tc.net, tc.percent, got.PriceBYNVATMinor, tc.want)
		}
		if product.PriceBYNVATMinor != 0 {
			t.Fatal("WithVATRate не должен мутировать исходный товар")
		}
	}
}

func TestCalcCartLineExample(t *testing.T) {
	// Пример API.md §5.4 с НДС 10 % (D-039): 12.5 м² × 242000 = 3025000 коп.;
	// количество/вес не зависят от цены: 1513 шт, 1537.5 кг.
	line := CalcCartLine(CartItemInput{ProductID: 1, AreaM2: 12.5}, productFromSeed(), seedVATRate)

	if line.ProductID != 1 || line.Name != "Плитка габбро-диабаз 80×80×50 мм" {
		t.Fatalf("товар перенесён неверно: %+v", line)
	}
	if line.Quantity != 1513 {
		t.Fatalf("quantity=%d, ожидается 1513", line.Quantity)
	}
	if line.WeightKg != 1537.5 {
		t.Fatalf("weight=%v, ожидается 1537.5", line.WeightKg)
	}
	if line.UnitPriceMinor != 242000 || line.LineTotalMinor != 3025000 {
		t.Fatalf("цены: unit=%d line=%d, ожидается 242000/3025000 (с НДС)", line.UnitPriceMinor, line.LineTotalMinor)
	}
	if line.AreaM2 != 12.5 {
		t.Fatalf("area=%v", line.AreaM2)
	}
}

func TestCalcCartLineVATRates(t *testing.T) {
	// Ставка 0 — цена без изменений; ставка 20 — цена покупателя выше (12.5 м² × 264000).
	cases := []struct {
		percent       int64
		wantUnitMinor int64
		wantLineMinor int64
	}{
		{0, 220000, 2750000},
		{20, 264000, 3300000},
	}
	for _, tc := range cases {
		line := CalcCartLine(CartItemInput{ProductID: 1, AreaM2: 12.5}, productFromSeed(), tc.percent)
		if line.UnitPriceMinor != tc.wantUnitMinor || line.LineTotalMinor != tc.wantLineMinor {
			t.Fatalf("ставка %d: unit=%d line=%d, ожидается %d/%d",
				tc.percent, line.UnitPriceMinor, line.LineTotalMinor, tc.wantUnitMinor, tc.wantLineMinor)
		}
	}
}

func TestCalcCartLineRounding(t *testing.T) {
	product := productFromSeed()

	cases := []struct {
		name          string
		area          float64
		wantQuantity  int64
		wantWeightKg  float64
		wantLineMinor int64
	}{
		{"точное количество не округляется вверх зря", 1, 121, 123, 242000},
		{"ceil дробного количества", 0.5, 61, 61.5, 121000},
		{"0.003 м² × 242000 = 726", 0.003, 1, 0.369, 726},
		{"минимальная площадь", 0.001, 1, 0.123, 242},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			line := CalcCartLine(CartItemInput{ProductID: 1, AreaM2: tc.area}, product, seedVATRate)
			if line.Quantity != tc.wantQuantity {
				t.Fatalf("quantity=%d, ожидается %d", line.Quantity, tc.wantQuantity)
			}
			if line.WeightKg != tc.wantWeightKg {
				t.Fatalf("weight=%v, ожидается %v", line.WeightKg, tc.wantWeightKg)
			}
			if line.LineTotalMinor != tc.wantLineMinor {
				t.Fatalf("line_total=%d, ожидается %d", line.LineTotalMinor, tc.wantLineMinor)
			}
		})
	}
}

func TestCalcCartLineWeightHalfUp(t *testing.T) {
	// 0.003 м² × 123.5 кг/м² = 0.3705 → round_half_up → 0.371 (4-й знак).
	product := productFromSeed()
	product.WeightPerM2 = 123.5

	line := CalcCartLine(CartItemInput{ProductID: 1, AreaM2: 0.003}, product, seedVATRate)
	if line.WeightKg != 0.371 {
		t.Fatalf("weight=%v, ожидается 0.371", line.WeightKg)
	}
}

func TestSummarizeCart(t *testing.T) {
	productA := productFromSeed()
	productB := Product{
		ID:            2,
		Name:          "Плитка габбро-диабаз 100×100×100 мм",
		SizeMM:        "100x100x100",
		PcsPerM2:      81,
		WeightPerM2:   259,
		PriceBYNMinor: 260000,
		IsActive:      true,
	}

	lines := []CartLine{
		CalcCartLine(CartItemInput{ProductID: 1, AreaM2: 12.5}, productA, seedVATRate),
		CalcCartLine(CartItemInput{ProductID: 2, AreaM2: 10}, productB, seedVATRate),
	}
	summary := SummarizeCart(lines)

	// С НДС 10 %: 3025000 + 10 м² × 286000 = 5885000.
	if summary.ProductsTotalMinor != 3025000+2860000 {
		t.Fatalf("products_total=%d, ожидается %d", summary.ProductsTotalMinor, 3025000+2860000)
	}
	if summary.TotalWeightKg != 1537.5+2590 {
		t.Fatalf("total_weight=%v, ожидается %v", summary.TotalWeightKg, 1537.5+2590)
	}
	if summary.TotalAreaM2 != 22.5 {
		t.Fatalf("total_area=%v, ожидается 22.5", summary.TotalAreaM2)
	}
	if len(summary.Lines) != 2 {
		t.Fatalf("lines=%d", len(summary.Lines))
	}
}

func TestSummarizeCartNoFloatNoise(t *testing.T) {
	// 0.001 × 3: float-сумма дала бы 0.0030000000000000005 — целочисленные тысячные точны.
	product := productFromSeed()
	lines := []CartLine{
		CalcCartLine(CartItemInput{ProductID: 1, AreaM2: 0.001}, product, seedVATRate),
		CalcCartLine(CartItemInput{ProductID: 2, AreaM2: 0.001}, product, seedVATRate),
		CalcCartLine(CartItemInput{ProductID: 3, AreaM2: 0.001}, product, seedVATRate),
	}
	summary := SummarizeCart(lines)
	if summary.TotalAreaM2 != 0.003 {
		t.Fatalf("total_area=%v, ожидается ровно 0.003", summary.TotalAreaM2)
	}
	if summary.TotalWeightKg != 0.369 {
		t.Fatalf("total_weight=%v, ожидается ровно 0.369", summary.TotalWeightKg)
	}
}
