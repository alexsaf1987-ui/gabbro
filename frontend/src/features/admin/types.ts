// Типы admin API (docs/API.md §6). Деньги — целые копейки BYN (D-003).

import type { DeliveryMethod, Product, ProductImage } from '../../shared/api/types'

export interface AdminUser {
  id: number
  username: string
}

export interface AdminProduct extends Product {
  is_active: boolean
}

export interface Paginated<T> {
  items: T[]
  total: number
  page: number
  per_page: number
}

export interface DashboardOrder {
  id: number
  order_number: string
  customer_name: string
  total_minor: number
  status: string
  created_at: string
}

export interface DashboardStats {
  new_orders: number
  pending_reviews: number
  active_products: number
  total_orders: number
  recent_orders: DashboardOrder[]
}

export interface ProductInput {
  name: string
  size_mm: string
  pcs_per_m2: number
  weight_per_m2: number
  /** Цена без НДС (ввод в админке); цена с НДС вычисляется сервером (D-039). */
  price_byn_minor: number
  description: string
  is_active: boolean
}

export type ProductPatch = Partial<ProductInput>

export interface UploadedImage extends ProductImage {}

export interface AdminReviewPhoto {
  id: number
  url: string
}

export type ReviewStatus = 'pending' | 'approved' | 'rejected'

export const REVIEW_STATUS_LABELS: Record<ReviewStatus, string> = {
  pending: 'На модерации',
  approved: 'Одобрен',
  rejected: 'Отклонён',
}

/** Отзыв в админке (API.md §6.15): включая телефон и moderated_at. */
export interface AdminReview {
  id: number
  name: string
  phone: string
  rating: number
  text: string
  status: ReviewStatus
  photos: AdminReviewPhoto[]
  created_at: string
  moderated_at: string | null
}

export interface AdminOrderSummary {
  id: number
  order_number: string
  customer_name: string
  phone: string
  total_minor: number
  status: string
  created_at: string
}

export interface AdminOrderCustomer {
  name: string
  phone: string
  email: string
}

export interface AdminOrderDelivery {
  lat: number
  lon: number
  distance_km: number
}

export interface AdminOrderItem {
  product_id: number
  product_name: string
  size_mm: string
  pcs_per_m2: number
  weight_per_m2: number
  area_m2: number
  quantity: number
  unit_price_minor: number
  line_total_minor: number
  weight_kg: number
}

export interface AdminOrder {
  id: number
  order_number: string
  customer: AdminOrderCustomer
  address: string
  delivery: AdminOrderDelivery
  total_weight_kg: number
  products_total_minor: number
  delivery_total_minor: number
  total_minor: number
  currency: string
  comment: string | null
  status: string
  delivery_method: DeliveryMethod
  /** Прежняя стадия отменённого заказа (D-040); null — не отменён/старый заказ. */
  cancelled_from: OrderStatus | null
  created_at: string
  updated_at: string
  items: AdminOrderItem[]
}

export interface DeliveryTariff {
  id: number
  name: string
  max_weight_kg: number
  base_rate_minor: number
  per_km_rate_minor: number
  is_active: boolean
  sort_order: number
}

export interface TariffInput {
  name: string
  max_weight_kg: number
  base_rate_minor: number
  per_km_rate_minor: number
  is_active: boolean
  sort_order: number
}

export interface Messenger {
  type: string
  url: string
}

export interface AdminSettings {
  company_name: string
  contact_phone: string
  contact_email: string
  contact_address: string
  messengers: Messenger[]
  warehouse_lat: number
  warehouse_lon: number
  warehouse_address: string
  /** Ставка НДС, целое 0…100 (D-039); влияет на цены каталога и расчёты. */
  vat_rate_percent: number
}

/** Статусы заказа (§17, API.md §7). */
export const ORDER_STATUSES = ['new', 'confirmed', 'in_progress', 'completed', 'cancelled'] as const
export type OrderStatus = (typeof ORDER_STATUSES)[number]

export const ORDER_STATUS_LABELS: Record<OrderStatus, string> = {
  new: 'Новый',
  confirmed: 'Подтверждён',
  in_progress: 'В работе',
  completed: 'Выполнен',
  cancelled: 'Отменён',
}

/** Допустимые переходы (§17): единственный источник на клиенте для кнопок. */
export const ORDER_TRANSITIONS: Record<OrderStatus, OrderStatus[]> = {
  new: ['confirmed', 'cancelled'],
  confirmed: ['in_progress', 'cancelled'],
  in_progress: ['completed', 'cancelled'],
  completed: [],
  cancelled: [],
}
