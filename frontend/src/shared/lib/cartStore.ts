// Хранилище корзины (§12): переживает перезагрузку (localStorage), синхронизируется между вкладками.
// Хранит ТОЛЬКО {product_id, area_m2} — формат items из API.md §5.4. Цены/веса/названия/тарифы
// клиент не хранит и не отправляет: подмена цены структурно невозможна (§40, D-004).
import { useSyncExternalStore } from 'react'
import { isValidAreaWithPrecision } from './calc'

export interface CartItem {
  product_id: number
  area_m2: number
}

export const CART_STORAGE_KEY = 'gabbro.cart.v1'
/** Лимит позиций — как в контракте items 1…50 (API.md §5.4). */
export const MAX_CART_ITEMS = 50

let items: CartItem[] = loadCart()
const listeners = new Set<() => void>()

function isCartItem(value: unknown): value is CartItem {
  if (typeof value !== 'object' || value === null) return false
  const candidate = value as Record<string, unknown>
  return (
    typeof candidate.product_id === 'number' &&
    Number.isInteger(candidate.product_id) &&
    candidate.product_id > 0 &&
    typeof candidate.area_m2 === 'number' &&
    isValidAreaWithPrecision(candidate.area_m2)
  )
}

/** Восстановление из localStorage: невалидные/мусорные записи отбрасываются (§40: NaN/0/отрицательные невозможны). */
function loadCart(): CartItem[] {
  if (typeof window === 'undefined') return []
  try {
    const raw = window.localStorage.getItem(CART_STORAGE_KEY)
    if (raw === null) return []
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    return parsed.filter(isCartItem).slice(0, MAX_CART_ITEMS)
  } catch {
    return []
  }
}

function persist(): void {
  if (typeof window === 'undefined') return
  window.localStorage.setItem(CART_STORAGE_KEY, JSON.stringify(items))
}

function commit(next: CartItem[]): void {
  items = next
  persist()
  for (const listener of listeners) listener()
}

/** Добавить/заменить позицию (повторное добавление того же товара заменяет площадь). */
export function addItem(productId: number, areaM2: number): void {
  if (!Number.isInteger(productId) || productId <= 0 || !isValidAreaWithPrecision(areaM2)) return
  const exists = items.some((item) => item.product_id === productId)
  if (exists) {
    commit(items.map((item) => (item.product_id === productId ? { ...item, area_m2: areaM2 } : item)))
    return
  }
  if (items.length >= MAX_CART_ITEMS) return
  commit([...items, { product_id: productId, area_m2: areaM2 }])
}

/** Изменить площадь позиции; невалидная площадь не сохраняется. */
export function setArea(productId: number, areaM2: number): void {
  if (!Number.isInteger(productId) || productId <= 0 || !isValidAreaWithPrecision(areaM2)) return
  if (!items.some((item) => item.product_id === productId)) return
  commit(items.map((item) => (item.product_id === productId ? { ...item, area_m2: areaM2 } : item)))
}

export function removeItem(productId: number): void {
  commit(items.filter((item) => item.product_id !== productId))
}

export function clearCart(): void {
  commit([])
}

export function getCartItems(): CartItem[] {
  return items
}

export function subscribeCart(listener: () => void): () => void {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

function emitFromStorage(): void {
  items = loadCart()
  for (const listener of listeners) listener()
}

/** Синхронизация между вкладками: изменение localStorage в другой вкладке перечитывается. */
if (typeof window !== 'undefined') {
  window.addEventListener('storage', (event) => {
    if (event.key === CART_STORAGE_KEY) emitFromStorage()
  })
}

/** React-хук: текущие позиции корзины (реактивные). */
export function useCartItems(): CartItem[] {
  return useSyncExternalStore(subscribeCart, getCartItems)
}