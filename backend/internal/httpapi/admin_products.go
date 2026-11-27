package httpapi

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/platform/filestore"
	"gabbro/backend/internal/repository"
	"gabbro/backend/internal/usecase"
)

// adminProductDTO — товар в админке: публичный DTO + is_active (API.md §6.5).
// price_byn_vat_minor — вычисленное число (D-039).
type adminProductDTO struct {
	ID               int64             `json:"id"`
	Name             string            `json:"name"`
	SizeMM           string            `json:"size_mm"`
	PcsPerM2         int               `json:"pcs_per_m2"`
	WeightPerM2      float64           `json:"weight_per_m2"`
	PriceBYNMinor    int64             `json:"price_byn_minor"`
	PriceBYNVATMinor int64             `json:"price_byn_vat_minor"`
	Description      string            `json:"description"`
	IsActive         bool              `json:"is_active"`
	Images           []productImageDTO `json:"images"`
}

func mapAdminProductToDTO(p domain.Product) adminProductDTO {
	images := make([]productImageDTO, len(p.Images))
	for i, img := range p.Images {
		images[i] = productImageDTO{
			ID:        img.ID,
			URL:       "/uploads/" + img.FilePath,
			AltText:   img.AltText,
			SortOrder: img.SortOrder,
		}
	}
	return adminProductDTO{
		ID:               p.ID,
		Name:             p.Name,
		SizeMM:           p.SizeMM,
		PcsPerM2:         p.PcsPerM2,
		WeightPerM2:      p.WeightPerM2,
		PriceBYNMinor:    p.PriceBYNMinor,
		PriceBYNVATMinor: p.PriceBYNVATMinor,
		Description:      p.Description,
		IsActive:         p.IsActive,
		Images:           images,
	}
}

// optionalInt64 больше не нужен: price_byn_vat_minor в запросах не принимается (D-039).

// adminProductRequest — тело POST /api/admin/products (API.md §6.6). Цена — без НДС;
// price_byn_vat_minor в запросе отсутствует (при наличии игнорируется, D-039).
type adminProductRequest struct {
	Name          string  `json:"name"`
	SizeMM        string  `json:"size_mm"`
	PcsPerM2      int     `json:"pcs_per_m2"`
	WeightPerM2   float64 `json:"weight_per_m2"`
	PriceBYNMinor int64   `json:"price_byn_minor"`
	Description   *string `json:"description"`
	IsActive      *bool   `json:"is_active"`
}

func (req adminProductRequest) toInput() domain.ProductInput {
	description := ""
	if req.Description != nil {
		description = *req.Description
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	return domain.ProductInput{
		Name:          req.Name,
		SizeMM:        req.SizeMM,
		PcsPerM2:      req.PcsPerM2,
		WeightPerM2:   req.WeightPerM2,
		PriceBYNMinor: req.PriceBYNMinor,
		Description:   description,
		IsActive:      isActive,
	}
}

// adminProductPatchRequest — частичное обновление (API.md §6.8).
type adminProductPatchRequest struct {
	Name          *string  `json:"name"`
	SizeMM        *string  `json:"size_mm"`
	PcsPerM2      *int     `json:"pcs_per_m2"`
	WeightPerM2   *float64 `json:"weight_per_m2"`
	PriceBYNMinor *int64   `json:"price_byn_minor"`
	Description   *string  `json:"description"`
	IsActive      *bool    `json:"is_active"`
}

func (req adminProductPatchRequest) toPatch() domain.ProductPatch {
	return domain.ProductPatch{
		Name:          req.Name,
		SizeMM:        req.SizeMM,
		PcsPerM2:      req.PcsPerM2,
		WeightPerM2:   req.WeightPerM2,
		PriceBYNMinor: req.PriceBYNMinor,
		Description:   req.Description,
		IsActive:      req.IsActive,
	}
}

// handleAdminDashboard — GET /api/admin/dashboard (API.md §6.4).
func handleAdminDashboard(uc *usecase.AdminDashboardUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stats, err := uc.Stats(r.Context())
		if err != nil {
			slog.Error("dashboard", "error", err)
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
			return
		}
		recent := make([]map[string]any, len(stats.RecentOrders))
		for i, o := range stats.RecentOrders {
			recent[i] = map[string]any{
				"id":            o.ID,
				"order_number":  o.Number,
				"customer_name": o.CustomerName,
				"total_minor":   o.TotalMinor,
				"status":        string(o.Status),
				"created_at":    o.CreatedAt.UTC().Format(time.RFC3339),
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"new_orders":      stats.NewOrders,
			"pending_reviews": stats.PendingReviews,
			"active_products": stats.ActiveProducts,
			"total_orders":    stats.TotalOrders,
			"recent_orders":   recent,
		})
	}
}

// handleAdminProductsList — GET /api/admin/products?page=&per_page=&q=&is_active= (§6.5).
func handleAdminProductsList(uc *usecase.AdminProductUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, perPage, ok := parsePagination(w, r)
		if !ok {
			return
		}
		query := strings.TrimSpace(r.URL.Query().Get("q"))
		if len(query) > 200 {
			query = query[:200]
		}
		var isActive *bool
		if raw := r.URL.Query().Get("is_active"); raw != "" {
			switch raw {
			case "true":
				isActive = boolPtr(true)
			case "false":
				isActive = boolPtr(false)
			default:
				writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные",
					map[string]any{"is_active": "ожидается true или false"})
				return
			}
		}

		products, total, err := uc.List(r.Context(), repository.ProductFilter{
			Query: query, IsActive: isActive, Page: page, PerPage: perPage,
		})
		if err != nil {
			slog.Error("admin products list", "error", err)
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
			return
		}
		items := make([]adminProductDTO, len(products))
		for i, p := range products {
			items[i] = mapAdminProductToDTO(p)
		}
		writeJSON(w, http.StatusOK, paginatedResponse(items, total, page, perPage))
	}
}

// handleAdminProductCreate — POST /api/admin/products (§6.6).
func handleAdminProductCreate(uc *usecase.AdminProductUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req adminProductRequest
		if err := decodeJSONBody(w, r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные запроса", nil)
			return
		}
		product, err := uc.Create(r.Context(), req.toInput())
		if err != nil {
			writeAdminProductError(w, err)
			return
		}
		slog.Info("товар создан", "product_id", product.ID, "admin_id", adminID(r))
		writeJSON(w, http.StatusCreated, mapAdminProductToDTO(*product))
	}
}

// handleAdminProductGet — GET /api/admin/products/{id} (§6.7).
func handleAdminProductGet(uc *usecase.AdminProductUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		product, err := uc.Get(r.Context(), id)
		if err != nil {
			writeAdminProductError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, mapAdminProductToDTO(*product))
	}
}

// handleAdminProductPatch — PATCH /api/admin/products/{id} (§6.8).
func handleAdminProductPatch(uc *usecase.AdminProductUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		var req adminProductPatchRequest
		if err := decodeJSONBody(w, r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные запроса", nil)
			return
		}
		product, err := uc.Update(r.Context(), id, req.toPatch())
		if err != nil {
			writeAdminProductError(w, err)
			return
		}
		slog.Info("товар обновлён", "product_id", product.ID, "admin_id", adminID(r))
		writeJSON(w, http.StatusOK, mapAdminProductToDTO(*product))
	}
}

// handleAdminProductDelete — DELETE /api/admin/products/{id} (§6.9): 409, если товар в заказах.
func handleAdminProductDelete(uc *usecase.AdminProductUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		if err := uc.Delete(r.Context(), id); err != nil {
			writeAdminProductError(w, err)
			return
		}
		slog.Info("товар удалён", "product_id", id, "admin_id", adminID(r))
		w.WriteHeader(http.StatusNoContent)
	}
}

// handleAdminProductImageUpload — POST /api/admin/products/{id}/images (§6.10):
// multipart, файл ≤10 MiB, jpeg/png/webp по сигнатуре, имя uuid.ext.
func handleAdminProductImageUpload(uc *usecase.AdminProductUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		productID, ok := pathID(w, r, "id")
		if !ok {
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, filestore.MaxProductImageBytes+(1<<20))
		if err := r.ParseMultipartForm(4 << 20); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				writeError(w, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE",
					"Размер файла превышает допустимый", map[string]any{"max_bytes": filestore.MaxProductImageBytes})
				return
			}
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректный multipart-запрос", nil)
			return
		}

		file, _, err := r.FormFile("file")
		if err != nil {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Поле file обязательно",
				map[string]any{"file": "Изображение (jpeg/png/webp, ≤10 MiB)"})
			return
		}
		defer file.Close()

		data, err := io.ReadAll(io.LimitReader(file, filestore.MaxProductImageBytes+1))
		if err != nil {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Не удалось прочитать файл", nil)
			return
		}
		if len(data) > filestore.MaxProductImageBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE",
				"Размер файла превышает допустимый", map[string]any{"max_bytes": filestore.MaxProductImageBytes})
			return
		}
		if _, ok := filestore.DetectImageMIME(data); !ok {
			writeError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE",
				"Недопустимый тип файла", map[string]any{"allowed": filestore.AllowedImageMIMEs})
			return
		}

		altText := r.FormValue("alt_text")
		var alt *string
		if strings.TrimSpace(altText) != "" {
			alt = &altText
		}
		var sortOrder *int
		if raw := r.FormValue("sort_order"); raw != "" {
			n, err := strconv.Atoi(raw)
			if err != nil {
				writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные",
					map[string]any{"sort_order": "целое число"})
				return
			}
			sortOrder = &n
		}

		image, err := uc.AddImage(r.Context(), productID, data, alt, sortOrder)
		if err != nil {
			writeAdminProductError(w, err)
			return
		}
		slog.Info("изображение товара добавлено", "product_id", productID, "image_id", image.ID, "admin_id", adminID(r))
		writeJSON(w, http.StatusCreated, productImageDTO{
			ID: image.ID, URL: "/uploads/" + image.FilePath, AltText: image.AltText, SortOrder: image.SortOrder,
		})
	}
}

// handleAdminProductImageDelete — DELETE /api/admin/products/{id}/images/{imageId} (§6.11).
func handleAdminProductImageDelete(uc *usecase.AdminProductUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		productID, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		imageID, ok := pathID(w, r, "imageId")
		if !ok {
			return
		}
		if err := uc.DeleteImage(r.Context(), productID, imageID); err != nil {
			writeAdminProductError(w, err)
			return
		}
		slog.Info("изображение товара удалено", "product_id", productID, "image_id", imageID, "admin_id", adminID(r))
		w.WriteHeader(http.StatusNoContent)
	}
}

// writeAdminProductError — единый маппинг ошибок админ-товаров (§3, §6).
func writeAdminProductError(w http.ResponseWriter, err error) {
	var validationErr *domain.ValidationError
	if errors.As(err, &validationErr) {
		details := make(map[string]any, len(validationErr.Fields))
		for field, message := range validationErr.Fields {
			details[field] = message
		}
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные", details)
		return
	}
	switch {
	case errors.Is(err, repository.ErrProductNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Товар не найден", nil)
	case errors.Is(err, repository.ErrProductUsedInOrders):
		writeError(w, http.StatusConflict, "CONFLICT", "Товар используется в заказах",
			map[string]any{"reason": "product_used_in_orders"})
	case errors.Is(err, filestore.ErrUnsupportedType):
		writeError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE",
			"Недопустимый тип файла", map[string]any{"allowed": filestore.AllowedImageMIMEs})
	default:
		slog.Error("admin products", "error", err)
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
	}
}

// --- общие помощники админ-endpoint'ов ---

func boolPtr(v bool) *bool { return &v }

func pathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректный идентификатор", nil)
		return 0, false
	}
	return id, true
}

// parsePagination читает page/per_page по правилам API.md §1 (страница ≥1, per_page 1…100).
func parsePagination(w http.ResponseWriter, r *http.Request) (page, perPage int, ok bool) {
	page = 1
	if raw := r.URL.Query().Get("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные",
				map[string]any{"page": "целое ≥ 1"})
			return 0, 0, false
		}
		page = n
	}
	perPage = 20
	if raw := r.URL.Query().Get("per_page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 100 {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректные данные",
				map[string]any{"per_page": "целое от 1 до 100"})
			return 0, 0, false
		}
		perPage = n
	}
	return page, perPage, true
}

func paginatedResponse(items any, total, page, perPage int) map[string]any {
	return map[string]any{"items": items, "total": total, "page": page, "per_page": perPage}
}

func adminID(r *http.Request) int64 {
	if admin := adminFromContext(r.Context()); admin != nil {
		return admin.ID
	}
	return 0
}
