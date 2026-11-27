package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/usecase"
)

// handleHealth — GET /api/health (docs/API.md §5.1).
func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// productImageDTO — DTO для изображения товара.
type productImageDTO struct {
	ID        int64   `json:"id"`
	URL       string  `json:"url"`
	AltText   *string `json:"alt_text"`
	SortOrder int     `json:"sort_order"`
}

// productDTO — DTO для товара (API.md §5.2): price_byn_minor — цена без НДС,
// price_byn_vat_minor — вычисленная цена покупателя (всегда число, D-039).
type productDTO struct {
	ID               int64             `json:"id"`
	Name             string            `json:"name"`
	SizeMM           string            `json:"size_mm"`
	PcsPerM2         int               `json:"pcs_per_m2"`
	WeightPerM2      float64           `json:"weight_per_m2"`
	PriceBYNMinor    int64             `json:"price_byn_minor"`
	PriceBYNVATMinor int64             `json:"price_byn_vat_minor"`
	Description      string            `json:"description"`
	Images           []productImageDTO `json:"images"`
}

func mapProductToDTO(p domain.Product) productDTO {
	images := make([]productImageDTO, len(p.Images))
	for i, img := range p.Images {
		images[i] = productImageDTO{
			ID:        img.ID,
			URL:       "/uploads/" + img.FilePath,
			AltText:   img.AltText,
			SortOrder: img.SortOrder,
		}
	}
	return productDTO{
		ID:               p.ID,
		Name:             p.Name,
		SizeMM:           p.SizeMM,
		PcsPerM2:         p.PcsPerM2,
		WeightPerM2:      p.WeightPerM2,
		PriceBYNMinor:    p.PriceBYNMinor,
		PriceBYNVATMinor: p.PriceBYNVATMinor,
		Description:      p.Description,
		Images:           images,
	}
}

// handleListProducts — GET /api/products (API.md §5.2).
func handleListProducts(uc *usecase.ProductUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		products, err := uc.ListActive(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
			return
		}
		items := make([]productDTO, len(products))
		for i, p := range products {
			items[i] = mapProductToDTO(p)
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	}
}

// handleGetProduct — GET /api/products/{id} (API.md §5.3).
func handleGetProduct(uc *usecase.ProductUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Некорректный идентификатор товара", nil)
			return
		}
		product, err := uc.GetPublic(r.Context(), id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка", nil)
			return
		}
		if product == nil {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "Товар не найден", nil)
			return
		}
		writeJSON(w, http.StatusOK, mapProductToDTO(*product))
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
