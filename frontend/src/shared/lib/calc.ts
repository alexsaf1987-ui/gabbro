// Превью-расчёты каталога (docs/API.md §4, D-039). Источник истины — backend (D-004):
// здесь только предварительные значения для пользователя, без хранения денег во float.
// Цена единицы — цена покупателя С НДС (price_byn_vat_minor).

export const MAX_AREA_M2 = 100000
export const AREA_DECIMALS = 3

export interface PreviewInput {
  areaM2: number
  pcsPerM2: number
  weightPerM2: number
  /** Цена единицы с НДС, копейки BYN (price_byn_vat_minor с сервера — D-039). */
  priceBynVatMinor: number
}

export interface PreviewResult {
  quantity: number
  weightKg: number
  /** Цена позиции, копейки BYN (за 1 м² × площадь). */
  lineTotalMinor: number
}

export function isValidArea(areaM2: number): boolean {
  return Number.isFinite(areaM2) && areaM2 > 0 && areaM2 <= MAX_AREA_M2
}

/** Площадь с точностью до 3 знаков (числовое значение, без строкового парсинга). */
export function isValidAreaWithPrecision(areaM2: number): boolean {
  return isValidArea(areaM2) && Math.abs(areaM2 * 1000 - Math.round(areaM2 * 1000)) < 1e-6
}

/** Округление half-up (0.5 вверх) для неотрицательных: floor((2n + d) / 2d). */
function divRoundHalfUp(numerator: number, denominator: number): number {
  return Math.floor((2 * numerator + denominator) / (2 * denominator))
}

/** Площадь с точностью до 3 знаков → целые тысячные доли (без потери точности). */
function areaToMilli(areaM2: number): number {
  return Math.round(areaM2 * 1000)
}

/** Площадь (м²) для заданного количества плитки (шт) — обратная к calcQuantity (TASK-116/D-009):
 *  `area = floor(quantity × 1000 / pcs_per_m2) / 1000` (минимум 0.001 м²). Округление вниз
 *  гарантирует `ceil(area × pcs) == quantity` при pcs ≤ 1000 — шаг «±1 шт» не «перескакивает».
 *  null — quantity не целое/≤ 0, pcs < 1 или площадь выходит за лимиты §40. */
export function areaForQuantity(pcsPerM2: number, quantity: number): number | null {
  if (!Number.isInteger(quantity) || quantity < 1) return null
  if (!Number.isFinite(pcsPerM2) || pcsPerM2 < 1) return null
  const milli = Math.max(Math.floor((quantity * 1000) / pcsPerM2), 1)
  const areaM2 = milli / 1000
  return isValidAreaWithPrecision(areaM2) ? areaM2 : null
}

/** quantity = ceil(area × pcs_per_m2) — штук. */
export function calcQuantity(areaM2: number, pcsPerM2: number): number {
  return Math.floor((areaToMilli(areaM2) * pcsPerM2 + 999) / 1000)
}

/** weight_kg = round_half_up(area × weight_per_m2, 3) — кг. */
export function calcWeightKg(areaM2: number, weightPerM2: number): number {
  const weightMilli = Math.round(weightPerM2 * 1000)
  return divRoundHalfUp(areaToMilli(areaM2) * weightMilli, 1000) / 1000
}

/** line_total_minor = round_half_up(area × unit_price_minor) — цена единицы С НДС (D-039). */
export function calcLineTotalMinor(areaM2: number, unitPriceMinor: number): number {
  return divRoundHalfUp(areaToMilli(areaM2) * unitPriceMinor, 1000)
}

/** Полный превью-расчёт позиции; null — невалидная площадь. */
export function calcPreview(input: PreviewInput): PreviewResult | null {
  if (!isValidArea(input.areaM2)) return null
  return {
    quantity: calcQuantity(input.areaM2, input.pcsPerM2),
    weightKg: calcWeightKg(input.areaM2, input.weightPerM2),
    lineTotalMinor: calcLineTotalMinor(input.areaM2, input.priceBynVatMinor),
  }
}

/** Разбор пользовательского ввода площади: запятая/точка, ≤3 знаков, >0 и ≤100000. */
export function parseAreaInput(raw: string): number | null {
  const normalized = raw.trim().replace(',', '.')
  if (normalized === '') return null
  if (!/^\d+(\.\d{1,3})?$/.test(normalized)) return null
  const value = Number(normalized)
  return isValidArea(value) ? value : null
}
