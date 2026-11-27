package usecase

import "context"

// VATRateProvider — источник ставки НДС для серверных расчётов и вычисления цены
// покупателя (настройка vat_rate_percent, целое 0…100; D-039). Реализуется
// usecase.AdminSettingsUsecase; потребители (Products/Cart/AdminProduct) получают её
// через конструкторы. Ошибка провайдера — 500 (настройки обязаны быть валидны, §21).
type VATRateProvider interface {
	VATRatePercent(ctx context.Context) (int64, error)
}
