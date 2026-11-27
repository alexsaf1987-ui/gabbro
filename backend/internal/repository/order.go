package repository

import (
	"context"
	"errors"
	"time"

	"gabbro/backend/internal/domain"
)

// ErrOrderNumberCollision — нарушение UNIQUE(orders.order_number) (DATABASE.md §2.5).
// Usecase пересоздаёт номер и повторяет сохранение (API.md §5.5: «retry при коллизии»).
var ErrOrderNumberCollision = errors.New("коллизия номера заказа")

// ErrOrderNotFound — заказ не существует (404, API.md §6.12–6.14).
var ErrOrderNotFound = errors.New("заказ не найден")

// OrderRepository — порт персистентности заказов (§17, DATABASE.md §2.5/§2.6).
type OrderRepository interface {
	// Create сохраняет заказ и его позиции (снапшот) одной транзакцией.
	// Заполняет order.ID, order.CreatedAt, order.UpdatedAt. При коллизии order_number
	// транзакция откатывается и возвращается ErrOrderNumberCollision.
	Create(ctx context.Context, order *domain.Order) error
	// GetByID возвращает заказ с позициями; nil, nil — если не найден.
	GetByID(ctx context.Context, id int64) (*domain.Order, error)
	// GetByNumber возвращает заказ с позициями по номеру; nil, nil — если не найден.
	GetByNumber(ctx context.Context, number string) (*domain.Order, error)
}

// OrderFilter — параметры админ-списка заказов (API.md §6.12).
type OrderFilter struct {
	Status  string // пусто — без фильтра; иначе один из статусов §7
	Query   string
	Page    int
	PerPage int
}

// AdminOrderRepository — порт админ-заказов (§21, API.md §6.12–6.14).
type AdminOrderRepository interface {
	// List возвращает краткие строки заказов (created_at DESC) и общее число записей.
	List(ctx context.Context, filter OrderFilter) ([]domain.OrderSummary, int, error)
	// UpdateStatus меняет статус и возвращает новый updated_at; ErrOrderNotFound — если заказа нет.
	// При переходе в cancelled прежний статус сохраняется в orders.cancelled_from (D-040),
	// при остальных переходах колонка остаётся прежней (не заполняется).
	UpdateStatus(ctx context.Context, id int64, status domain.OrderStatus) (time.Time, error)
	// Restore возвращает отменённый заказ в target и очищает cancelled_from (D-040),
	// возвращая новый updated_at; ErrOrderNotFound — если заказа нет.
	Restore(ctx context.Context, id int64, target domain.OrderStatus) (time.Time, error)
}
