// Package repository определяет порты (интерфейсы) доступа к данным.
package repository

import (
	"context"
	"errors"

	"gabbro/backend/internal/domain"
)

// ErrProductNotFound — товар не существует (404).
var ErrProductNotFound = errors.New("товар не найден")

// ErrProductUsedInOrders — товар входит в заказы: удаление запрещено (409, DATABASE.md §7).
var ErrProductUsedInOrders = errors.New("товар используется в заказах")

// ProductFilter — параметры админ-списка товаров (API.md §6.5).
type ProductFilter struct {
	Query    string
	IsActive *bool
	Page     int
	PerPage  int
}

// ProductRepository — порт для работы с товарами.
type ProductRepository interface {
	ListActive(ctx context.Context) ([]domain.Product, error)
	GetByID(ctx context.Context, id int64) (*domain.Product, error)
	// GetByIDs возвращает товары по списку ID (включая неактивные; фильтрация — в usecase).
	GetByIDs(ctx context.Context, ids []int64) ([]domain.Product, error)
}

// AdminProductRepository — порт админ-управления товарами (§21, API.md §6.5–6.11).
type AdminProductRepository interface {
	// List возвращает товары (включая неактивные) с изображениями и общее число записей.
	List(ctx context.Context, filter ProductFilter) ([]domain.Product, int, error)
	// Create создаёт товар, заполняет ID.
	Create(ctx context.Context, product *domain.Product) error
	// Update обновляет редактируемые поля; ErrProductNotFound — если товара нет.
	Update(ctx context.Context, product *domain.Product) error
	// Delete удаляет товар (каскадно images); ErrProductUsedInOrders — если он в заказах.
	Delete(ctx context.Context, id int64) error
	// AddImage добавляет изображение товара; ErrProductNotFound — если товара нет.
	AddImage(ctx context.Context, productID int64, image *domain.ProductImage) error
	// DeleteImage удаляет запись изображения товара и возвращает её (для удаления файла),
	// nil — если изображение не найдено.
	DeleteImage(ctx context.Context, productID, imageID int64) (*domain.ProductImage, error)
}
