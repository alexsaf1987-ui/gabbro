// Типы DTO публичного API (docs/API.md §5). Деньги — только целые копейки BYN.

export interface ProductImage {
  id: number
  url: string
  alt_text: string | null
  sort_order: number
}

export interface Product {
  id: number
  name: string
  size_mm: string
  pcs_per_m2: number
  weight_per_m2: number
  price_byn_minor: number
  /** Цена покупателя с НДС (вычислена сервером по vat_rate_percent, всегда число — D-039). */
  price_byn_vat_minor: number
  description: string
  images: ProductImage[]
}

export interface ProductListResponse {
  items: Product[]
}

// --- Доставка (API.md §5.4/§5.10, Этап 5) ---

/** Позиция корзины/заказа: только id товара и площадь (цены клиент не передаёт, §40). */
export interface CartQuoteItem {
  product_id: number
  area_m2: number
}

export interface Destination {
  lat: number
  lon: number
}

export interface QuoteLine {
  product_id: number
  name: string
  area_m2: number
  quantity: number
  weight_kg: number
  unit_price_minor: number
  line_total_minor: number
}

export interface Transport {
  tariff_id: number
  name: string
  max_weight_kg: number
}

/** Ответ POST /api/delivery/quote (API.md §5.4). Все суммы — с сервера. */
export interface DeliveryQuote {
  currency: string
  lines: QuoteLine[]
  products_total_minor: number
  total_weight_kg: number
  distance_km: number
  /** Encoded polyline склад → точка Б (аддитивное поле §5.4, D-035; precision 5).
   *  Необязательное: клиент рисует линию только при наличии геометрии. */
  route_geometry?: string
  transport: Transport
  delivery_total_minor: number
  total_minor: number
}

/** Кандидат геокодинга (GET /api/delivery/geocode, API.md §5.10). */
export interface GeocodeResult {
  lat: number
  lon: number
  display_name: string
}

export interface GeocodeResponse {
  items: GeocodeResult[]
}

// --- Заказ (API.md §5.5, Этап 6) ---

/** Поля покупателя в POST /api/orders. */
export interface OrderCustomer {
  name: string
  phone: string
  email: string
}

/** Способ получения заказа (API.md §5.5, D-030): доставка или самовывоз со склада. */
export type DeliveryMethod = 'delivery' | 'pickup'

/** Тело POST /api/orders: клиент передаёт только id/площадь и координаты (цены — с сервера, §40).
 *  Для pickup `address`/`destination` не требуются (D-030). */
export interface OrderRequest {
  customer: OrderCustomer
  delivery_method: DeliveryMethod
  address?: string
  destination?: Destination
  comment: string | null
  items: CartQuoteItem[]
}

/** Позиция заказа в ответе (снапшот на момент оформления, §17). */
export interface OrderLine {
  product_id: number
  name: string
  area_m2: number
  quantity: number
  weight_kg: number
  unit_price_minor: number
  line_total_minor: number
}

/** Ответ 201 POST /api/orders (API.md §5.5). Все суммы — с сервера. */
export interface OrderResponse {
  order_number: string
  status: string
  delivery_method: DeliveryMethod
  currency: string
  products_total_minor: number
  delivery_total_minor: number
  total_minor: number
  distance_km: number
  total_weight_kg: number
  lines: OrderLine[]
  created_at: string
}

// Коды ошибок §26 (заморожены) + NETWORK_ERROR — транспортный сбой на клиенте.
export type ApiErrorCode =
  | 'VALIDATION_ERROR'
  | 'UNAUTHORIZED'
  | 'FORBIDDEN'
  | 'NOT_FOUND'
  | 'CONFLICT'
  | 'PAYLOAD_TOO_LARGE'
  | 'UNSUPPORTED_MEDIA_TYPE'
  | 'OVERWEIGHT'
  | 'RATE_LIMITED'
  | 'EXTERNAL_SERVICE_UNAVAILABLE'
  | 'INTERNAL_ERROR'
  | 'NETWORK_ERROR'

export interface ApiErrorBody {
  error: {
    code: Exclude<ApiErrorCode, 'NETWORK_ERROR'>
    message: string
    details?: Record<string, unknown>
  }
}
