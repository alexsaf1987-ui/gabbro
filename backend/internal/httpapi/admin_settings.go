package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"gabbro/backend/internal/usecase"
)

// deliveryTariffDTO — тариф в админке (API.md §6.18).
type deliveryTariffDTO struct {
	ID             int64   `json:"id"`
	Name           string  `json:"name"`
	MaxWeightKg    float64 `json:"max_weight_kg"`
	BaseRateMinor  int64   `json:"base_rate_minor"`
	PerKmRateMinor int64   `json:"per_km_rate_minor"`
	IsActive       bool    `json:"is_active"`
	SortOrder      int     `json:"sort_order"`
}

func mapTariffToDTO(t domain.DeliveryTariff) deliveryTariffDTO {
	return deliveryTariffDTO{
		ID: t.ID, Name: t.Name, MaxWeightKg: t.MaxWeightKg,
		BaseRateMinor: t.BaseRateMinor, PerKmRateMinor: t.PerKmRateMinor,
		IsActive: t.IsActive, SortOrder: t.SortOrder,
	}
}

// deliveryTariffRequest — тело POST /api/admin/delivery-tariffs (§6.19).
type deliveryTariffRequest struct {
	Name           string  `json:"name"`
	MaxWeightKg    float64 `json:"max_weight_kg"`
	BaseRateMinor  int64   `json:"base_rate_minor"`
	PerKmRateMinor int64   `json:"per_km_rate_minor"`
	IsActive       *bool   `json:"is_active"`
	SortOrder      *int    `json:"sort_order"`
}

func (req deliveryTariffRequest) toInput() domain.DeliveryTariffInput {
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	sortOrder := 0
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}
	return domain.DeliveryTariffInput{
		Name:           req.Name,
		MaxWeightKg:    req.MaxWeightKg,
		BaseRateMinor:  req.BaseRateMinor,
		PerKmRateMinor: req.PerKmRateMinor,
		IsActive:       isActive,
		SortOrder:      sortOrder,
	}
}

// deliveryTariffPatchRequest — частичное обновление (§6.20).
type deliveryTariffPatchRequest struct {
	Name           *string  `json:"name"`
	MaxWeightKg    *float64 `json:"max_weight_kg"`
	BaseRateMinor  *int64   `json:"base_rate_minor"`
	PerKmRateMinor *int64   `json:"per_km_rate_minor"`
	IsActive       *bool    `json:"is_active"`
	SortOrder      *int     `json:"sort_order"`
}

func (req deliveryTariffPatchRequest) toPatch() domain.DeliveryTariffPatch {
	return domain.DeliveryTariffPatch{
		Name:           req.Name,
		MaxWeightKg:    req.MaxWeightKg,
		BaseRateMinor:  req.BaseRateMinor,
		PerKmRateMinor: req.PerKmRateMinor,
		IsActive:       req.IsActive,
		SortOrder:      req.SortOrder,
	}
}

// handleAdminTariffsList — GET /api/admin/delivery-tariffs (§6.18).
func handleAdminTariffsList(uc *usecase.AdminTariffUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tariffs, err := uc.List(r.Context())
		if err != nil {
			writeAdminTariffError(w, err)
			return
		}
		items := make([]deliveryTariffDTO, len(tariffs))
		for i, t := range tariffs {
			items[i] = mapTariffToDTO(t)
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	}
}

// handleAdminTariffCreate — POST /api/admin/delivery-tariffs (§6.19).
func handleAdminTariffCreate(uc *usecase.AdminTariffUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req deliveryTariffRequest
		if err := decodeJSONBody(w, r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные запроса", nil)
			return
		}
		tariff, err := uc.Create(r.Context(), req.toInput())
		if err != nil {
			writeAdminTariffError(w, err)
			return
		}
		slog.Info("тариф создан", "tariff_id", tariff.ID, "admin_id", adminID(r))
		writeJSON(w, http.StatusCreated, mapTariffToDTO(*tariff))
	}
}

// handleAdminTariffUpdate — PATCH /api/admin/delivery-tariffs/{id} (§6.20).
func handleAdminTariffUpdate(uc *usecase.AdminTariffUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		var req deliveryTariffPatchRequest
		if err := decodeJSONBody(w, r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные запроса", nil)
			return
		}
		tariff, err := uc.Update(r.Context(), id, req.toPatch())
		if err != nil {
			writeAdminTariffError(w, err)
			return
		}
		slog.Info("тариф обновлён", "tariff_id", tariff.ID, "admin_id", adminID(r))
		writeJSON(w, http.StatusOK, mapTariffToDTO(*tariff))
	}
}

// handleAdminTariffDelete — DELETE /api/admin/delivery-tariffs/{id} (§6.21).
func handleAdminTariffDelete(uc *usecase.AdminTariffUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		if err := uc.Delete(r.Context(), id); err != nil {
			writeAdminTariffError(w, err)
			return
		}
		slog.Info("тариф удалён", "tariff_id", id, "admin_id", adminID(r))
		w.WriteHeader(http.StatusNoContent)
	}
}

func writeAdminTariffError(w http.ResponseWriter, err error) {
	var validationErr *domain.ValidationError
	if errors.As(err, &validationErr) {
		details := make(map[string]any, len(validationErr.Fields))
		for field, message := range validationErr.Fields {
			details[field] = message
		}
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные", details)
		return
	}
	if errors.Is(err, repository.ErrTariffNotFound) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Тариф не найден", nil)
		return
	}
	slog.Error("admin tariffs", "error", err)
	writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
}

// --- Настройки (§5.9/§6.22–6.23) ---

type messengerDTO struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

// settingsDTO — полный набор настроек (§6.22), включая ставку НДС (D-039).
type settingsDTO struct {
	CompanyName      string         `json:"company_name"`
	ContactPhone     string         `json:"contact_phone"`
	ContactEmail     string         `json:"contact_email"`
	ContactAddress   string         `json:"contact_address"`
	Messengers       []messengerDTO `json:"messengers"`
	WarehouseLat     float64        `json:"warehouse_lat"`
	WarehouseLon     float64        `json:"warehouse_lon"`
	WarehouseAddress string         `json:"warehouse_address"`
	VATRatePercent   int64          `json:"vat_rate_percent"`
}

func mapSettingsToDTO(s domain.Settings) settingsDTO {
	messengers := make([]messengerDTO, len(s.Messengers))
	for i, m := range s.Messengers {
		messengers[i] = messengerDTO{Type: m.Type, URL: m.URL}
	}
	return settingsDTO{
		CompanyName:      s.CompanyName,
		ContactPhone:     s.ContactPhone,
		ContactEmail:     s.ContactEmail,
		ContactAddress:   s.ContactAddress,
		Messengers:       messengers,
		WarehouseLat:     s.WarehouseLat,
		WarehouseLon:     s.WarehouseLon,
		WarehouseAddress: s.WarehouseAddress,
		VATRatePercent:   s.VATRatePercent,
	}
}

// handleAdminSettingsGet — GET /api/admin/settings (§6.22).
func handleAdminSettingsGet(uc *usecase.AdminSettingsUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		settings, err := uc.Get(r.Context())
		if err != nil {
			writeAdminSettingsError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, mapSettingsToDTO(settings))
	}
}

// handleAdminSettingsPatch — PATCH /api/admin/settings (§6.23): частичный объект;
// неизвестный ключ/неверный тип → 400 VALIDATION_ERROR; ответ — полный набор.
func handleAdminSettingsPatch(uc *usecase.AdminSettingsUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var patch map[string]any
		if err := decodeJSONBody(w, r, &patch); err != nil {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные запроса", nil)
			return
		}
		settings, err := uc.Update(r.Context(), patch)
		if err != nil {
			writeAdminSettingsError(w, err)
			return
		}
		slog.Info("настройки обновлены", "keys", len(patch), "admin_id", adminID(r))
		writeJSON(w, http.StatusOK, mapSettingsToDTO(settings))
	}
}

// publicSettingsDTO — GET /api/settings/public (§5.9).
type publicSettingsDTO struct {
	CompanyName    string          `json:"company_name"`
	ContactPhone   string          `json:"contact_phone"`
	ContactEmail   string          `json:"contact_email"`
	ContactAddress string          `json:"contact_address"`
	Messengers     []messengerDTO  `json:"messengers"`
	Warehouse      publicWarehouse `json:"warehouse"`
}

type publicWarehouse struct {
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	Address string  `json:"address"`
}

// handlePublicSettings — GET /api/settings/public (§5.9, без авторизации).
func handlePublicSettings(uc *usecase.AdminSettingsUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		settings, err := uc.Get(r.Context())
		if err != nil {
			writeAdminSettingsError(w, err)
			return
		}
		dto := mapSettingsToDTO(settings)
		writeJSON(w, http.StatusOK, publicSettingsDTO{
			CompanyName:    dto.CompanyName,
			ContactPhone:   dto.ContactPhone,
			ContactEmail:   dto.ContactEmail,
			ContactAddress: dto.ContactAddress,
			Messengers:     dto.Messengers,
			Warehouse: publicWarehouse{
				Lat: dto.WarehouseLat, Lon: dto.WarehouseLon, Address: dto.WarehouseAddress,
			},
		})
	}
}

func writeAdminSettingsError(w http.ResponseWriter, err error) {
	var validationErr *domain.ValidationError
	if errors.As(err, &validationErr) {
		details := make(map[string]any, len(validationErr.Fields))
		for field, message := range validationErr.Fields {
			details[field] = message
		}
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные", details)
		return
	}
	slog.Error("admin settings", "error", err)
	writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
}
