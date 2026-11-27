package postgres

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// adminProductRepository реализует repository.AdminProductRepository (DATABASE.md §2.3/§2.4).
type adminProductRepository struct {
	pool *pgxpool.Pool
}

// NewAdminProductRepository создаёт админ-репозиторий товаров.
func NewAdminProductRepository(pool *pgxpool.Pool) repository.AdminProductRepository {
	return &adminProductRepository{pool: pool}
}

// List возвращает товары (включая неактивные) с изображениями и общее число записей.
// Фильтры: q — подстрока name/size_mm, is_active; сортировка id ASC; пагинация (§6.5).
func (r *adminProductRepository) List(ctx context.Context, filter repository.ProductFilter) ([]domain.Product, int, error) {
	where := []string{"TRUE"}
	args := []any{}
	if query := strings.TrimSpace(filter.Query); query != "" {
		args = append(args, "%"+query+"%")
		where = append(where, fmt.Sprintf("(p.name ILIKE $%d OR p.size_mm ILIKE $%d)", len(args), len(args)))
	}
	if filter.IsActive != nil {
		args = append(args, *filter.IsActive)
		where = append(where, fmt.Sprintf("p.is_active = $%d", len(args)))
	}
	whereSQL := "WHERE " + strings.Join(where, " AND ")

	var total int
	if err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM products p `+whereSQL, args...,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count admin products: %w", err)
	}

	args = append(args, filter.PerPage, (filter.Page-1)*filter.PerPage)
	rows, err := r.pool.Query(ctx, `
		SELECT
			p.id, p.name, p.size_mm, p.pcs_per_m2, p.weight_per_m2,
			p.price_byn_minor, p.description, p.is_active,
			pi.id, pi.file_path, pi.mime_type, pi.size_bytes, pi.alt_text, pi.sort_order
		FROM products p
		LEFT JOIN product_images pi ON pi.product_id = p.id
		`+whereSQL+`
		ORDER BY p.id ASC, pi.sort_order ASC, pi.id ASC
		LIMIT $`+strconv.Itoa(len(args)-1)+` OFFSET $`+strconv.Itoa(len(args)),
		args...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list admin products: %w", err)
	}
	defer rows.Close()

	products, err := scanProducts(rows)
	if err != nil {
		return nil, 0, err
	}
	return products, total, nil
}

// Create создаёт товар и заполняет ID.
func (r *adminProductRepository) Create(ctx context.Context, product *domain.Product) error {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO products (
			name, size_mm, pcs_per_m2, weight_per_m2,
			price_byn_minor, description, is_active
		)
		VALUES ($1::varchar(200), $2::varchar(50), $3::integer, $4::numeric(12,3),
			$5::bigint, $6::text, $7::boolean)
		RETURNING id
	`,
		strings.TrimSpace(product.Name), strings.TrimSpace(product.SizeMM), product.PcsPerM2,
		product.WeightPerM2, product.PriceBYNMinor,
		product.Description, product.IsActive,
	).Scan(&product.ID)
	if err != nil {
		return fmt.Errorf("create admin product: %w", err)
	}
	return nil
}

// Update обновляет редактируемые поля (§6.8); ErrProductNotFound — если товара нет.
func (r *adminProductRepository) Update(ctx context.Context, product *domain.Product) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE products SET
			name = $1::varchar(200), size_mm = $2::varchar(50), pcs_per_m2 = $3::integer,
			weight_per_m2 = $4::numeric(12,3), price_byn_minor = $5::bigint,
			description = $6::text, is_active = $7::boolean
		WHERE id = $8::bigint
	`,
		strings.TrimSpace(product.Name), strings.TrimSpace(product.SizeMM), product.PcsPerM2,
		product.WeightPerM2, product.PriceBYNMinor,
		product.Description, product.IsActive, product.ID,
	)
	if err != nil {
		return fmt.Errorf("update admin product: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return repository.ErrProductNotFound
	}
	return nil
}

// Delete удаляет товар; изображения удаляются каскадно (файлы — best-effort на уровень выше).
// FK orders.order_items.product_id (ON DELETE RESTRICT, DATABASE.md §7) → ErrProductUsedInOrders.
func (r *adminProductRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM products WHERE id = $1::bigint`, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return repository.ErrProductUsedInOrders
		}
		return fmt.Errorf("delete admin product: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return repository.ErrProductNotFound
	}
	return nil
}

// AddImage вставляет изображение товара; ErrProductNotFound — если товара нет (FK 23503).
func (r *adminProductRepository) AddImage(ctx context.Context, productID int64, image *domain.ProductImage) error {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO product_images (product_id, file_path, mime_type, size_bytes, alt_text, sort_order)
		VALUES ($1::bigint, $2::varchar(300), $3::varchar(100), $4::integer, $5::varchar(200), $6::integer)
		RETURNING id
	`,
		productID, image.FilePath, image.MimeType, image.SizeBytes, image.AltText, image.SortOrder,
	).Scan(&image.ID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return repository.ErrProductNotFound
		}
		return fmt.Errorf("add product image: %w", err)
	}
	return nil
}

// DeleteImage удаляет запись изображения и возвращает её (для best-effort удаления файла);
// nil, nil — изображение не найдено.
func (r *adminProductRepository) DeleteImage(ctx context.Context, productID, imageID int64) (*domain.ProductImage, error) {
	var image domain.ProductImage
	err := r.pool.QueryRow(ctx, `
		DELETE FROM product_images
		WHERE id = $1::bigint AND product_id = $2::bigint
		RETURNING id, file_path, mime_type, size_bytes, alt_text, sort_order
	`, imageID, productID).Scan(
		&image.ID, &image.FilePath, &image.MimeType, &image.SizeBytes, &image.AltText, &image.SortOrder,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("delete product image: %w", err)
	}
	return &image, nil
}
