import { afterEach, describe, expect, it, vi } from 'vitest'
import { createOrder } from './api'
import type { OrderRequest } from '../../shared/api/types'

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as unknown as Response
}

const REQUEST: OrderRequest = {
  customer: { name: 'Иван Петров', phone: '+375 (29) 123-45-67', email: 'ivan@example.com' },
  delivery_method: 'delivery',
  address: 'г. Минск, ул. Примерная, 10',
  destination: { lat: 54.123456, lon: 28.654321 },
  comment: 'Позвонить за час',
  items: [{ product_id: 1, area_m2: 12.5 }],
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('features/checkout/api (API.md §5.5)', () => {
  it('createOrder отправляет поля §5.5 без цен и парсит 201', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse(
        {
          order_number: 'GBR-20260914-7K2M4Q',
          status: 'new',
          currency: 'BYN',
          products_total_minor: 2750000,
          delivery_total_minor: 11563,
          total_minor: 2761563,
          distance_km: 10.42,
          total_weight_kg: 1537.5,
          lines: [],
          created_at: '2026-09-14T12:00:00Z',
        },
        201,
      ),
    )
    vi.stubGlobal('fetch', fetchMock)

    const order = await createOrder(REQUEST)

    const [path, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(path).toBe('/api/orders')
    expect(init.method).toBe('POST')
    expect(JSON.parse(String(init.body))).toEqual(REQUEST)
    // В теле нет ни цены, ни тарифа — подмена структурно невозможна (§40).
    const rawBody = String(init.body)
    expect(rawBody).not.toContain('price')
    expect(rawBody).not.toContain('tariff')
    expect(order.order_number).toBe('GBR-20260914-7K2M4Q')
    expect(order.total_minor).toBe(2761563)
    expect(order.status).toBe('new')
  })

  it('самовывоз: pickup-тело без address/destination (D-030)', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse(
        {
          order_number: 'GBR-20260914-7K2M4Q',
          status: 'new',
          delivery_method: 'pickup',
          currency: 'BYN',
          products_total_minor: 2750000,
          delivery_total_minor: 0,
          total_minor: 2750000,
          distance_km: 0,
          total_weight_kg: 1537.5,
          lines: [],
          created_at: '2026-09-14T12:00:00Z',
        },
        201,
      ),
    )
    vi.stubGlobal('fetch', fetchMock)

    const order = await createOrder({
      customer: REQUEST.customer,
      delivery_method: 'pickup',
      comment: null,
      items: REQUEST.items,
    })

    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    const body = JSON.parse(String(init.body)) as Record<string, unknown>
    expect(body.delivery_method).toBe('pickup')
    expect(body.address).toBeUndefined()
    expect(body.destination).toBeUndefined()
    expect(order.delivery_method).toBe('pickup')
    expect(order.delivery_total_minor).toBe(0)
  })

  it('422 OVERWEIGHT парсится единым форматом §26', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(
          {
            error: {
              code: 'OVERWEIGHT',
              message: 'Вес превышает грузоподъёмность',
              details: { total_weight_kg: 12300000, max_weight_kg: 20000 },
            },
          },
          422,
        ),
      ),
    )

    await expect(createOrder(REQUEST)).rejects.toMatchObject({
      code: 'OVERWEIGHT',
      status: 422,
      details: { max_weight_kg: 20000 },
    })
  })
})