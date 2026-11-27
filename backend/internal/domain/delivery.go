package domain

import (
	"fmt"
	"math"
)

// Coordinates — координаты точки (WGS84). Валидность — API.md §9/§13.4.
type Coordinates struct {
	Lat float64
	Lon float64
}

// IsValid — координаты конечны и в допустимых диапазонах: lat −90…90, lon −180…180 (§9).
func (c Coordinates) IsValid() bool {
	if math.IsNaN(c.Lat) || math.IsInf(c.Lat, 0) || math.IsNaN(c.Lon) || math.IsInf(c.Lon, 0) {
		return false
	}
	return c.Lat >= -90 && c.Lat <= 90 && c.Lon >= -180 && c.Lon <= 180
}

// GeocodeResult — результат геокодинга адреса (Nominatim, §13.3).
type GeocodeResult struct {
	DisplayName string
	Lat         float64
	Lon         float64
}

// DeliveryTariff — тариф доставки (§14, DATABASE.md §2.9).
type DeliveryTariff struct {
	ID             int64
	Name           string
	MaxWeightKg    float64
	BaseRateMinor  int64
	PerKmRateMinor int64
	IsActive       bool
	SortOrder      int
}

// RouteResult — маршрут склад → точка Б: расстояние и encoded polyline (OSRM, D-035).
// Геометрия нужна только для отображения на карте и не хранится в БД/заказе (D-035).
type RouteResult struct {
	DistanceMeters float64
	// Geometry — encoded polyline (precision 5); пустая — геометрии нет.
	Geometry string
}

// DeliveryQuote — результат серверного расчёта доставки (API.md §5.4).
type DeliveryQuote struct {
	Cart               *CartSummary
	DistanceKm         float64
	Tariff             DeliveryTariff
	DeliveryTotalMinor int64
	// RouteGeometry — encoded polyline склад → точка Б (аддитивное поле §5.4, D-035).
	RouteGeometry string
}

// TotalMinor — итог заказа: товары + доставка (§4).
func (q *DeliveryQuote) TotalMinor() int64 {
	return q.Cart.ProductsTotalMinor + q.DeliveryTotalMinor
}

// OverweightError — вес превышает грузоподъёмность всех активных тарифов (§14).
// HTTP-маппинг: 422 OVERWEIGHT с details {total_weight_kg, max_weight_kg} (API.md §3).
type OverweightError struct {
	TotalWeightKg float64
	MaxWeightKg   float64
}

func (e *OverweightError) Error() string {
	return fmt.Sprintf("вес %.3f кг превышает максимальную грузоподъёмность %.1f кг", e.TotalWeightKg, e.MaxWeightKg)
}

// SelectTariff выбирает минимальный подходящий активный тариф с max_weight_kg ≥ weightKg;
// при равенстве — меньший sort_order, затем меньший id (§4). false — подходящих нет.
func SelectTariff(tariffs []DeliveryTariff, weightKg float64) (*DeliveryTariff, bool) {
	weightMilli := int64(math.Round(weightKg * weightScale))
	var best *DeliveryTariff
	var bestMilli int64
	for i := range tariffs {
		t := tariffs[i]
		if !t.IsActive {
			continue
		}
		maxMilli := int64(math.Round(t.MaxWeightKg * weightScale))
		if maxMilli < weightMilli {
			continue
		}
		better := best == nil ||
			maxMilli < bestMilli ||
			(maxMilli == bestMilli && t.SortOrder < best.SortOrder) ||
			(maxMilli == bestMilli && t.SortOrder == best.SortOrder && t.ID < best.ID)
		if better {
			candidate := t
			best = &candidate
			bestMilli = maxMilli
		}
	}
	return best, best != nil
}

// MaxTariffWeight — максимальная грузоподъёмность среди активных тарифов; 0, если активных нет.
// Используется в details ошибки OVERWEIGHT (API.md §3).
func MaxTariffWeight(tariffs []DeliveryTariff) float64 {
	var maxWeight float64
	for _, t := range tariffs {
		if t.IsActive && t.MaxWeightKg > maxWeight {
			maxWeight = t.MaxWeightKg
		}
	}
	return maxWeight
}

// DistanceCentiKm переводит метры в сотые доли километра с округлением half-up:
// distance_km = round_half_up(m / 1000, 2) ⇔ centiKm = round_half_up(m / 10) (§4).
// Отрицательное/NaN/Inf → -1 (невалидный маршрут).
func DistanceCentiKm(meters float64) int64 {
	if math.IsNaN(meters) || math.IsInf(meters, 0) || meters < 0 {
		return -1
	}
	return halfUp(meters / 10)
}

// CalcDeliveryTotalMinor считает стоимость доставки по формулам §4 на целочисленной арифметике:
// delivery_total_minor = base_rate_minor + round_half_up(per_km_rate_minor × centiKm / 100).
func CalcDeliveryTotalMinor(baseRateMinor, perKmRateMinor, centiKm int64) int64 {
	if centiKm < 0 {
		centiKm = 0
	}
	kmPart := NewFromMinor(perKmRateMinor).MultiplyFraction(centiKm, 100)
	return NewFromMinor(baseRateMinor).Add(kmPart).Minor()
}
