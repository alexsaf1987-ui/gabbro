// Форматирование денег/чисел для отображения. Деньги — целые копейки BYN;
// формат — только представление, арифметика по деньгам — на сервере (D-004, D-009).
// Демо-профиль «Москва» (D-050): суффикс «₽» вместо «BYN» — только символ, числа не меняются.
import { moneySuffix } from '../content/market'

const numberFormat = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 3 })

/**
 * grossFromNetMinor — цена с НДС из цены без НДС: round_half_up(net × (100 + percent) / 100).
 * Целочисленно, half-up до копейки — та же формула, что на сервере
 * (`Money.WithVATPercent`, D-039/D-003); percent — целое 0…100.
 */
export function grossFromNetMinor(netMinor: number, percent: number): number {
  return Math.floor((2 * netMinor * (100 + percent) + 100) / 200)
}

/** 220000 → «2 200,00 BYN» (демо-профиль «Москва»: «2 200,00 ₽»). Без float-арифметики. */
export function formatBynFromMinor(minor: number): string {
  const value = Math.trunc(minor)
  const sign = value < 0 ? '−' : ''
  const abs = Math.abs(value)
  const rubles = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 0 }).format(Math.floor(abs / 100))
  const kopecks = String(abs % 100).padStart(2, '0')
  return `${sign}${rubles},${kopecks}${moneySuffix()}`
}

export function formatWeightKg(weightKg: number): string {
  return `${numberFormat.format(weightKg)} кг`
}

export function formatAreaM2(areaM2: number): string {
  return `${numberFormat.format(areaM2)} м²`
}

export function formatQuantity(quantity: number): string {
  return `${new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 0 }).format(quantity)} шт`
}
