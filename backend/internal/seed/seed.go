// Package seed — идемпотентное наполнение БД начальными данными (§38, docs/DATABASE.md §5).
package seed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// Values — замороженные seed-данные (docs/DATABASE.md §5); цены §11.2 без пересчёта (§56).
var products = []struct {
	name        string
	sizeMM      string
	pcsPerM2    int
	weightPerM2 float64
	priceMinor  int64
	description string
}{
	{"Плитка габбро-диабаз 80×80×50 мм", "80x80x50", 121, 123.000, 220000, "Плитка из габбро-диабаза, размер 80x80x50. Цена указана за 1 м²."},
	{"Плитка габбро-диабаз 80×80×80 мм", "80x80x80", 121, 198.000, 250000, "Плитка из габбро-диабаза, размер 80x80x80. Цена указана за 1 м²."},
	{"Плитка габбро-диабаз 100×100×50 мм", "100x100x50", 81, 130.000, 220000, "Плитка из габбро-диабаза, размер 100x100x50. Цена указана за 1 м²."},
	{"Плитка габбро-диабаз 100×100×100 мм", "100x100x100", 81, 259.000, 260000, "Плитка из габбро-диабаза, размер 100x100x100. Цена указана за 1 м²."},
}

var tariffs = []struct {
	name        string
	maxWeightKg float64
	baseMinor   int64
	perKmMinor  int64
	sortOrder   int
}{
	{"До 1.5 т", 1500.0, 5000, 100, 10},
	{"До 5 т", 5000.0, 10000, 150, 20},
	{"До 20 т", 20000.0, 20000, 250, 30},
}

// settings — ключи из docs/DATABASE.md §2.10 (заглушки, заменяются в админке — D-005).
var settings = map[string]any{
	"company_name":      "Габбро-диабаз",
	"contact_phone":     "+375 (00) 000-00-00",
	"contact_email":     "info@example.by",
	"contact_address":   "г. Борисов, ул. Примерная, 1",
	"messengers":        []any{},
	"warehouse_lat":     54.2279,
	"warehouse_lon":     28.5050,
	"warehouse_address": "г. Борисов (координаты — центр города, заглушка)",
	"vat_rate_percent":  10, // ставка НДС, целое 0…100 (D-039)
}

// AdminUsername — первоначальный администратор (§22, DATABASE.md §5.4).
const AdminUsername = "admin"

// Stats — сколько строк добавлено за запуск.
type Stats struct {
	Products          int
	Tariffs           int
	Settings          int
	SettingsOverrides int
	TariffOverrides   int
	Admins            int
}

// Options — параметры запуска seed.
type Options struct {
	// AdminPassword — пароль первоначального администратора (§22); требуется, только
	// если таблица admins пуста.
	AdminPassword string
	// SettingsOverrides — демо-оверрайды настроек (§D-050, TASK-261): «ключ → значение»
	// из SEED_SETTINGS_OVERRIDES, применяются после базовых настроек как UPSERT.
	// nil = прежнее поведение (ON CONFLICT DO NOTHING, ручные правки не перетираются).
	SettingsOverrides map[string]any
	// TariffOverrides — демо-оверрайды тарифов доставки (§D-053, Этап 30): «имя тарифа →
	// изменяемые поля» из SEED_TARIFF_OVERRIDES, применяются UPDATE-ом по имени после
	// базовых тарифов. nil = прежнее поведение (ручные правки админки не перетираются).
	TariffOverrides map[string]TariffOverride
}

// TariffOverride — изменяемые поля тарифа доставки в SEED_TARIFF_OVERRIDES (D-053).
// nil-поле = не менять; допустимые JSON-ключи: max_weight_kg, base_rate_minor,
// per_km_rate_minor, is_active.
type TariffOverride struct {
	MaxWeightKg    *float64 `json:"max_weight_kg"`
	BaseRateMinor  *int64   `json:"base_rate_minor"`
	PerKmRateMinor *int64   `json:"per_km_rate_minor"`
	IsActive       *bool    `json:"is_active"`
}

// settingKinds — замороженный набор ключей настроек (docs/DATABASE.md §2.10) и ожидаемый
// тип JSON. Оверрайд с ключом вне набора или значением чужого типа — ошибка, а не молчаливый пропуск.
var settingKinds = map[string]string{
	"company_name":      "string",
	"contact_phone":     "string",
	"contact_email":     "string",
	"contact_address":   "string",
	"messengers":        "array",
	"warehouse_lat":     "number",
	"warehouse_lon":     "number",
	"warehouse_address": "string",
	"vat_rate_percent":  "integer",
}

// ParseSettingsOverrides разбирает SEED_SETTINGS_OVERRIDES — JSON-объект «ключ → значение»
// (D-050 решение 3). Пустая/пробельная строка = оверрайдов нет (nil, прежнее поведение).
// Некорректный JSON или неизвестный/неверно типизированный ключ → понятная ошибка.
func ParseSettingsOverrides(raw string) (map[string]any, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}

	var overrides map[string]any
	if err := json.Unmarshal([]byte(trimmed), &overrides); err != nil {
		return nil, fmt.Errorf("SEED_SETTINGS_OVERRIDES: ожидается JSON-объект вида {\"ключ\": значение}: %w", err)
	}
	if overrides == nil {
		return nil, errors.New("SEED_SETTINGS_OVERRIDES: ожидается JSON-объект вида {\"ключ\": значение}, получен null")
	}

	keys := make([]string, 0, len(overrides))
	for key := range overrides {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		kind, ok := settingKinds[key]
		if !ok {
			allowed := make([]string, 0, len(settingKinds))
			for name := range settingKinds {
				allowed = append(allowed, name)
			}
			sort.Strings(allowed)
			return nil, fmt.Errorf("SEED_SETTINGS_OVERRIDES: неизвестный ключ настроек %q (docs/DATABASE.md §2.10: %s)", key, strings.Join(allowed, ", "))
		}
		if err := validateSettingOverride(key, kind, overrides[key]); err != nil {
			return nil, err
		}
	}
	return overrides, nil
}

func validateSettingOverride(key, kind string, value any) error {
	switch kind {
	case "string":
		text, ok := value.(string)
		if !ok || strings.TrimSpace(text) == "" {
			return fmt.Errorf("SEED_SETTINGS_OVERRIDES: %s — ожидается непустая строка", key)
		}
	case "array":
		if _, ok := value.([]any); !ok {
			return fmt.Errorf("SEED_SETTINGS_OVERRIDES: %s — ожидается массив", key)
		}
	case "number":
		number, ok := value.(float64)
		if !ok {
			return fmt.Errorf("SEED_SETTINGS_OVERRIDES: %s — ожидается число", key)
		}
		if key == "warehouse_lat" && (number < -90 || number > 90) {
			return fmt.Errorf("SEED_SETTINGS_OVERRIDES: %s — широта вне диапазона −90…90", key)
		}
		if key == "warehouse_lon" && (number < -180 || number > 180) {
			return fmt.Errorf("SEED_SETTINGS_OVERRIDES: %s — долгота вне диапазона −180…180", key)
		}
	case "integer":
		number, ok := value.(float64)
		if !ok || number != math.Trunc(number) {
			return fmt.Errorf("SEED_SETTINGS_OVERRIDES: %s — ожидается целое число", key)
		}
		if key == "vat_rate_percent" && (number < 0 || number > 100) {
			return fmt.Errorf("SEED_SETTINGS_OVERRIDES: %s — ставка НДС вне диапазона 0…100", key)
		}
	}
	return nil
}

// ParseTariffOverrides разбирает SEED_TARIFF_OVERRIDES — JSON-объект «имя тарифа → изменяемые
// поля» (D-053, решение 2). Пустая/пробельная строка = оверрайдов нет (nil, прежнее поведение).
// Некорректный JSON, пустое имя, неизвестное поле, пустой набор полей или недопустимые значения
// → понятная ошибка (сид её печатает до подключения к БД).
func ParseTariffOverrides(raw string) (map[string]TariffOverride, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}

	var rawOverrides map[string]json.RawMessage
	if err := json.Unmarshal([]byte(trimmed), &rawOverrides); err != nil {
		return nil, fmt.Errorf(`SEED_TARIFF_OVERRIDES: ожидается JSON-объект вида {"имя тарифа": {"base_rate_minor": 500000}}: %w`, err)
	}
	if rawOverrides == nil {
		return nil, errors.New(`SEED_TARIFF_OVERRIDES: ожидается JSON-объект вида {"имя тарифа": {"base_rate_minor": 500000}}, получен null`)
	}
	if len(rawOverrides) == 0 {
		return nil, errors.New("SEED_TARIFF_OVERRIDES: пустой объект — нечего переопределять")
	}

	names := make([]string, 0, len(rawOverrides))
	for name := range rawOverrides {
		names = append(names, name)
	}
	sort.Strings(names)

	overrides := make(map[string]TariffOverride, len(rawOverrides))
	for _, name := range names {
		if strings.TrimSpace(name) == "" {
			return nil, errors.New("SEED_TARIFF_OVERRIDES: имя тарифа не может быть пустым")
		}
		decoder := json.NewDecoder(strings.NewReader(string(rawOverrides[name])))
		decoder.DisallowUnknownFields()
		var override TariffOverride
		if err := decoder.Decode(&override); err != nil {
			return nil, fmt.Errorf("SEED_TARIFF_OVERRIDES: тариф %q: %w", name, err)
		}
		if override.MaxWeightKg == nil && override.BaseRateMinor == nil && override.PerKmRateMinor == nil && override.IsActive == nil {
			return nil, fmt.Errorf("SEED_TARIFF_OVERRIDES: тариф %q — не задано ни одного поля (max_weight_kg, base_rate_minor, per_km_rate_minor, is_active)", name)
		}
		if override.MaxWeightKg != nil {
			weight := *override.MaxWeightKg
			if math.IsNaN(weight) || math.IsInf(weight, 0) || weight <= 0 {
				return nil, fmt.Errorf("SEED_TARIFF_OVERRIDES: тариф %q — max_weight_kg должен быть положительным числом", name)
			}
		}
		if override.BaseRateMinor != nil && *override.BaseRateMinor < 0 {
			return nil, fmt.Errorf("SEED_TARIFF_OVERRIDES: тариф %q — base_rate_minor не может быть отрицательным", name)
		}
		if override.PerKmRateMinor != nil && *override.PerKmRateMinor < 0 {
			return nil, fmt.Errorf("SEED_TARIFF_OVERRIDES: тариф %q — per_km_rate_minor не может быть отрицательным", name)
		}
		overrides[name] = override
	}
	return overrides, nil
}

// Run выполняет seed в одной транзакции: добавляет только отсутствующие строки,
// существующие данные (в т.ч. отредактированные админом) не перезатираются (§38).
func Run(ctx context.Context, pool *pgxpool.Pool, adminPassword string) (Stats, error) {
	return RunWithOptions(ctx, pool, Options{AdminPassword: adminPassword})
}

// RunWithOptions — Run с параметрами (демо-оверрайды настроек, D-050/TASK-261).
func RunWithOptions(ctx context.Context, pool *pgxpool.Pool, opts Options) (Stats, error) {
	var stats Stats

	if err := validateAdminPassword(opts.AdminPassword); err != nil {
		return stats, err
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return stats, fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	for _, p := range products {
		tag, err := tx.Exec(ctx, `
			INSERT INTO products (name, size_mm, pcs_per_m2, weight_per_m2, price_byn_minor, description, is_active)
			SELECT $1::varchar(200), $2::varchar(50), $3::integer, $4::numeric(12,3), $5::bigint, $6::text, TRUE
			WHERE NOT EXISTS (SELECT 1 FROM products WHERE name = $1 AND size_mm = $2)`,
			p.name, p.sizeMM, p.pcsPerM2, p.weightPerM2, p.priceMinor, p.description)
		if err != nil {
			return stats, fmt.Errorf("product %q: %w", p.name, err)
		}
		stats.Products += int(tag.RowsAffected())
	}

	for _, t := range tariffs {
		tag, err := tx.Exec(ctx, `
			INSERT INTO delivery_tariffs (name, max_weight_kg, base_rate_minor, per_km_rate_minor, is_active, sort_order)
			SELECT $1::varchar(100), $2::numeric(10,1), $3::bigint, $4::bigint, TRUE, $5::integer
			WHERE NOT EXISTS (SELECT 1 FROM delivery_tariffs WHERE name = $1)`,
			t.name, t.maxWeightKg, t.baseMinor, t.perKmMinor, t.sortOrder)
		if err != nil {
			return stats, fmt.Errorf("tariff %q: %w", t.name, err)
		}
		stats.Tariffs += int(tag.RowsAffected())
	}

	// Демо-оверрайды тарифов доставки (D-053/Этап 30): UPDATE по имени тарифа, симметрично
	// настройкам. Ненайденное имя — ошибка и откат всей транзакции (а не молчаливый пропуск).
	// Пусто — прежнее поведение: тарифы, отредактированные админом, не перетираются.
	tariffNames := make([]string, 0, len(opts.TariffOverrides))
	for name := range opts.TariffOverrides {
		tariffNames = append(tariffNames, name)
	}
	sort.Strings(tariffNames)
	for _, name := range tariffNames {
		override := opts.TariffOverrides[name]
		var maxWeightKg any
		if override.MaxWeightKg != nil {
			maxWeightKg = *override.MaxWeightKg
		}
		var baseRateMinor any
		if override.BaseRateMinor != nil {
			baseRateMinor = *override.BaseRateMinor
		}
		var perKmRateMinor any
		if override.PerKmRateMinor != nil {
			perKmRateMinor = *override.PerKmRateMinor
		}
		var isActive any
		if override.IsActive != nil {
			isActive = *override.IsActive
		}
		tag, err := tx.Exec(ctx, `
			UPDATE delivery_tariffs SET
				max_weight_kg = COALESCE($2::numeric(10,1), max_weight_kg),
				base_rate_minor = COALESCE($3::bigint, base_rate_minor),
				per_km_rate_minor = COALESCE($4::bigint, per_km_rate_minor),
				is_active = COALESCE($5::boolean, is_active)
			WHERE name = $1`,
			name, maxWeightKg, baseRateMinor, perKmRateMinor, isActive)
		if err != nil {
			return stats, fmt.Errorf("tariff override %q: %w", name, err)
		}
		if tag.RowsAffected() == 0 {
			return stats, fmt.Errorf("SEED_TARIFF_OVERRIDES: тариф %q не найден (docs/DATABASE.md §5.5: имена базовых тарифов)", name)
		}
		stats.TariffOverrides++
	}

	for key, value := range settings {
		raw, err := json.Marshal(value)
		if err != nil {
			return stats, fmt.Errorf("settings %q marshal: %w", key, err)
		}
		tag, err := tx.Exec(ctx,
			`INSERT INTO settings (key, value) VALUES ($1, $2) ON CONFLICT (key) DO NOTHING`,
			key, raw)
		if err != nil {
			return stats, fmt.Errorf("settings %q: %w", key, err)
		}
		stats.Settings += int(tag.RowsAffected())
	}

	// Демо-оверрайды (D-050/TASK-261): UPSERT поверх базовых настроек. Пусто — поведение
	// прежнее; ключи уже провалидированы ParseSettingsOverrides. Порядок детерминирован.
	overrideKeys := make([]string, 0, len(opts.SettingsOverrides))
	for key := range opts.SettingsOverrides {
		overrideKeys = append(overrideKeys, key)
	}
	sort.Strings(overrideKeys)
	for _, key := range overrideKeys {
		raw, err := json.Marshal(opts.SettingsOverrides[key])
		if err != nil {
			return stats, fmt.Errorf("settings override %q marshal: %w", key, err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO settings (key, value) VALUES ($1, $2) ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`,
			key, raw); err != nil {
			return stats, fmt.Errorf("settings override %q: %w", key, err)
		}
		stats.SettingsOverrides++
	}

	if err := seedAdmin(ctx, tx, opts.AdminPassword, &stats); err != nil {
		return stats, err
	}

	if err := tx.Commit(ctx); err != nil {
		return stats, fmt.Errorf("commit: %w", err)
	}
	return stats, nil
}

func seedAdmin(ctx context.Context, tx pgx.Tx, adminPassword string, stats *Stats) error {
	var count int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM admins`).Scan(&count); err != nil {
		return fmt.Errorf("count admins: %w", err)
	}
	if count > 0 {
		return nil
	}

	hash, err := hashPassword(adminPassword)
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx,
		`INSERT INTO admins (username, password_hash) VALUES ($1, $2)`,
		AdminUsername, string(hash))
	if err != nil {
		return fmt.Errorf("insert admin: %w", err)
	}
	stats.Admins += int(tag.RowsAffected())
	return nil
}

func hashPassword(password string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost+2) // cost 12 (§22)
}

func validateAdminPassword(password string) error {
	if password == "" {
		return errors.New("не задан ADMIN_INITIAL_PASSWORD, а таблица admins пуста: создайте админа или укажите пароль")
	}
	if len(password) < 12 {
		return errors.New("ADMIN_INITIAL_PASSWORD должен быть не короче 12 символов (docs/API.md §9)")
	}
	return nil
}
