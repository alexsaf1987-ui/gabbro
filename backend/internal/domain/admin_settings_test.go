package domain

import (
	"testing"
)

func validTariffInput() DeliveryTariffInput {
	return DeliveryTariffInput{
		Name:           "До 5 т",
		MaxWeightKg:    5000.0,
		BaseRateMinor:  10000,
		PerKmRateMinor: 150,
		IsActive:       true,
		SortOrder:      20,
	}
}

func TestValidateTariffInput(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*DeliveryTariffInput)
		fields []string
	}{
		{"валидный", func(*DeliveryTariffInput) {}, nil},
		{"пустое имя", func(in *DeliveryTariffInput) { in.Name = "  " }, []string{"name"}},
		{"вес 0", func(in *DeliveryTariffInput) { in.MaxWeightKg = 0 }, []string{"max_weight_kg"}},
		{"вес NaN", func(in *DeliveryTariffInput) { in.MaxWeightKg = nan() }, []string{"max_weight_kg"}},
		{"вес 2 знака", func(in *DeliveryTariffInput) { in.MaxWeightKg = 1.55 }, []string{"max_weight_kg"}},
		{"отрицательная база", func(in *DeliveryTariffInput) { in.BaseRateMinor = -1 }, []string{"base_rate_minor"}},
		{"отрицательный per_km", func(in *DeliveryTariffInput) { in.PerKmRateMinor = -1 }, []string{"per_km_rate_minor"}},
		{"отрицательный sort_order", func(in *DeliveryTariffInput) { in.SortOrder = -1 }, []string{"sort_order"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := validTariffInput()
			tc.mutate(&input)
			err := ValidateTariffInput(input)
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

func TestDeliveryTariffPatchApply(t *testing.T) {
	base := DeliveryTariff{ID: 2, Name: "До 5 т", MaxWeightKg: 5000, BaseRateMinor: 10000,
		PerKmRateMinor: 150, IsActive: true, SortOrder: 20}

	name := "До 6 т"
	active := false
	patch := DeliveryTariffPatch{Name: &name, IsActive: &active}
	input, err := patch.Apply(base)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if input.Name != "До 6 т" || input.IsActive || input.MaxWeightKg != 5000 || input.PerKmRateMinor != 150 {
		t.Fatalf("input=%+v", input)
	}

	weight := 0.0
	if _, err := (DeliveryTariffPatch{MaxWeightKg: &weight}).Apply(base); err == nil {
		t.Fatal("вес 0 должен отклоняться")
	}
}

func TestValidateSettingsKey(t *testing.T) {
	cases := []struct {
		key   string
		value any
		ok    bool
	}{
		{"company_name", "Габбро-диабаз", true},
		{"company_name", "", false},
		{"company_name", 42, false},
		{"contact_phone", "+375 (00) 000-00-00", true},
		{"contact_phone", "123", false},
		{"contact_email", "info@example.by", true},
		{"contact_email", "no-at-sign", false},
		{"contact_address", "г. Борисов, ул. Примерная, 1", true},
		{"warehouse_lat", 54.2279, true},
		{"warehouse_lat", 91.0, false},
		{"warehouse_lon", -180.0, true},
		{"warehouse_lon", -181.0, false},
		{"warehouse_lat", "54.2", false},
		{"warehouse_address", "г. Борисов (заглушка)", true},
		{"vat_rate_percent", 10.0, true},
		{"vat_rate_percent", 0.0, true},
		{"vat_rate_percent", 100.0, true},
		{"vat_rate_percent", 10.5, false},
		{"vat_rate_percent", -1.0, false},
		{"vat_rate_percent", 101.0, false},
		{"vat_rate_percent", "10", false},
		{"messengers", []any{}, true},
		{"messengers", []any{map[string]any{"type": "telegram", "url": "https://t.me/gabbro"}}, true},
		{"messengers", []any{map[string]any{"type": "telegram", "url": "javascript:alert(1)"}}, false},
		{"messengers", []any{map[string]any{"type": "", "url": "https://t.me/x"}}, false},
		{"messengers", "not-array", false},
		{"unknown_key", "x", false},
	}
	for _, tc := range cases {
		if message := ValidateSettingsKey(tc.key, tc.value); (message == "") != tc.ok {
			t.Errorf("ValidateSettingsKey(%q, %v)=%q, ожидается ok=%v", tc.key, tc.value, message, tc.ok)
		}
	}
}

func TestApplySettingsPatch(t *testing.T) {
	current := Settings{
		CompanyName: "Старое", ContactPhone: "+375 (00) 000-00-00", ContactEmail: "old@example.by",
		ContactAddress: "г. Борисов, ул. Примерная, 1", WarehouseLat: 54.2279, WarehouseLon: 28.5050,
		WarehouseAddress: "г. Борисов (заглушка)", VATRatePercent: 10,
	}

	t.Run("частичный патч", func(t *testing.T) {
		next, err := ApplySettingsPatch(current, map[string]any{
			"company_name":  "Новое",
			"warehouse_lat": 54.5,
		})
		if err != nil {
			t.Fatalf("ApplySettingsPatch: %v", err)
		}
		if next.CompanyName != "Новое" || next.WarehouseLat != 54.5 {
			t.Fatalf("next=%+v", next)
		}
		if next.ContactPhone != current.ContactPhone {
			t.Fatal("незатронутые поля не должны меняться")
		}
	})

	t.Run("неизвестный ключ", func(t *testing.T) {
		_, err := ApplySettingsPatch(current, map[string]any{"hacked": "x"})
		if err == nil || err.Fields["hacked"] == "" {
			t.Fatalf("ожидалась ошибка ключа, получено %+v", err)
		}
	})

	t.Run("неверный тип", func(t *testing.T) {
		_, err := ApplySettingsPatch(current, map[string]any{"warehouse_lat": "54.2"})
		if err == nil || err.Fields["warehouse_lat"] == "" {
			t.Fatalf("ожидалась ошибка типа, получено %+v", err)
		}
	})

	t.Run("ставка НДС: патч и границы 0…100", func(t *testing.T) {
		next, err := ApplySettingsPatch(current, map[string]any{"vat_rate_percent": 20.0})
		if err != nil {
			t.Fatalf("ApplySettingsPatch: %v", err)
		}
		if next.VATRatePercent != 20 {
			t.Fatalf("vat_rate_percent=%d, ожидается 20", next.VATRatePercent)
		}
		for _, bad := range []any{"10", 10.5, -1.0, 101.0} {
			_, err := ApplySettingsPatch(current, map[string]any{"vat_rate_percent": bad})
			if err == nil || err.Fields["vat_rate_percent"] == "" {
				t.Fatalf("значение %v: ожидалась ошибка vat_rate_percent, получено %+v", bad, err)
			}
		}
	})

	t.Run("мессенджеры", func(t *testing.T) {
		next, err := ApplySettingsPatch(current, map[string]any{
			"messengers": []any{map[string]any{"type": "telegram", "url": "https://t.me/gabbro"}},
		})
		if err != nil {
			t.Fatalf("ApplySettingsPatch: %v", err)
		}
		if len(next.Messengers) != 1 || next.Messengers[0].Type != "telegram" {
			t.Fatalf("messengers=%+v", next.Messengers)
		}
	})
}
