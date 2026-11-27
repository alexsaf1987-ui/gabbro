// Package domain содержит сущности и value-типы без внешних зависимостей.
package domain

import "math"

// Money — денежная сумма в минимальных единицах (копейки BYN).
// float64 для хранения денег запрещён (§3, D-003).
type Money struct {
	minor int64
}

// NewFromMinor создаёт Money из целых копеек.
func NewFromMinor(minor int64) Money {
	return Money{minor: minor}
}

// Minor возвращает сумму в копейках.
func (m Money) Minor() int64 {
	return m.minor
}

// Add складывает две суммы.
func (m Money) Add(o Money) Money {
	return Money{minor: m.minor + o.minor}
}

// HalfUpMultiply умножает сумму на float64-коэффициент с округлением half-up до целых копеек.
// Используется для area × price_byn_minor (§4).
func (m Money) HalfUpMultiply(factor float64) Money {
	return Money{minor: halfUp(float64(m.minor) * factor)}
}

// MultiplyFraction умножает сумму на дробь num/den (den > 0) с округлением half-up до копейки.
// Целочисленная арифметика без float64: floor((2·minor·num + den) / (2·den)) — точный аналог
// клиентского divRoundHalfUp (§4, D-004). Для неотрицательных сумм (цены в проекте ≥ 0).
func (m Money) MultiplyFraction(num, den int64) Money {
	if den <= 0 {
		return m
	}
	return Money{minor: (2*m.minor*num + den) / (2 * den)}
}

// WithVATPercent увеличивает сумму на ставку НДС percent (целое 0…100) с округлением
// half-up до копейки: minor × (100 + percent) / 100 (§4, D-039). Ставка 0 возвращает сумму без изменений.
func (m Money) WithVATPercent(percent int64) Money {
	return m.MultiplyFraction(100+percent, 100)
}

// Equal сравнивает две суммы.
func (m Money) Equal(o Money) bool {
	return m.minor == o.minor
}

// halfUp округляет положительное или отрицательное число до ближайшего целого,
// 0.5 в сторону от нуля.
func halfUp(v float64) int64 {
	if v >= 0 {
		return int64(math.Floor(v + 0.5))
	}
	return int64(math.Ceil(v - 0.5))
}
