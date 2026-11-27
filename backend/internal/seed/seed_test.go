package seed

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashPasswordBcryptCost(t *testing.T) {
	hash, err := hashPassword("TestPassword123")
	if err != nil {
		t.Fatalf("hashPassword: %v", err)
	}
	cost, err := bcrypt.Cost(hash)
	if err != nil {
		t.Fatalf("bcrypt.Cost: %v", err)
	}
	if cost < 12 {
		t.Fatalf("cost=%d, ожидается >= 12 (§22)", cost)
	}
}

func TestHashPasswordRoundTrip(t *testing.T) {
	const password = "TestPassword123"
	hash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("hashPassword: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword(hash, []byte(password)); err != nil {
		t.Fatalf("верный пароль отклонён: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword(hash, []byte("wrong-password")); err == nil {
		t.Fatal("неверный пароль принят")
	}
}

func TestValidateAdminPassword(t *testing.T) {
	if err := validateAdminPassword(""); err == nil {
		t.Fatal("пустой пароль должен отклоняться, когда админов нет")
	}
	if err := validateAdminPassword("short"); err == nil {
		t.Fatal("короткий пароль должен отклоняться (§9: >= 12)")
	}
	if err := validateAdminPassword("DostupnyParol11"); err != nil {
		t.Fatalf("валидный пароль отклонён: %v", err)
	}
}

// TestParseSettingsOverrides — разбор SEED_SETTINGS_OVERRIDES (D-050/TASK-261):
// пусто = прежнее поведение; мусор/неизвестный ключ/чужой тип — понятная ошибка.
func TestParseSettingsOverrides(t *testing.T) {
	if overrides, err := ParseSettingsOverrides(""); err != nil || overrides != nil {
		t.Fatalf("пустая переменная: overrides=%v err=%v, ожидается nil/nil", overrides, err)
	}
	if overrides, err := ParseSettingsOverrides("   \n\t "); err != nil || overrides != nil {
		t.Fatalf("пробельная переменная: overrides=%v err=%v, ожидается nil/nil", overrides, err)
	}

	overrides, err := ParseSettingsOverrides(`{"contact_phone":"+7 (495) 000-00-00","warehouse_lat":55.7558,"vat_rate_percent":20}`)
	if err != nil {
		t.Fatalf("валидный JSON отклонён: %v", err)
	}
	if overrides["contact_phone"] != "+7 (495) 000-00-00" {
		t.Fatalf("contact_phone=%v", overrides["contact_phone"])
	}
	if overrides["warehouse_lat"] != 55.7558 {
		t.Fatalf("warehouse_lat=%v", overrides["warehouse_lat"])
	}

	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"мусор", `{oops`, "ожидается JSON-объект"},
		{"массив", `["contact_phone"]`, "ожидается JSON-объект"},
		{"null", `null`, "получен null"},
		{"неизвестный ключ", `{"unknown_key":"x"}`, "неизвестный ключ"},
		{"чужой тип строки", `{"contact_phone":123}`, "ожидается непустая строка"},
		{"пустая строка", `{"contact_address":"  "}`, "ожидается непустая строка"},
		{"чужой тип числа", `{"warehouse_lat":"55.7"}`, "ожидается число"},
		{"широта вне диапазона", `{"warehouse_lat":100}`, "вне диапазона"},
		{"ставка не целая", `{"vat_rate_percent":10.5}`, "ожидается целое число"},
		{"ставка вне диапазона", `{"vat_rate_percent":101}`, "вне диапазона"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseSettingsOverrides(tc.raw)
			if err == nil {
				t.Fatalf("ожидалась ошибка для %s", tc.raw)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("ошибка %q не содержит %q", err, tc.want)
			}
		})
	}
}

// TestSeedSettingsContainVATRate — seed-набор настроек обязан содержать vat_rate_percent = 10
// (D-039, DATABASE.md §2.10); полный round-trip проверяется в postgres-интеграции.
func TestSeedSettingsContainVATRate(t *testing.T) {
	rate, ok := settings["vat_rate_percent"]
	if !ok {
		t.Fatal("в seed-настройках нет vat_rate_percent")
	}
	if rate != 10 {
		t.Fatalf("seed vat_rate_percent=%v, ожидается 10", rate)
	}
	if len(settings) != 9 {
		t.Fatalf("seed-настроек %d, ожидается 9 (замороженный набор)", len(settings))
	}
}

// TestParseTariffOverrides — разбор SEED_TARIFF_OVERRIDES (D-053/Этап 30): пусто = прежнее
// поведение; мусор/пустое имя/неизвестное поле/недопустимые значения — понятная ошибка.
func TestParseTariffOverrides(t *testing.T) {
	if overrides, err := ParseTariffOverrides(""); err != nil || overrides != nil {
		t.Fatalf("пустая переменная: overrides=%v err=%v, ожидается nil/nil", overrides, err)
	}
	if overrides, err := ParseTariffOverrides("  \n\t "); err != nil || overrides != nil {
		t.Fatalf("пробельная переменная: overrides=%v err=%v, ожидается nil/nil", overrides, err)
	}

	overrides, err := ParseTariffOverrides(`{
		"До 1.5 т": {"base_rate_minor": 500000, "per_km_rate_minor": 5000},
		"До 5 т": {"max_weight_kg": 5000.5, "is_active": false}
	}`)
	if err != nil {
		t.Fatalf("валидный JSON отклонён: %v", err)
	}
	if len(overrides) != 2 {
		t.Fatalf("оверрайдов %d, ожидается 2", len(overrides))
	}
	light := overrides["До 1.5 т"]
	if light.BaseRateMinor == nil || *light.BaseRateMinor != 500000 {
		t.Fatalf("base_rate_minor=%v", light.BaseRateMinor)
	}
	if light.PerKmRateMinor == nil || *light.PerKmRateMinor != 5000 {
		t.Fatalf("per_km_rate_minor=%v", light.PerKmRateMinor)
	}
	if light.MaxWeightKg != nil || light.IsActive != nil {
		t.Fatal("незаданные поля должны остаться nil")
	}
	heavy := overrides["До 5 т"]
	if heavy.MaxWeightKg == nil || *heavy.MaxWeightKg != 5000.5 {
		t.Fatalf("max_weight_kg=%v", heavy.MaxWeightKg)
	}
	if heavy.IsActive == nil || *heavy.IsActive {
		t.Fatalf("is_active=%v", heavy.IsActive)
	}

	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"мусор", `{oops`, "ожидается JSON-объект"},
		{"массив", `["До 1.5 т"]`, "ожидается JSON-объект"},
		{"null", `null`, "получен null"},
		{"пустой объект", `{}`, "пустой объект"},
		{"пустое имя", `{"":{"base_rate_minor":1}}`, "не может быть пустым"},
		{"неизвестное поле", `{"До 1.5 т":{"typo":1}}`, "unknown field"},
		{"нет полей", `{"До 1.5 т":{}}`, "не задано ни одного поля"},
		{"null-значение", `{"До 1.5 т":null}`, "не задано ни одного поля"},
		{"ставка отрицательная", `{"До 1.5 т":{"base_rate_minor":-1}}`, "не может быть отрицательным"},
		{"км отрицательный", `{"До 5 т":{"per_km_rate_minor":-10}}`, "не может быть отрицательным"},
		{"вес ноль", `{"До 5 т":{"max_weight_kg":0}}`, "положительным"},
		{"ставка не целая", `{"До 1.5 т":{"base_rate_minor":1.5}}`, "cannot unmarshal"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseTariffOverrides(tc.raw)
			if err == nil {
				t.Fatalf("ожидалась ошибка для %s", tc.raw)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("ошибка %q не содержит %q", err, tc.want)
			}
		})
	}
}
