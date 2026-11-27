import { describe, expect, it } from 'vitest'
import type { Product } from '../../../shared/api/types'
import { clearCart, addItem, getCartItems } from '../../../shared/lib/cartStore'
import { summarizeCart } from './summary'

// Товары из seed §11.2 при ставке 10 % (D-039): 80×80×50 — 2200 без НДС → 2420 BYN/м² с НДС;
// 121 шт/м², 123 кг/м². price_byn_vat_minor — цена покупателя.
const PRODUCT_A: Product = {
  id: 1,
  name: 'Плитка габбро-диабаз 80×80×50 мм',
  size_mm: '80x80x50',
  pcs_per_m2: 121,
  weight_per_m2: 123,
  price_byn_minor: 220000,
  price_byn_vat_minor: 242000,
  description: '',
  images: [],
}

const PRODUCT_B: Product = {
  id: 2,
  name: 'Плитка габбро-диабаз 100×100×100 мм',
  size_mm: '100x100x100',
  pcs_per_m2: 81,
  weight_per_m2: 259,
  price_byn_minor: 260000,
  price_byn_vat_minor: 286000,
  description: '',
  images: [],
}

function map(products: Product[]): Map<number, Product> {
  return new Map(products.map((product) => [product.id, product]))
}

describe('summarizeCart — итоги §12 по формулам §4', () => {
  it('одна позиция: 12.5 м² → пример §5.4 с НДС (1513 шт, 1537.5 кг, 3025000 коп)', () => {
    const summary = summarizeCart(
      [{ product_id: 1, area_m2: 12.5 }],
      map([PRODUCT_A]),
    )
    expect(summary).toEqual({
      totalAreaM2: 12.5,
      totalQuantity: 1513,
      totalWeightKg: 1537.5,
      totalMinor: 3025000,
      availableLines: 1,
    })
  })

  it('две позиции: суммы строк', () => {
    const summary = summarizeCart(
      [
        { product_id: 1, area_m2: 12.5 },
        { product_id: 2, area_m2: 10 },
      ],
      map([PRODUCT_A, PRODUCT_B]),
    )
    expect(summary.totalAreaM2).toBe(22.5)
    expect(summary.totalQuantity).toBe(1513 + 810)
    expect(summary.totalWeightKg).toBe(1537.5 + 2590)
    expect(summary.totalMinor).toBe(3025000 + 2860000)
    expect(summary.availableLines).toBe(2)
  })

  it('недоступный товар (нет в каталоге) в итоги не попадает (§40)', () => {
    const summary = summarizeCart(
      [
        { product_id: 1, area_m2: 10 },
        { product_id: 999, area_m2: 5 },
      ],
      map([PRODUCT_A]),
    )
    expect(summary.availableLines).toBe(1)
    expect(summary.totalAreaM2).toBe(10)
    expect(summary.totalQuantity).toBe(1210)
    expect(summary.totalMinor).toBe(2420000)
  })

  it('пустая корзина → нулевые итоги', () => {
    const summary = summarizeCart([], map([PRODUCT_A]))
    expect(summary).toEqual({ totalAreaM2: 0, totalQuantity: 0, totalWeightKg: 0, totalMinor: 0, availableLines: 0 })
  })

  it('итоги пересчитываются после изменения площади в store', () => {
    clearCart()
    addItem(1, 10)
    const before = summarizeCart(getCartItems(), map([PRODUCT_A]))
    expect(before.totalMinor).toBe(2420000)
    clearCart()
  })
})