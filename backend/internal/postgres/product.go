// Package postgres — адаптеры PostgreSQL для портов repository.
package postgres

import (
	"context"
	"fmt"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// productRepository реализует repository.ProductRepository.
type productRepository struct {
	pool *pgxpool.Pool
}

// NewProductRepository создаёт репозиторий товаров.
func NewProductRepository(pool *pgxpool.Pool) repository.ProductRepository {
	return &productRepository{pool: pool}
}

// ListActive возвращает активные товары с изображениями, сортировка id ASC (API.md §5.2).
func (r *productRepository) ListActive(ctx context.Context) ([]domain.Product, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			p.id, p.name, p.size_mm, p.pcs_per_m2, p.weight_per_m2,
			p.price_byn_minor, p.description, p.is_active,
			pi.id, pi.file_path, pi.mime_type, pi.size_bytes, pi.alt_text, pi.sort_order
		FROM products p
		LEFT JOIN product_images pi ON pi.product_id = p.id
		WHERE p.is_active = TRUE
		ORDER BY p.id ASC, pi.sort_order ASC, pi.id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list active products: %w", err)
	}
	defer rows.Close()

	return scanProducts(rows)
}

// GetByID возвращает товар по ID (включая неактивный для админки; публичный API фильтрует выше).
// Для публичного API проверяется is_active в usecase/handler.
func (r *productRepository) GetByID(ctx context.Context, id int64) (*domain.Product, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			p.id, p.name, p.size_mm, p.pcs_per_m2, p.weight_per_m2,
			p.price_byn_minor, p.description, p.is_active,
			pi.id, pi.file_path, pi.mime_type, pi.size_bytes, pi.alt_text, pi.sort_order
		FROM products p
		LEFT JOIN product_images pi ON pi.product_id = p.id
		WHERE p.id = $1
		ORDER BY pi.sort_order ASC, pi.id ASC
	`, id)
	if err != nil {
		return nil, fmt.Errorf("get product by id: %w", err)
	}
	defer rows.Close()

	products, err := scanProducts(rows)
	if err != nil {
		return nil, err
	}
	if len(products) == 0 {
		return nil, nil
	}
	return &products[0], nil
}

// GetByIDs возвращает товары по списку ID одним запросом (включая неактивные;
// фильтрация is_active — в usecase, API.md §5.4). Пустой список → пустой результат.
func (r *productRepository) GetByIDs(ctx context.Context, ids []int64) ([]domain.Product, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT
			p.id, p.name, p.size_mm, p.pcs_per_m2, p.weight_per_m2,
			p.price_byn_minor, p.description, p.is_active,
			pi.id, pi.file_path, pi.mime_type, pi.size_bytes, pi.alt_text, pi.sort_order
		FROM products p
		LEFT JOIN product_images pi ON pi.product_id = p.id
		WHERE p.id = ANY($1::bigint[])
		ORDER BY p.id ASC, pi.sort_order ASC, pi.id ASC
	`, ids)
	if err != nil {
		return nil, fmt.Errorf("get products by ids: %w", err)
	}
	defer rows.Close()

	return scanProducts(rows)
}

func scanProducts(rows pgx.Rows) ([]domain.Product, error) {
	var products []domain.Product
	var currentID int64
	var currentIdx int = -1

	for rows.Next() {
		var p domain.Product
		var img domain.ProductImage
		var altText *string
		var imgID *int64
		var filePath, mimeType *string
		var sizeBytes *int
		var sortOrder *int

		err := rows.Scan(
			&p.ID, &p.Name, &p.SizeMM, &p.PcsPerM2, &p.WeightPerM2,
			&p.PriceBYNMinor, &p.Description, &p.IsActive,
			&imgID, &filePath, &mimeType, &sizeBytes, &altText, &sortOrder,
		)
		if err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}

		if imgID != nil {
			img.ID = *imgID
			img.FilePath = *filePath
			img.MimeType = *mimeType
			img.SizeBytes = *sizeBytes
			img.AltText = altText
			img.SortOrder = *sortOrder
		}

		if p.ID != currentID {
			currentID = p.ID
			if imgID != nil {
				p.Images = []domain.ProductImage{img}
			}
			products = append(products, p)
			currentIdx = len(products) - 1
		} else if imgID != nil {
			products[currentIdx].Images = append(products[currentIdx].Images, img)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return products, nil
}
