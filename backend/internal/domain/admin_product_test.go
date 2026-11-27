package domain

import (
	"strings"
	"testing"
)

func validProductInput() ProductInput {
	return ProductInput{
		Name:          "Плитка тестовая 80×80×50 мм",
		SizeMM:        "80x80x50",
		PcsPerM2:      121,
		WeightPerM2:   123.0,
		PriceBYNMinor: 220000,
		Description:   "Описание",
		IsActive:      true,
	}
}

func TestValidateProductInput(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*ProductInput)
		fields []string
	}{
		{"валидный", func(*ProductInput) {}, nil},
		{"пустое название", func(in *ProductInput) { in.Name = "   " }, []string{"name"}},
		{"длинное название", func(in *ProductInput) { in.Name = strings.Repeat("п", 201) }, []string{"name"}},
		{"пустой размер", func(in *ProductInput) { in.SizeMM = "" }, []string{"size_mm"}},
		{"pcs = 0", func(in *ProductInput) { in.PcsPerM2 = 0 }, []string{"pcs_per_m2"}},
		{"отрицательный pcs", func(in *ProductInput) { in.PcsPerM2 = -5 }, []string{"pcs_per_m2"}},
		{"вес 0", func(in *ProductInput) { in.WeightPerM2 = 0 }, []string{"weight_per_m2"}},
		{"вес 4 знака", func(in *ProductInput) { in.WeightPerM2 = 1.0001 }, []string{"weight_per_m2"}},
		{"вес NaN", func(in *ProductInput) { in.WeightPerM2 = nan() }, []string{"weight_per_m2"}},
		{"отрицательная цена", func(in *ProductInput) { in.PriceBYNMinor = -1 }, []string{"price_byn_minor"}},
		{"длинное описание", func(in *ProductInput) { in.Description = strings.Repeat("о", 5001) }, []string{"description"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := validProductInput()
			tc.mutate(&input)
			err := ValidateProductInput(input)
			if tc.fields == nil {
				if err != nil {
					t.Fatalf("ожидался nil, получено %+v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("ожидалась ошибка")
			}
			for _, field := range tc.fields {
				if _, ok := err.Fields[field]; !ok {
					t.Fatalf("нет поля %q в %v", field, err.Fields)
				}
			}
		})
	}
}

func nan() float64 {
	// константная NaN без зависимостей: 0/0
	return zero() / zero()
}

func zero() float64 { return 0 }

func TestProductPatchApply(t *testing.T) {
	base := domainProduct()
	v := int64(250000)

	t.Run("частичное обновление", func(t *testing.T) {
		patch := ProductPatch{
			Name:          strPtr("Новое имя"),
			PriceBYNMinor: &v,
			IsActive:      boolPtr(false),
		}
		input, err := patch.Apply(base)
		if err != nil {
			t.Fatalf("Apply: %v", err)
		}
		if input.Name != "Новое имя" || input.PriceBYNMinor != 250000 || input.IsActive {
			t.Fatalf("input=%+v", input)
		}
		if input.SizeMM != base.SizeMM || input.PcsPerM2 != base.PcsPerM2 {
			t.Fatalf("незатронутые поля изменились: %+v", input)
		}
	})

	t.Run("InputFromProduct переносит цену без НДС", func(t *testing.T) {
		// D-039: цена с НДС не вводится/не хранится — в ProductInput её нет.
		input := InputFromProduct(base)
		if input.PriceBYNMinor != 220000 {
			t.Fatalf("price_byn_minor=%d, ожидается 220000", input.PriceBYNMinor)
		}
	})

	t.Run("невалидный итог", func(t *testing.T) {
		patch := ProductPatch{PcsPerM2: ptr(-1)}
		_, err := patch.Apply(base)
		if err == nil || err.Fields["pcs_per_m2"] == "" {
			t.Fatalf("ожидалась ошибка pcs_per_m2, получено %+v", err)
		}
	})
}

func TestProductPatchApplyUsesBase(t *testing.T) {
	// Apply патчит поверх текущего товара — значения берутся из БД (D-004 принцип).
	base := domainProduct()
	patch := ProductPatch{}
	input, err := patch.Apply(base)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if input.PriceBYNMinor != base.PriceBYNMinor {
		t.Fatalf("цена изменилась: %d", input.PriceBYNMinor)
	}
}

func domainProduct() Product {
	return Product{
		ID:            1,
		Name:          "Плитка габбро-диабаз 80×80×50 мм",
		SizeMM:        "80x80x50",
		PcsPerM2:      121,
		WeightPerM2:   123.0,
		PriceBYNMinor: 220000,
		Description:   "Описание",
		IsActive:      true,
	}
}

func boolPtr(b bool) *bool { return &b }
func ptr(v int) *int       { return &v }
