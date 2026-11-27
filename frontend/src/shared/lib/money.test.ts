import { afterEach, describe, expect, it, vi } from 'vitest'
import { formatBynFromMinor, formatQuantity, formatWeightKg, grossFromNetMinor } from './money'

afterEach(() => {
  vi.unstubAllEnvs()
})

function norm(value: string): string {
  return value.replace(/\u00A0/g, ' ')
}

describe('formatBynFromMinor', () => {
  it('220000 копеек → «2 200,00 BYN»', () => {
    expect(norm(formatBynFromMinor(220000))).toBe('2 200,00 BYN')
  })

  it('копейки без рубля → «0,00 BYN»', () => {
    expect(formatBynFromMinor(0)).toBe('0,00 BYN')
  })

  it('дробные копейки невозможны (целочисленный ввод)', () => {
    expect(norm(formatBynFromMinor(1))).toBe('0,01 BYN')
    expect(norm(formatBynFromMinor(123456789))).toBe('1 234 567,89 BYN')
  })

  it('отрицательная цена невозможна как входные данные денег, но формат корректен', () => {
    expect(formatBynFromMinor(-100)).toBe('−1,00 BYN')
  })

  it('демо-профиль «Москва»: суффикс «₽», числа те же (D-050)', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')
    expect(norm(formatBynFromMinor(220000))).toBe('2 200,00 ₽')
    expect(norm(formatBynFromMinor(0))).toBe('0,00 ₽')
    expect(formatBynFromMinor(-100)).toBe('−1,00 ₽')
  })
})

describe('grossFromNetMinor — цена с НДС из цены без НДС (D-039)', () => {
  it('совпадает с backend Money.WithVATPercent (seed + 10 %)', () => {
    expect(grossFromNetMinor(220000, 10)).toBe(242000)
    expect(grossFromNetMinor(250000, 10)).toBe(275000)
    expect(grossFromNetMinor(260000, 10)).toBe(286000)
  })

  it('границы: 0 % и 100 %', () => {
    expect(grossFromNetMinor(220000, 0)).toBe(220000)
    expect(grossFromNetMinor(220000, 100)).toBe(440000)
  })

  it('half-up на копейках: 5 +10 % → 6, 4 +10 % → 4', () => {
    expect(grossFromNetMinor(5, 10)).toBe(6)
    expect(grossFromNetMinor(4, 10)).toBe(4)
  })
})

describe('formatWeightKg / formatQuantity', () => {
  it('вес с разделителем', () => {
    expect(norm(formatWeightKg(1537.5))).toBe('1 537,5 кг')
  })

  it('количество', () => {
    expect(norm(formatQuantity(1513))).toBe('1 513 шт')
  })
})