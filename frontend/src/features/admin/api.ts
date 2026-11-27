// Admin API (docs/API.md §6): cookie-сессия admin_session, единый формат ошибок §26.

import { apiDelete, apiGet, apiPatch, apiPost, apiPostNoContent, apiUpload } from '../../shared/api/client'
import type {
  AdminOrder,
  AdminOrderSummary,
  AdminProduct,
  AdminReview,
  AdminSettings,
  AdminUser,
  DashboardStats,
  DeliveryTariff,
  Paginated,
  ProductInput,
  ProductPatch,
  ReviewStatus,
  TariffInput,
  UploadedImage,
} from './types'

function query(params: object): string {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== null && value !== '') search.set(key, String(value))
  }
  const raw = search.toString()
  return raw === '' ? '' : `?${raw}`
}

// --- Авторизация (§6.1–6.3) ---

export function adminLogin(username: string, password: string): Promise<AdminUser> {
  return apiPost<AdminUser>('/api/admin/login', { username, password })
}

export function adminLogout(): Promise<void> {
  return apiPostNoContent('/api/admin/logout')
}

export function adminMe(signal?: AbortSignal): Promise<AdminUser> {
  return apiGet<AdminUser>('/api/admin/me', signal)
}

// --- Dashboard (§6.4) ---

export function fetchDashboard(signal?: AbortSignal): Promise<DashboardStats> {
  return apiGet<DashboardStats>('/api/admin/dashboard', signal)
}

// --- Товары (§6.5–6.11) ---

export interface ProductListParams {
  page?: number
  per_page?: number
  q?: string
  is_active?: boolean
}

export function fetchProducts(params: ProductListParams = {}, signal?: AbortSignal): Promise<Paginated<AdminProduct>> {
  return apiGet<Paginated<AdminProduct>>(`/api/admin/products${query(params)}`, signal)
}

export function fetchProduct(id: number, signal?: AbortSignal): Promise<AdminProduct> {
  return apiGet<AdminProduct>(`/api/admin/products/${id}`, signal)
}

export function createProduct(input: ProductInput): Promise<AdminProduct> {
  return apiPost<AdminProduct>('/api/admin/products', input)
}

export function updateProduct(id: number, patch: ProductPatch): Promise<AdminProduct> {
  return apiPatch<AdminProduct>(`/api/admin/products/${id}`, patch)
}

export function deleteProduct(id: number): Promise<void> {
  return apiDelete(`/api/admin/products/${id}`)
}

export function uploadProductImage(id: number, file: File, altText: string): Promise<UploadedImage> {
  const fields = altText.trim() === '' ? undefined : { alt_text: altText.trim() }
  return apiUpload<UploadedImage>(`/api/admin/products/${id}/images`, file, fields)
}

export function deleteProductImage(productId: number, imageId: number): Promise<void> {
  return apiDelete(`/api/admin/products/${productId}/images/${imageId}`)
}

// --- Заказы (§6.12–6.14) ---

export interface OrderListParams {
  status?: string
  q?: string
  page?: number
  per_page?: number
}

export function fetchOrders(params: OrderListParams = {}, signal?: AbortSignal): Promise<Paginated<AdminOrderSummary>> {
  return apiGet<Paginated<AdminOrderSummary>>(`/api/admin/orders${query(params)}`, signal)
}

export function fetchOrder(id: number, signal?: AbortSignal): Promise<AdminOrder> {
  return apiGet<AdminOrder>(`/api/admin/orders/${id}`, signal)
}

export function updateOrderStatus(id: number, status: string): Promise<{ id: number; status: string; updated_at: string }> {
  return apiPatch(`/api/admin/orders/${id}/status`, { status })
}

/** Снятие отмены заказа (API.md §6.14.1, D-040): только из cancelled, окно 30 дней. */
export function restoreOrder(
  id: number,
): Promise<{ id: number; status: string; cancelled_from: null; updated_at: string }> {
  return apiPost(`/api/admin/orders/${id}/restore`, undefined)
}

// --- Тарифы (§6.18–6.21) ---

export function fetchTariffs(signal?: AbortSignal): Promise<{ items: DeliveryTariff[] }> {
  return apiGet<{ items: DeliveryTariff[] }>('/api/admin/delivery-tariffs', signal)
}

export function createTariff(input: TariffInput): Promise<DeliveryTariff> {
  return apiPost<DeliveryTariff>('/api/admin/delivery-tariffs', input)
}

export function updateTariff(id: number, patch: Partial<TariffInput>): Promise<DeliveryTariff> {
  return apiPatch<DeliveryTariff>(`/api/admin/delivery-tariffs/${id}`, patch)
}

export function deleteTariff(id: number): Promise<void> {
  return apiDelete(`/api/admin/delivery-tariffs/${id}`)
}

// --- Настройки (§6.22–6.23) ---

export function fetchSettings(signal?: AbortSignal): Promise<AdminSettings> {
  return apiGet<AdminSettings>('/api/admin/settings', signal)
}

export function updateSettings(patch: Partial<AdminSettings>): Promise<AdminSettings> {
  return apiPatch<AdminSettings>('/api/admin/settings', patch)
}

// --- Отзывы (§6.15–6.17) ---

export interface AdminReviewListParams {
  status?: ReviewStatus | 'all'
  page?: number
  per_page?: number
}

export function fetchAdminReviews(
  params: AdminReviewListParams = {},
  signal?: AbortSignal,
): Promise<Paginated<AdminReview>> {
  return apiGet<Paginated<AdminReview>>(`/api/admin/reviews${query(params)}`, signal)
}

/** approve|reject (только из pending; иначе 409 already_moderated, §6.16). */
export function moderateReview(id: number, action: 'approve' | 'reject'): Promise<{
  id: number
  status: ReviewStatus
  moderated_at: string | null
}> {
  return apiPatch(`/api/admin/reviews/${id}`, { action })
}

export function deleteAdminReview(id: number): Promise<void> {
  return apiDelete(`/api/admin/reviews/${id}`)
}