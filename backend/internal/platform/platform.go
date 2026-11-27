// Package platform — внешние адаптеры (OSRM, Nominatim) и их порты (D-006, §15).
package platform

import (
	"context"

	"gabbro/backend/internal/domain"
)

// Router — порт расчёта автомобильного маршрута (OSRM, §13.4): расстояние и геометрия
// (encoded polyline) в одном запросе (D-035).
type Router interface {
	Route(ctx context.Context, from, to domain.Coordinates) (domain.RouteResult, error)
}

// Geocoder — порт геокодинга текстового адреса (Nominatim, §13.3).
type Geocoder interface {
	Geocode(ctx context.Context, query string) ([]domain.GeocodeResult, error)
}

// Notifier — порт уведомления администратора о заказе (§18). Реализация — platform/mailer.
type Notifier interface {
	SendOrderNotification(order *domain.Order) error
}

// UnavailableError — внешний сервис недоступен / вернул ошибку / пустой ответ (§15).
// HTTP-маппинг: 502 EXTERNAL_SERVICE_UNAVAILABLE с details {service} (API.md §3).
type UnavailableError struct {
	Service string
	Cause   error
}

func (e *UnavailableError) Error() string {
	return "внешний сервис недоступен: " + e.Service
}

// Unwrap позволяет логировать первопричину (httpapi логирует её, §34).
func (e *UnavailableError) Unwrap() error {
	return e.Cause
}
