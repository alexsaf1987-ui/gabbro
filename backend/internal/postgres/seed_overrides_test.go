package postgres

import (
	"context"
	"encoding/json"
	"testing"

	"gabbro/backend/internal/seed"
	"gabbro/backend/internal/testhelper"
)

func settingRawString(t *testing.T, all map[string]json.RawMessage, key string) string {
	t.Helper()
	raw, ok := all[key]
	if !ok {
		t.Fatalf("настройка %q отсутствует", key)
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("настройка %q: %v", key, err)
	}
	return value
}

func settingRawNumber(t *testing.T, all map[string]json.RawMessage, key string) float64 {
	t.Helper()
	raw, ok := all[key]
	if !ok {
		t.Fatalf("настройка %q отсутствует", key)
	}
	var value float64
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("настройка %q: %v", key, err)
	}
	return value
}

// TestSeedSettingsOverridesIntegration — SEED_SETTINGS_OVERRIDES (D-050/TASK-261, решение 3):
// апсерт указанных ключей поверх базового seed, остальные ключи не тронуты; повторный запуск
// идемпотентен; без переменной ручные правки по-прежнему не перетираются.
func TestSeedSettingsOverridesIntegration(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)
	testhelper.TruncateTables(ctx, t, pool, "admins", "settings")

	overrides, err := seed.ParseSettingsOverrides(`{
		"contact_phone": "+7 (495) 000-00-00",
		"contact_email": "info@example.ru",
		"contact_address": "г. Москва, ул. Примерная, 1",
		"warehouse_lat": 55.7558,
		"warehouse_lon": 37.6173,
		"warehouse_address": "г. Москва, ул. Примерная, 1"
	}`)
	if err != nil {
		t.Fatalf("ParseSettingsOverrides: %v", err)
	}

	stats, err := seed.RunWithOptions(ctx, pool, seed.Options{
		AdminPassword:     "TestPassword123",
		SettingsOverrides: overrides,
	})
	if err != nil {
		t.Fatalf("RunWithOptions: %v", err)
	}
	if stats.SettingsOverrides != len(overrides) {
		t.Fatalf("SettingsOverrides=%d, ожидается %d", stats.SettingsOverrides, len(overrides))
	}

	repo := NewSettingsRepository(pool)
	all, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}

	// Демо-ключи перезаписаны...
	if got := settingRawString(t, all, "contact_phone"); got != "+7 (495) 000-00-00" {
		t.Fatalf("contact_phone=%q", got)
	}
	if got := settingRawString(t, all, "contact_email"); got != "info@example.ru" {
		t.Fatalf("contact_email=%q", got)
	}
	if got := settingRawString(t, all, "contact_address"); got != "г. Москва, ул. Примерная, 1" {
		t.Fatalf("contact_address=%q", got)
	}
	if got := settingRawNumber(t, all, "warehouse_lat"); got != 55.7558 {
		t.Fatalf("warehouse_lat=%v", got)
	}
	// ...остальные ключи остались базовым seed-значением.
	if got := settingRawString(t, all, "company_name"); got != "Габбро-диабаз" {
		t.Fatalf("company_name=%q — не должен меняться", got)
	}
	if got := settingRawNumber(t, all, "vat_rate_percent"); got != 10 {
		t.Fatalf("vat_rate_percent=%v — не должен меняться", got)
	}
	if len(all) != 9 {
		t.Fatalf("настроек %d, ожидается 9 (§2.10)", len(all))
	}

	// Повторный запуск с теми же оверрайдами идемпотентен: базовые ключи уже есть (0),
	// оверрайды применены снова, значения не изменились.
	stats2, err := seed.RunWithOptions(ctx, pool, seed.Options{
		AdminPassword:     "TestPassword123",
		SettingsOverrides: overrides,
	})
	if err != nil {
		t.Fatalf("повторный RunWithOptions: %v", err)
	}
	if stats2.Settings != 0 {
		t.Fatalf("повторный seed добавил %d базовых настроек, ожидается 0", stats2.Settings)
	}
	if stats2.SettingsOverrides != len(overrides) {
		t.Fatalf("повторные оверрайды=%d, ожидается %d", stats2.SettingsOverrides, len(overrides))
	}
	all, err = repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll после повтора: %v", err)
	}
	if got := settingRawString(t, all, "contact_phone"); got != "+7 (495) 000-00-00" {
		t.Fatalf("contact_phone после повтора=%q", got)
	}

	// Без переменной seed ведёт себя как раньше: ручная правка админа не перетирается.
	if err := repo.Upsert(ctx, "contact_phone", []byte(`"+375 (29) 111-22-33"`)); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	if _, err := seed.Run(ctx, pool, "TestPassword123"); err != nil {
		t.Fatalf("Run без оверрайдов: %v", err)
	}
	all, err = repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll после Run: %v", err)
	}
	if got := settingRawString(t, all, "contact_phone"); got != "+375 (29) 111-22-33" {
		t.Fatalf("ручная правка contact_phone=%q — seed без оверрайдов не должен её менять", got)
	}
}

// TestSeedTariffOverridesIntegration — SEED_TARIFF_OVERRIDES (D-053/Этап 30, решение 2):
// UPDATE базовых тарифов по имени, ненайденное имя — ошибка без частичных изменений;
// повторный запуск идемпотентен; без переменной ручные правки админки не перетираются.
func TestSeedTariffOverridesIntegration(t *testing.T) {
	ctx := context.Background()
	testhelper.MigrateUp(t)
	defer testhelper.MigrateDownAll(t)

	pool := testhelper.NewPool(ctx, t)
	testhelper.TruncateTables(ctx, t, pool, "admins", "delivery_tariffs")

	overrides, err := seed.ParseTariffOverrides(`{
		"До 1.5 т": {"base_rate_minor": 500000, "per_km_rate_minor": 5000},
		"До 5 т": {"base_rate_minor": 1000000, "per_km_rate_minor": 7000},
		"До 20 т": {"base_rate_minor": 2500000, "per_km_rate_minor": 11000}
	}`)
	if err != nil {
		t.Fatalf("ParseTariffOverrides: %v", err)
	}

	overrideOptions := seed.Options{AdminPassword: "TestPassword123", TariffOverrides: overrides}
	stats, err := seed.RunWithOptions(ctx, pool, overrideOptions)
	if err != nil {
		t.Fatalf("RunWithOptions: %v", err)
	}
	if stats.Tariffs != 3 {
		t.Fatalf("базовых тарифов вставлено %d, ожидается 3", stats.Tariffs)
	}
	if stats.TariffOverrides != len(overrides) {
		t.Fatalf("TariffOverrides=%d, ожидается %d", stats.TariffOverrides, len(overrides))
	}

	repo := NewAdminDeliveryTariffRepository(pool)
	tariffRate := func(name string) (int64, int64) {
		t.Helper()
		all, err := repo.List(ctx)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		for _, tariff := range all {
			if tariff.Name == name {
				return tariff.BaseRateMinor, tariff.PerKmRateMinor
			}
		}
		t.Fatalf("тариф %q не найден", name)
		return 0, 0
	}
	if base, perKm := tariffRate("До 5 т"); base != 1000000 || perKm != 7000 {
		t.Fatalf("До 5 т: %d/%d, ожидается 1000000/7000", base, perKm)
	}
	if base, perKm := tariffRate("До 20 т"); base != 2500000 || perKm != 11000 {
		t.Fatalf("До 20 т: %d/%d, ожидается 2500000/11000", base, perKm)
	}

	// Повторный запуск идемпотентен: базовые тарифы уже есть, оверрайды применяются снова.
	stats2, err := seed.RunWithOptions(ctx, pool, overrideOptions)
	if err != nil {
		t.Fatalf("повторный RunWithOptions: %v", err)
	}
	if stats2.Tariffs != 0 {
		t.Fatalf("повторный seed вставил %d тарифов, ожидается 0", stats2.Tariffs)
	}
	if stats2.TariffOverrides != len(overrides) {
		t.Fatalf("повторные оверрайды=%d, ожидается %d", stats2.TariffOverrides, len(overrides))
	}
	if base, _ := tariffRate("До 5 т"); base != 1000000 {
		t.Fatalf("До 5 т после повтора: %d, ожидается 1000000", base)
	}

	// Ненайденное имя — ошибка, транзакция откатывается, прежние значения не тронуты.
	bad, err := seed.ParseTariffOverrides(`{"Нет такого тарифа":{"base_rate_minor":1}}`)
	if err != nil {
		t.Fatalf("ParseTariffOverrides(bad): %v", err)
	}
	if _, err := seed.RunWithOptions(ctx, pool, seed.Options{AdminPassword: "TestPassword123", TariffOverrides: bad}); err == nil {
		t.Fatal("ожидалась ошибка о ненайденном тарифе")
	}
	if base, _ := tariffRate("До 5 т"); base != 1000000 {
		t.Fatalf("после неудачного оверрайда До 5 т=%d, ожидается 1000000 (откат)", base)
	}

	// Без переменной seed ведёт себя как раньше: ручная правка админа не перетирается.
	if _, err := pool.Exec(ctx, `UPDATE delivery_tariffs SET base_rate_minor = 777 WHERE name = 'До 5 т'`); err != nil {
		t.Fatalf("UPDATE: %v", err)
	}
	if _, err := seed.Run(ctx, pool, "TestPassword123"); err != nil {
		t.Fatalf("Run без оверрайдов: %v", err)
	}
	if base, _ := tariffRate("До 5 т"); base != 777 {
		t.Fatalf("ручная правка До 5 т=%d — seed без оверрайдов не должен её менять", base)
	}
}
