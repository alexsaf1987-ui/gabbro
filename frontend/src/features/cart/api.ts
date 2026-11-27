import { apiGet } from '../../shared/api/client'
import type { Product, ProductListResponse } from '../../shared/api/types'

/** GET /api/products — живые данные для отображения корзины (API.md §5.2).
 *  Цены/характеристики всегда актуальные; товар вне списка = недоступен для заказа (D-004). */
export async function fetchCartProducts(signal?: AbortSignal): Promise<Product[]> {
  const data = await apiGet<ProductListResponse>('/api/products', signal)
  return data.items
}