// Выбор способа получения и точки доставки (D-042, Этап 22): {method, destination, address}
// переживает перезагрузку (localStorage) и синхронизируется между вкладками.
// Цены/тарифы/расстояния НЕ хранятся: checkout заново запрашивает серверный расчёт
// (POST /api/delivery/quote), поэтому подмена стоимости структурно невозможна (§40, D-004).
import { useSyncExternalStore } from 'react'
import type { Destination } from '../api/types'

export const DELIVERY_STORAGE_KEY = 'gabbro.delivery.v1'

/** Самовывоз (D-030): расчёт доставки не нужен. */
export interface PickupDeliverySelection {
  method: 'pickup'
}

/** Доставка: серверный расчёт был успешно получен для этих точки и адреса. */
export interface CourierDeliverySelection {
  method: 'delivery'
  destination: Destination
  address: string
}

export type DeliverySelection = PickupDeliverySelection | CourierDeliverySelection

let selection: DeliverySelection | null = loadSelection()
const listeners = new Set<() => void>()

/** Координаты должны быть конечными числами в допустимых диапазонах (§40: NaN/∞ не попадают в заказ). */
function isDestination(value: unknown): value is Destination {
  if (typeof value !== 'object' || value === null) return false
  const candidate = value as Record<string, unknown>
  const lat = candidate.lat
  const lon = candidate.lon
  return (
    typeof lat === 'number' &&
    Number.isFinite(lat) &&
    lat >= -90 &&
    lat <= 90 &&
    typeof lon === 'number' &&
    Number.isFinite(lon) &&
    lon >= -180 &&
    lon <= 180
  )
}

/** Отбраковка мусора из localStorage: невалидный выбор равнозначен отсутствию (прямой заход → корзина). */
export function isDeliverySelection(value: unknown): value is DeliverySelection {
  if (typeof value !== 'object' || value === null) return false
  const candidate = value as Record<string, unknown>
  if (candidate.method === 'pickup') return true
  if (candidate.method !== 'delivery') return false
  return isDestination(candidate.destination) && typeof candidate.address === 'string'
}

function loadSelection(): DeliverySelection | null {
  if (typeof window === 'undefined') return null
  try {
    const raw = window.localStorage.getItem(DELIVERY_STORAGE_KEY)
    if (raw === null) return null
    const parsed: unknown = JSON.parse(raw)
    return isDeliverySelection(parsed) ? parsed : null
  } catch {
    return null
  }
}

function persist(): void {
  if (typeof window === 'undefined') return
  if (selection === null) {
    window.localStorage.removeItem(DELIVERY_STORAGE_KEY)
    return
  }
  window.localStorage.setItem(DELIVERY_STORAGE_KEY, JSON.stringify(selection))
}

function commit(next: DeliverySelection | null): void {
  selection = next
  persist()
  for (const listener of listeners) listener()
}

/** Сохранить выбор для checkout; невалидный выбор игнорируется. */
export function setDeliverySelection(next: DeliverySelection): void {
  if (!isDeliverySelection(next)) return
  commit(next)
}

/** Сбросить выбор (очистка корзины, успешный заказ, изменение состава корзины). */
export function clearDeliverySelection(): void {
  if (selection === null) return
  commit(null)
}

export function getDeliverySelection(): DeliverySelection | null {
  return selection
}

export function subscribeDelivery(listener: () => void): () => void {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

function emitFromStorage(): void {
  selection = loadSelection()
  for (const listener of listeners) listener()
}

/** Синхронизация между вкладками: изменение localStorage в другой вкладке перечитывается. */
if (typeof window !== 'undefined') {
  window.addEventListener('storage', (event) => {
    if (event.key === DELIVERY_STORAGE_KEY) emitFromStorage()
  })
}

/** React-хук: текущий выбор доставки (реактивный). */
export function useDeliverySelection(): DeliverySelection | null {
  return useSyncExternalStore(subscribeDelivery, getDeliverySelection)
}
