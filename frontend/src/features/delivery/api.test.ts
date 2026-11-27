import { afterEach, describe, expect, it, vi } from 'vitest'
import { fetchDeliveryQuote, geocodeAddress, reverseGeocode } from './api'

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as unknown as Response
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('features/delivery/api (API.md §5.4/§5.10)', () => {
  it('geocodeAddress кодирует адрес и возвращает кандидатов', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({ items: [{ lat: 54.2279, lon: 28.505, display_name: 'Борисов, Беларусь' }] }),
    )
    vi.stubGlobal('fetch', fetchMock)

    const query = 'г. Борисов, ул. Ленина'
    const items = await geocodeAddress(query)

    expect(fetchMock).toHaveBeenCalledWith(
      `/api/delivery/geocode?q=${encodeURIComponent(query)}`,
      expect.anything(),
    )
    expect(items).toEqual([{ lat: 54.2279, lon: 28.505, display_name: 'Борисов, Беларусь' }])
  })

  it('fetchDeliveryQuote отправляет только items и destination (без цен)', async () => {    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({
        currency: 'BYN',
        lines: [],
        products_total_minor: 2750000,
        total_weight_kg: 1537.5,
        distance_km: 10.42,
        route_geometry: '_p~iF~ps|U_ulLnnqC',
        transport: { tariff_id: 2, name: 'До 5 т', max_weight_kg: 5000 },
        delivery_total_minor: 11563,
        total_minor: 2761563,
      }),
    )
    vi.stubGlobal('fetch', fetchMock)

    const quote = await fetchDeliveryQuote([{ product_id: 1, area_m2: 12.5 }], { lat: 54.123456, lon: 28.654321 })

    const [path, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(path).toBe('/api/delivery/quote')
    expect(init.method).toBe('POST')
    expect(JSON.parse(String(init.body))).toEqual({
      items: [{ product_id: 1, area_m2: 12.5 }],
      destination: { lat: 54.123456, lon: 28.654321 },
    })
    expect(quote.delivery_total_minor).toBe(11563)
    expect(quote.distance_km).toBe(10.42)
    expect(quote.route_geometry).toBe('_p~iF~ps|U_ulLnnqC')
  })

  it('ошибка 502 парсится единым форматом §26', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(
          { error: { code: 'EXTERNAL_SERVICE_UNAVAILABLE', message: 'Сервис недоступен', details: { service: 'osrm' } } },
          502,
        ),
      ),
    )

    await expect(fetchDeliveryQuote([{ product_id: 1, area_m2: 1 }], { lat: 54, lon: 28 })).rejects.toMatchObject({
      code: 'EXTERNAL_SERVICE_UNAVAILABLE',
      status: 502,
      details: { service: 'osrm' },
    })
  })

  it('reverseGeocode передаёт координаты и возвращает адрес (API.md §5.11)', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({ lat: 54.043225, lon: 28.085944, display_name: '39, Комсомольская улица, Смолевичи' }),
    )
    vi.stubGlobal('fetch', fetchMock)

    const result = await reverseGeocode(54.043225, 28.085944)

    expect(fetchMock).toHaveBeenCalledWith(
      '/api/delivery/reverse?lat=54.043225&lon=28.085944',
      expect.anything(),
    )
    expect(result.display_name).toBe('39, Комсомольская улица, Смолевичи')
  })
})