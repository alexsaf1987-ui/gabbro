import { apiGet } from '../../shared/api/client'
import type { Product, ProductListResponse } from '../../shared/api/types'

/** GET /api/products — активные товары (API.md §5.2). */
export async function fetchProducts(signal?: AbortSignal): Promise<Product[]> {
  const data = await apiGet<ProductListResponse>('/api/products', signal)
  return data.items
}
