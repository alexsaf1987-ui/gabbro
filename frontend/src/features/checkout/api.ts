import { apiPost } from '../../shared/api/client'
import type { OrderRequest, OrderResponse } from '../../shared/api/types'

/** POST /api/orders — оформление заказа (API.md §5.5).
 *  Клиент передаёт только поля §5.5; цены/вес/доставку сервер пересчитывает сам (§16, §40). */
export async function createOrder(payload: OrderRequest, signal?: AbortSignal): Promise<OrderResponse> {
  return apiPost<OrderResponse>('/api/orders', payload, signal)
}