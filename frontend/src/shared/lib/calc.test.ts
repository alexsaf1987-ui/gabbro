import { describe, expect, it } from 'vitest'
import {
  MAX_AREA_M2,
  areaForQuantity,
  calcLineTotalMinor,
  calcPreview,
  calcQuantity,
  calcWeightKg,
  isValidArea,
  isValidAreaWithPrecision,
  parseAreaInput,
} from './calc'

// Контрольные значения — из §11.2/§9 и примера ответа API.md §5.4 (area 12.5, ставка 10 %):
// 80×80×50: pcs=121, weight=123, price_byn_vat_minor=242000 → quantity 1513, weight 1537.5, line 3025000.
const PRODUCT = { pcsPerM2: 121, weightPerM2: 123, priceBynVatMinor: 242000 }

describe('calcQuantity — ceil(area × pcs_per_m2)', () => {
  it('пример §5.4: 12.5 × 121 → 1513', () => {
    expect(calcQuantity(12.5, 121)).toBe(1513)
  })

  it('точное значение не округляется вверх ошибочно', () => {
    expect(calcQuantity(1, 121)).toBe(121)
  })

  it('дробь округляется вверх: 0.5 × 121 = 60.5 → 61', () => {
    expect(calcQuantity(0.5, 121)).toBe(61)
  })

  it('граница: 100000 м²', () => {
    expect(calcQuantity(MAX_AREA_M2, 1)).toBe(100000)
  })
})

describe('calcWeightKg — round_half_up(area × weight_per_m2, 3)', () => {
  it('пример §5.4: 12.5 × 123 → 1537.5', () => {
    expect(calcWeightKg(12.5, 123)).toBe(1537.5)
  })

  it('half-up на 4-м знаке: 0.003 × 123.5 = 0.3705 → 0.371', () => {
    expect(calcWeightKg(0.003, 123.5)).toBe(0.371)
  })

  it('нулевая погрешность не даёт ложных знаков', () => {
    expect(calcWeightKg(1, 123)).toBe(123)
  })
})

describe('calcLineTotalMinor — round_half_up(area × цены единицы с НДС, D-039)', () => {
  it('пример §5.4 с НДС: 12.5 × 242000 → 3025000', () => {
    expect(calcLineTotalMinor(12.5, 242000)).toBe(3025000)
  })

  it('деньги — целые копейки, без float-хвостов', () => {
    expect(calcLineTotalMinor(0.1, 242000)).toBe(24200)
    expect(calcLineTotalMinor(0.001, 242000)).toBe(242)
  })

  it('half-up: 0.003 × 1235 = 3.705 → 4 копейки', () => {
    expect(calcLineTotalMinor(0.003, 1235)).toBe(4)
  })
})

describe('isValidArea / parseAreaInput — инварианты §40', () => {
  it('отрицательная площадь невозможна', () => {
    expect(isValidArea(-1)).toBe(false)
    expect(parseAreaInput('-5')).toBeNull()
  })

  it('нулевая площадь обрабатывается корректно (не принимается)', () => {
    expect(isValidArea(0)).toBe(false)
    expect(parseAreaInput('0')).toBeNull()
  })

  it('NaN/Infinity невозможны', () => {
    expect(isValidArea(Number.NaN)).toBe(false)
    expect(isValidArea(Number.POSITIVE_INFINITY)).toBe(false)
    expect(parseAreaInput('abc')).toBeNull()
    expect(parseAreaInput('1e3')).toBeNull()
  })

  it('верхняя граница 100000 м²', () => {
    expect(isValidArea(100000)).toBe(true)
    expect(isValidArea(100000.001)).toBe(false)
    expect(parseAreaInput('100001')).toBeNull()
  })

  it('не более 3 знаков после запятой', () => {
    expect(parseAreaInput('12.5')).toBe(12.5)
    expect(parseAreaInput('12,5')).toBe(12.5)
    expect(parseAreaInput('12.500')).toBe(12.5)
    expect(parseAreaInput('12.5000')).toBeNull()
    expect(parseAreaInput('')).toBeNull()
  })

  it('isValidAreaWithPrecision — числовая проверка ≤3 знаков (для store)', () => {
    expect(isValidAreaWithPrecision(12.5)).toBe(true)
    expect(isValidAreaWithPrecision(0.001)).toBe(true)
    expect(isValidAreaWithPrecision(12.345)).toBe(true)
    expect(isValidAreaWithPrecision(12.3456)).toBe(false)
    expect(isValidAreaWithPrecision(Number.NaN)).toBe(false)
    expect(isValidAreaWithPrecision(-1)).toBe(false)
  })
})

describe('calcPreview', () => {
  it('невалидная площадь → null', () => {
    expect(calcPreview({ areaM2: -1, ...PRODUCT })).toBeNull()
    expect(calcPreview({ areaM2: 0, ...PRODUCT })).toBeNull()
  })

  it('валидная площадь → полный результат §4 (цена с НДС)', () => {
    const preview = calcPreview({ areaM2: 12.5, ...PRODUCT })
    expect(preview).toEqual({ quantity: 1513, weightKg: 1537.5, lineTotalMinor: 3025000 })
  })
})

describe('areaForQuantity — обратная к calcQuantity (TASK-116, D-009)', () => {
  it('ceil(area × pcs) == quantity для seed-значений 121/81 шт/м²', () => {
    for (const pcs of [121, 81]) {
      for (const quantity of [1, 2, 5, 60, 61, 100, 1513, 10000, 121345]) {
        const area = areaForQuantity(pcs, quantity)
        expect(area).not.toBeNull()
        expect(calcQuantity(area as number, pcs)).toBe(quantity)
      }
    }
  })

  it('1 шт не превращается в 0 м²: площадь > 0 (максимум — минимальные 0.001 м²)', () => {
    // pcs=121: floor(1000/121)=8 → 0.008 м², ceil(0.008×121)=1.
    expect(areaForQuantity(121, 1)).toBe(0.008)
    expect(calcQuantity(0.008, 121)).toBe(1)
    // pcs>1000: floor даёт 0 — берём минимум 0.001 м², количество всё равно 1.
    expect(areaForQuantity(1000, 1)).toBe(0.001)
    expect(areaForQuantity(1000, 2)).toBe(0.002)
    expect(calcQuantity(0.001, 1000)).toBe(1)
  })

  it('quantity ≤ 0, нецелое, pcs < 1 → null (запрет нулевой/отрицательной позиции)', () => {
    expect(areaForQuantity(121, 0)).toBeNull()
    expect(areaForQuantity(121, -1)).toBeNull()
    expect(areaForQuantity(121, 1.5)).toBeNull()
    expect(areaForQuantity(0, 1)).toBeNull()
    expect(areaForQuantity(Number.NaN, 1)).toBeNull()
  })

  it('выход за лимит площади 100000 м² → null (шаг «+» блокируется)', () => {
    expect(areaForQuantity(1000, MAX_AREA_M2 * 1000)).toBe(MAX_AREA_M2)
    expect(areaForQuantity(1000, MAX_AREA_M2 * 1000 + 1)).toBeNull()
  })
})