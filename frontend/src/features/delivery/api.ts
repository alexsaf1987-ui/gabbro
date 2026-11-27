import { apiGet, apiPost } from '../../shared/api/client'
import type { CartQuoteItem, DeliveryQuote, GeocodeResponse, GeocodeResult } from '../../shared/api/types'
import type { LatLon } from './lib/delivery'

/** GET /api/delivery/geocode — серверный геокодинг адреса (Nominatim), API.md §5.10.
 *  Фронтенд не обращается к внешним API напрямую (§13.4, §15). */
export async function geocodeAddress(query: string, signal?: AbortSignal): Promise<GeocodeResponse['items']> {
  const data = await apiGet<GeocodeResponse>(`/api/delivery/geocode?q=${encodeURIComponent(query)}`, signal)
  return data.items
}

/** GET /api/delivery/reverse — обратный геокодинг точки (API.md §5.11, D-034).
 *  Пустой display_name — рядом с точкой адреса нет (не ошибка). */
export async function reverseGeocode(lat: number, lon: number, signal?: AbortSignal): Promise<GeocodeResult> {
  return apiGet<GeocodeResult>(`/api/delivery/reverse?lat=${lat}&lon=${lon}`, signal)
}

/** POST /api/delivery/quote — серверный расчёт корзины и доставки (API.md §5.4).
 *  Клиент передаёт только {product_id, area_m2} и координаты; цена приходит с сервера. */
export async function fetchDeliveryQuote(
  items: CartQuoteItem[],
  destination: LatLon,
  signal?: AbortSignal,
): Promise<DeliveryQuote> {
  return apiPost<DeliveryQuote>('/api/delivery/quote', { items, destination }, signal)
}