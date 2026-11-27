import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import {
  DELIVERY_STORAGE_KEY,
  clearDeliverySelection,
  getDeliverySelection,
  isDeliverySelection,
  setDeliverySelection,
  subscribeDelivery,
  useDeliverySelection,
} from './deliveryStore'

const DESTINATION = { lat: 54.123456, lon: 28.654321 }

beforeEach(() => {
  window.localStorage.clear()
  clearDeliverySelection()
})

describe('deliveryStore — запись/чтение/очистка (D-042)', () => {
  it('самовывоз: {method: "pickup"} сохраняется и читается', () => {
    setDeliverySelection({ method: 'pickup' })
    expect(getDeliverySelection()).toEqual({ method: 'pickup' })
    expect(JSON.parse(window.localStorage.getItem(DELIVERY_STORAGE_KEY) ?? '')).toEqual({ method: 'pickup' })
  })

  it('доставка: {method, destination, address} сохраняется и читается', () => {
    setDeliverySelection({ method: 'delivery', destination: DESTINATION, address: 'г. Борисов, ул. Складская, 1' })
    expect(getDeliverySelection()).toEqual({
      method: 'delivery',
      destination: DESTINATION,
      address: 'г. Борисов, ул. Складская, 1',
    })
  })

  it('clearDeliverySelection очищает store и localStorage', () => {
    setDeliverySelection({ method: 'pickup' })
    clearDeliverySelection()
    expect(getDeliverySelection()).toBeNull()
    expect(window.localStorage.getItem(DELIVERY_STORAGE_KEY)).toBeNull()
  })

  it('в хранилище нет цен/сумм/тарифов — только выбор (D-042, §40)', () => {
    setDeliverySelection({ method: 'delivery', destination: DESTINATION, address: 'г. Борисов' })
    const raw = window.localStorage.getItem(DELIVERY_STORAGE_KEY) ?? ''
    const parsed = JSON.parse(raw) as Record<string, unknown>
    expect(Object.keys(parsed).sort()).toEqual(['address', 'destination', 'method'])
    expect(Object.keys(parsed.destination as Record<string, unknown>).sort()).toEqual(['lat', 'lon'])
    expect(raw).not.toMatch(/minor|total|price|delivery_total|transport|distance/i)
  })
})

describe('deliveryStore — отбраковка мусора и невалидных координат (§40)', () => {
  it('isDeliverySelection принимает только известные формы', () => {
    expect(isDeliverySelection({ method: 'pickup' })).toBe(true)
    expect(isDeliverySelection({ method: 'delivery', destination: DESTINATION, address: '' })).toBe(true)
    expect(isDeliverySelection(null)).toBe(false)
    expect(isDeliverySelection('garbage')).toBe(false)
    expect(isDeliverySelection({ method: 'drone' })).toBe(false)
    expect(isDeliverySelection({ method: 'delivery', destination: DESTINATION })).toBe(false)
    expect(isDeliverySelection({ method: 'delivery', address: 'г. Борисов' })).toBe(false)
    expect(isDeliverySelection({ method: 'delivery', destination: { lat: 54.12 }, address: '' })).toBe(false)
    expect(isDeliverySelection({ method: 'delivery', destination: { lat: 95, lon: 28.5 }, address: '' })).toBe(false)
    expect(isDeliverySelection({ method: 'delivery', destination: { lat: 54.12, lon: 200 }, address: '' })).toBe(false)
    expect(
      isDeliverySelection({ method: 'delivery', destination: { lat: Number.NaN, lon: 28.5 }, address: '' }),
    ).toBe(false)
    expect(
      isDeliverySelection({ method: 'delivery', destination: { lat: 54.12, lon: Number.POSITIVE_INFINITY }, address: '' }),
    ).toBe(false)
    expect(isDeliverySelection({ method: 'delivery', destination: { lat: '54.12', lon: 28.5 }, address: '' })).toBe(false)
  })

  it('невалидный setDeliverySelection не меняет состояние', () => {
    setDeliverySelection({ method: 'delivery', destination: { lat: 100, lon: 28.5 }, address: '' } as never)
    expect(getDeliverySelection()).toBeNull()
    expect(window.localStorage.getItem(DELIVERY_STORAGE_KEY)).toBeNull()
  })

  it('битый JSON в localStorage → выбор отсутствует, падения нет', () => {
    window.localStorage.setItem(DELIVERY_STORAGE_KEY, '{broken json')
    window.dispatchEvent(new StorageEvent('storage', { key: DELIVERY_STORAGE_KEY }))
    expect(getDeliverySelection()).toBeNull()
  })

  it('мусор в localStorage отбрасывается при событии storage', () => {
    window.localStorage.setItem(DELIVERY_STORAGE_KEY, JSON.stringify({ method: 'delivery', destination: {} }))
    window.dispatchEvent(new StorageEvent('storage', { key: DELIVERY_STORAGE_KEY }))
    expect(getDeliverySelection()).toBeNull()

    window.localStorage.setItem(
      DELIVERY_STORAGE_KEY,
      JSON.stringify({ method: 'delivery', destination: DESTINATION, address: 'г. Борисов' }),
    )
    window.dispatchEvent(new StorageEvent('storage', { key: DELIVERY_STORAGE_KEY }))
    expect(getDeliverySelection()).toEqual({ method: 'delivery', destination: DESTINATION, address: 'г. Борисов' })
  })
})

describe('deliveryStore — подписка, вкладки и React-хук', () => {
  it('подписчики уведомляются об изменениях; отписка работает', () => {
    let notified = 0
    const track = () => {
      notified += 1
    }
    const unsubscribe = subscribeDelivery(track)
    setDeliverySelection({ method: 'pickup' })
    expect(notified).toBe(1)
    unsubscribe()
    clearDeliverySelection()
    expect(notified).toBe(1)
  })

  it('storage-событие другой вкладки синхронизирует выбор', () => {
    const events: Array<string | null> = []
    const unsubscribe = subscribeDelivery(() => events.push(getDeliverySelection()?.method ?? null))
    window.localStorage.setItem(
      DELIVERY_STORAGE_KEY,
      JSON.stringify({ method: 'delivery', destination: DESTINATION, address: 'г. Борисов' }),
    )
    window.dispatchEvent(new StorageEvent('storage', { key: DELIVERY_STORAGE_KEY }))
    expect(events).toEqual(['delivery'])
    unsubscribe()
  })

  it('storage-событие с другим ключом не меняет выбор', () => {
    setDeliverySelection({ method: 'pickup' })
    window.dispatchEvent(new StorageEvent('storage', { key: 'gabbro.cart.v1' }))
    expect(getDeliverySelection()).toEqual({ method: 'pickup' })
  })

  it('useDeliverySelection отражает состояние store', () => {
    const { result, unmount } = renderHook(() => useDeliverySelection())
    expect(result.current).toBeNull()
    act(() => setDeliverySelection({ method: 'pickup' }))
    expect(result.current).toEqual({ method: 'pickup' })
    act(() => setDeliverySelection({ method: 'delivery', destination: DESTINATION, address: 'г. Борисов' }))
    expect(result.current).toEqual({ method: 'delivery', destination: DESTINATION, address: 'г. Борисов' })
    act(() => clearDeliverySelection())
    expect(result.current).toBeNull()
    unmount()
  })
})
