package usecase

import (
	"context"
	"encoding/json"
	"fmt"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
)

// AdminSettingsUsecase — настройки сайта (§21, API.md §5.9/§6.22–6.23).
// Замороженный набор ключей и их типы — domain/admin_settings.go (DATABASE.md §2.10).
type AdminSettingsUsecase struct {
	repo repository.SettingsRepository
}

// NewAdminSettingsUsecase создаёт usecase настроек.
func NewAdminSettingsUsecase(repo repository.SettingsRepository) *AdminSettingsUsecase {
	return &AdminSettingsUsecase{repo: repo}
}

// Get возвращает все настройки в типизированном виде; некорректные значения в БД → ошибка.
func (uc *AdminSettingsUsecase) Get(ctx context.Context) (domain.Settings, error) {
	raw, err := uc.repo.GetAll(ctx)
	if err != nil {
		return domain.Settings{}, err
	}
	return parseSettings(raw)
}

// VATRatePercent возвращает ставку НДС из настроек (VATRateProvider, D-039).
func (uc *AdminSettingsUsecase) VATRatePercent(ctx context.Context) (int64, error) {
	settings, err := uc.Get(ctx)
	if err != nil {
		return 0, err
	}
	return settings.VATRatePercent, nil
}

// Update применяет частичный патч (уже разобранный JSON) и сохраняет затронутые ключи.
// Неизвестный ключ/неверный тип → *domain.ValidationError (400, §6.23).
func (uc *AdminSettingsUsecase) Update(ctx context.Context, patch map[string]any) (domain.Settings, error) {
	current, err := uc.Get(ctx)
	if err != nil {
		return domain.Settings{}, err
	}
	next, validationErr := domain.ApplySettingsPatch(current, patch)
	if validationErr != nil {
		return domain.Settings{}, validationErr
	}

	for key := range patch {
		value, err := settingValueJSON(next, key)
		if err != nil {
			return domain.Settings{}, err
		}
		if err := uc.repo.Upsert(ctx, key, value); err != nil {
			return domain.Settings{}, err
		}
	}
	return next, nil
}

// parseSettings превращает сырые JSONB-значения в типизированный domain.Settings.
func parseSettings(raw map[string]json.RawMessage) (domain.Settings, error) {
	var settings domain.Settings
	for _, key := range domain.SettingsKeys {
		value, ok := raw[key]
		if !ok {
			return domain.Settings{}, fmt.Errorf("настройка %q отсутствует в БД (ожидается seed)", key)
		}
		var parsed any
		if err := json.Unmarshal(value, &parsed); err != nil {
			return domain.Settings{}, fmt.Errorf("настройка %q: некорректный JSON: %w", key, err)
		}
		if message := domain.ValidateSettingsKey(key, parsed); message != "" {
			return domain.Settings{}, fmt.Errorf("настройка %q: %s", key, message)
		}
		switch key {
		case "company_name":
			settings.CompanyName = parsed.(string)
		case "contact_phone":
			settings.ContactPhone = parsed.(string)
		case "contact_email":
			settings.ContactEmail = parsed.(string)
		case "contact_address":
			settings.ContactAddress = parsed.(string)
		case "messengers":
			for _, item := range parsed.([]any) {
				fields := item.(map[string]any)
				settings.Messengers = append(settings.Messengers, domain.Messenger{
					Type: fields["type"].(string),
					URL:  fields["url"].(string),
				})
			}
		case "warehouse_lat":
			settings.WarehouseLat = parsed.(float64)
		case "warehouse_lon":
			settings.WarehouseLon = parsed.(float64)
		case "warehouse_address":
			settings.WarehouseAddress = parsed.(string)
		case "vat_rate_percent":
			settings.VATRatePercent = int64(parsed.(float64))
		}
	}
	return settings, nil
}

// settingValueJSON сериализует значение ключа из типизированных настроек (для upsert).
func settingValueJSON(settings domain.Settings, key string) ([]byte, error) {
	switch key {
	case "company_name":
		return json.Marshal(settings.CompanyName)
	case "contact_phone":
		return json.Marshal(settings.ContactPhone)
	case "contact_email":
		return json.Marshal(settings.ContactEmail)
	case "contact_address":
		return json.Marshal(settings.ContactAddress)
	case "messengers":
		messengers := settings.Messengers
		if messengers == nil {
			messengers = []domain.Messenger{}
		}
		return json.Marshal(messengers)
	case "warehouse_lat":
		return json.Marshal(settings.WarehouseLat)
	case "warehouse_lon":
		return json.Marshal(settings.WarehouseLon)
	case "warehouse_address":
		return json.Marshal(settings.WarehouseAddress)
	case "vat_rate_percent":
		return json.Marshal(settings.VATRatePercent)
	default:
		return nil, domain.UnknownSettingsKeyError(key)
	}
}
