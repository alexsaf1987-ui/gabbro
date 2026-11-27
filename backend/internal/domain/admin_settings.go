package domain

import (
	"fmt"
	"math"
	"net/url"
	"strings"
	"unicode/utf8"
)

// Замороженный набор ключей настроек (DATABASE.md §2.10) — типы и диапазоны ниже.
var settingsKeys = map[string]func(any) string{
	"company_name":      validateSettingsString(1, 200, "company_name"),
	"contact_phone":     validateSettingsString(5, 50, "contact_phone"),
	"contact_email":     validateSettingsEmail,
	"contact_address":   validateSettingsString(5, 300, "contact_address"),
	"messengers":        validateSettingsMessengers,
	"warehouse_lat":     validateSettingsNumber(-90, 90, "warehouse_lat"),
	"warehouse_lon":     validateSettingsNumber(-180, 180, "warehouse_lon"),
	"warehouse_address": validateSettingsString(5, 300, "warehouse_address"),
	"vat_rate_percent":  validateSettingsVATRate,
}

// SettingsKeys — упорядоченный список ключей (для ответов и проверки неизвестных ключей).
var SettingsKeys = []string{
	"company_name", "contact_phone", "contact_email", "contact_address",
	"messengers", "warehouse_lat", "warehouse_lon", "warehouse_address",
	"vat_rate_percent",
}

// Messenger — элемент настроечного массива messengers (DATABASE.md §2.10).
type Messenger struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

// Settings — типизированный набор всех настроек (валидирован при чтении/записи).
type Settings struct {
	CompanyName      string
	ContactPhone     string
	ContactEmail     string
	ContactAddress   string
	Messengers       []Messenger
	WarehouseLat     float64
	WarehouseLon     float64
	WarehouseAddress string
	VATRatePercent   int64 // ставка НДС, целое 0…100 (D-039)
}

// ValidateSettingsKey проверяет значение ключа; возвращает сообщение об ошибке
// или пустую строку. Неизвестный ключ — отдельное сообщение (400, API.md §6.23).
func ValidateSettingsKey(key string, value any) string {
	validator, ok := settingsKeys[key]
	if !ok {
		return "неизвестный ключ настроек"
	}
	return validator(value)
}

func validateSettingsString(min, max int, field string) func(any) string {
	return func(value any) string {
		str, ok := value.(string)
		if !ok {
			return field + ": ожидается строка"
		}
		if n := utf8.RuneCountInString(strings.TrimSpace(str)); n < min || n > max {
			return fmt.Sprintf("%s: от %d до %d символов", field, min, max)
		}
		return ""
	}
}

func validateSettingsEmail(value any) string {
	str, ok := value.(string)
	if !ok || len(str) > 254 {
		return "contact_email: ожидается строка до 254 символов"
	}
	if strings.ContainsAny(str, " \t\r\n") || !strings.Contains(str, "@") {
		return "contact_email: некорректный email"
	}
	return ""
}

func validateSettingsNumber(min, max float64, field string) func(any) string {
	return func(value any) string {
		num, ok := value.(float64)
		if !ok || math.IsNaN(num) || math.IsInf(num, 0) {
			return field + ": ожидается число"
		}
		if num < min || num > max {
			return fmt.Sprintf("%s: число в диапазоне %v…%v", field, min, max)
		}
		return ""
	}
}

// validateSettingsVATRate — ставка НДС: JSON-число, целое, 0…100 (API.md §6.23/§9, D-039).
func validateSettingsVATRate(value any) string {
	num, ok := value.(float64)
	if !ok || math.IsNaN(num) || math.IsInf(num, 0) {
		return "vat_rate_percent: ожидается целое число 0…100"
	}
	if num != math.Trunc(num) || num < 0 || num > 100 {
		return "vat_rate_percent: целое число от 0 до 100"
	}
	return ""
}

func validateSettingsMessengers(value any) string {
	items, ok := value.([]any)
	if !ok {
		return "messengers: ожидается массив"
	}
	if len(items) > 20 {
		return "messengers: не более 20 элементов"
	}
	for i, raw := range items {
		item, ok := raw.(map[string]any)
		if !ok {
			return fmt.Sprintf("messengers[%d]: ожидается объект {type, url}", i)
		}
		typ, _ := item["type"].(string)
		if n := utf8.RuneCountInString(typ); n == 0 || n > 50 {
			return fmt.Sprintf("messengers[%d].type: от 1 до 50 символов", i)
		}
		rawURL, _ := item["url"].(string)
		parsed, err := url.Parse(rawURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || len(rawURL) > 300 {
			return fmt.Sprintf("messengers[%d].url: http(s)-ссылка до 300 символов", i)
		}
	}
	return ""
}

// UnknownSettingsKeyError — сообщение для несуществующего ключа (поле key, API.md §6.23).
func UnknownSettingsKeyError(key string) *ValidationError {
	return &ValidationError{Fields: map[string]string{
		"key": fmt.Sprintf("неизвестный ключ настроек %q", key),
	}}
}

// ApplySettingsPatch накладывает частичный патч (map ключ → типизированное значение,
// уже разобранное из JSON) на текущие настройки; валидирует каждый ключ.
func ApplySettingsPatch(current Settings, patch map[string]any) (Settings, *ValidationError) {
	next := current
	fields := make(map[string]string)
	for key, value := range patch {
		if message := ValidateSettingsKey(key, value); message != "" {
			fields[key] = message
			continue
		}
		switch key {
		case "company_name":
			next.CompanyName = value.(string)
		case "contact_phone":
			next.ContactPhone = value.(string)
		case "contact_email":
			next.ContactEmail = value.(string)
		case "contact_address":
			next.ContactAddress = value.(string)
		case "messengers":
			var messengers []Messenger
			for _, raw := range value.([]any) {
				item := raw.(map[string]any)
				messengers = append(messengers, Messenger{
					Type: item["type"].(string),
					URL:  item["url"].(string),
				})
			}
			next.Messengers = messengers
		case "warehouse_lat":
			next.WarehouseLat = value.(float64)
		case "warehouse_lon":
			next.WarehouseLon = value.(float64)
		case "warehouse_address":
			next.WarehouseAddress = value.(string)
		case "vat_rate_percent":
			next.VATRatePercent = int64(value.(float64))
		}
	}
	if len(fields) > 0 {
		return Settings{}, &ValidationError{Fields: fields}
	}
	return next, nil
}
