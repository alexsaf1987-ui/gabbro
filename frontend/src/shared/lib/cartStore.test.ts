import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import {
  CART_STORAGE_KEY,
  MAX_CART_ITEMS,
  addItem,
  clearCart,
  getCartItems,
  removeItem,
  setArea,
  subscribeCart,
  useCartItems,
} from './cartStore'

beforeEach(() => {
  window.localStorage.clear()
  clearCart()
})

describe('cartStore — операции §12', () => {
  it('addItem добавляет позицию {product_id, area_m2}', () => {
    addItem(1, 12.5)
    expect(getCartItems()).toEqual([{ product_id: 1, area_m2: 12.5 }])
  })

  it('повторное addItem того же товара заменяет площадь', () => {
    addItem(1, 10)
    addItem(1, 12.5)
    expect(getCartItems()).toEqual([{ product_id: 1, area_m2: 12.5 }])
  })

  it('setArea обновляет площадь; неизвестный товар игнорируется', () => {
    addItem(1, 10)
    setArea(1, 13.25)
    expect(getCartItems()).toEqual([{ product_id: 1, area_m2: 13.25 }])
    setArea(999, 5)
    expect(getCartItems()).toEqual([{ product_id: 1, area_m2: 13.25 }])
  })

  it('removeItem и clearCart', () => {
    addItem(1, 10)
    addItem(2, 20)
    removeItem(1)
    expect(getCartItems()).toEqual([{ product_id: 2, area_m2: 20 }])
    clearCart()
    expect(getCartItems()).toEqual([])
  })

  it('невалидная площадь не попадает в корзину (§40: 0/отрицательная/NaN/Infinity/>100000)', () => {
    addItem(1, 0)
    addItem(1, -5)
    addItem(1, Number.NaN)
    addItem(1, Number.POSITIVE_INFINITY)
    addItem(1, 100000.001)
    addItem(1, 12.3456)
    expect(getCartItems()).toEqual([])
    expect(window.localStorage.getItem(CART_STORAGE_KEY)).toBe('[]')
  })

  it('нецелый/нулевой product_id игнорируется', () => {
    addItem(1.5, 5)
    addItem(0, 5)
    expect(getCartItems()).toEqual([])
  })

  it('лимит 50 позиций (контракт §5.4)', () => {
    for (let id = 1; id <= 60; id++) addItem(id, 1)
    expect(getCartItems()).toHaveLength(MAX_CART_ITEMS)
  })
})

describe('cartStore — персистентность и синхронизация', () => {
  it('состояние пишется в localStorage при каждой мутации', () => {
    addItem(1, 12.5)
    const stored = JSON.parse(window.localStorage.getItem(CART_STORAGE_KEY) ?? '')
    expect(stored).toEqual([{ product_id: 1, area_m2: 12.5 }])
  })

  it('восстановление из localStorage отбрасывает мусор и лишние записи', () => {
    window.localStorage.setItem(
      CART_STORAGE_KEY,
      JSON.stringify([
        { product_id: 1, area_m2: 12.5 },
        { product_id: 2, area_m2: -1 },
        { product_id: 3, area_m2: 'abc' },
        { product_id: 0, area_m2: 5 },
        null,
        { product_id: 4, area_m2: 100001 },
        'garbage',
      ]),
    )
    window.dispatchEvent(new StorageEvent('storage', { key: CART_STORAGE_KEY }))
    expect(getCartItems()).toEqual([{ product_id: 1, area_m2: 12.5 }])
  })

  it('битый JSON в localStorage → пустая корзина без падения', () => {
    window.localStorage.setItem(CART_STORAGE_KEY, '{broken json')
    window.dispatchEvent(new StorageEvent('storage', { key: CART_STORAGE_KEY }))
    expect(getCartItems()).toEqual([])
  })

  it('storage-событие с другим ключом не меняет корзину', () => {
    addItem(7, 3)
    window.dispatchEvent(new StorageEvent('storage', { key: 'other' }))
    expect(getCartItems()).toEqual([{ product_id: 7, area_m2: 3 }])
  })
})

describe('cartStore — подписка и React-хук', () => {
  it('подписчики уведомляются о изменениях', () => {
    let notified = 0
    const track = () => {
      notified += 1
    }
    const unsubscribe = subscribeCart(track)
    addItem(1, 2)
    expect(notified).toBe(1)
    unsubscribe()
    addItem(2, 3)
    expect(notified).toBe(1)
  })

  it('useCartItems отражает состояние корзины', () => {
    const { result, unmount } = renderHook(() => useCartItems())
    expect(result.current).toEqual([])
    act(() => addItem(1, 5))
    expect(result.current).toEqual([{ product_id: 1, area_m2: 5 }])
    act(() => removeItem(1))
    expect(result.current).toEqual([])
    unmount()
  })
})