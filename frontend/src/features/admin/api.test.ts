import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  adminLogin,
  adminLogout,
  createProduct,
  createTariff,
  deleteProductImage,
  deleteTariff,
  fetchDashboard,
  fetchOrder,
  fetchOrders,
  fetchProducts,
  fetchSettings,
  fetchTariffs,
  restoreOrder,
  updateOrderStatus,
  updateProduct,
  updateSettings,
  uploadProductImage,
} from './api'

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => (body === null ? '' : JSON.stringify(body)),
  } as unknown as Response
}

afterEach(() => {
  vi.unstubAllGlobals()
})

function fetchMock(): ReturnType<typeof vi.fn> {
  const mock = vi.fn().mockResolvedValue(jsonResponse({}))
  vi.stubGlobal('fetch', mock)
  return mock
}

describe('admin api — маршруты и методы (docs/API.md §6)', () => {
  it('login: POST /api/admin/login', async () => {
    const mock = fetchMock()
    await adminLogin('admin', 'secret')
    expect(mock).toHaveBeenCalledWith('/api/admin/login', expect.objectContaining({ method: 'POST' }))
  })

  it('logout: POST /api/admin/logout (204)', async () => {
    const mock = fetchMock()
    await adminLogout()
    expect(mock).toHaveBeenCalledWith('/api/admin/logout', expect.objectContaining({ method: 'POST' }))
  })

  it('dashboard/products/orders/tariffs/settings: GET', async () => {
    const mock = fetchMock()
    await fetchDashboard()
    await fetchProducts()
    await fetchOrders()
    await fetchTariffs()
    await fetchSettings()
    expect(mock).toHaveBeenCalledWith('/api/admin/dashboard', expect.objectContaining({}))
    expect(mock).toHaveBeenCalledWith('/api/admin/products', expect.objectContaining({}))
    expect(mock).toHaveBeenCalledWith('/api/admin/orders', expect.objectContaining({}))
    expect(mock).toHaveBeenCalledWith('/api/admin/delivery-tariffs', expect.objectContaining({}))
    expect(mock).toHaveBeenCalledWith('/api/admin/settings', expect.objectContaining({}))
  })

  it('products: page/is_active попадают в query', async () => {
    const mock = fetchMock()
    await fetchProducts({ page: 2, per_page: 20, q: 'плитка', is_active: true })
    const url = mock.mock.calls[0][0] as string
    expect(url).toContain('page=2')
    expect(url).toContain('is_active=true')
    expect(url).toContain(encodeURIComponent('плитка'))
  })

  it('orders: status/q в query; get по id', async () => {
    const mock = fetchMock()
    await fetchOrders({ status: 'new', q: 'GBR' })
    expect(mock.mock.calls[0][0]).toContain('status=new')
    await fetchOrder(12)
    expect(mock).toHaveBeenCalledWith('/api/admin/orders/12', expect.objectContaining({}))
  })

  it('мутации: PATCH/DELETE по контракту', async () => {
    const mock = fetchMock()
    await createProduct({
      name: 'x', size_mm: '1x1', pcs_per_m2: 1, weight_per_m2: 1,
      price_byn_minor: 1, description: '', is_active: true,
    })
    expect(mock).toHaveBeenCalledWith('/api/admin/products', expect.objectContaining({ method: 'POST' }))

    await updateProduct(1, { is_active: false })
    expect(mock).toHaveBeenCalledWith('/api/admin/products/1', expect.objectContaining({ method: 'PATCH' }))

    await updateOrderStatus(5, 'confirmed')
    expect(mock).toHaveBeenCalledWith('/api/admin/orders/5/status', expect.objectContaining({ method: 'PATCH' }))

    await restoreOrder(12)
    expect(mock).toHaveBeenCalledWith('/api/admin/orders/12/restore', expect.objectContaining({ method: 'POST' }))

    await createTariff({ name: 't', max_weight_kg: 1, base_rate_minor: 1, per_km_rate_minor: 1, is_active: true, sort_order: 0 })
    expect(mock).toHaveBeenCalledWith('/api/admin/delivery-tariffs', expect.objectContaining({ method: 'POST' }))

    await updateSettings({ company_name: 'x' })
    expect(mock).toHaveBeenCalledWith('/api/admin/settings', expect.objectContaining({ method: 'PATCH' }))

    await deleteProductImage(1, 3)
    expect(mock).toHaveBeenCalledWith('/api/admin/products/1/images/3', expect.objectContaining({ method: 'DELETE' }))

    await deleteTariff(2)
    expect(mock).toHaveBeenCalledWith('/api/admin/delivery-tariffs/2', expect.objectContaining({ method: 'DELETE' }))
  })

  it('upload: multipart POST без ручного Content-Type', async () => {
    const mock = fetchMock()
    const file = new File([new Uint8Array([1, 2, 3])], 'photo.png', { type: 'image/png' })
    await uploadProductImage(1, file, 'Фото')
    const [url, options] = mock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/api/admin/products/1/images')
    expect(options.method).toBe('POST')
    expect(options.body).toBeInstanceOf(FormData)
    expect(options.headers).not.toHaveProperty('Content-Type')
  })

  it('restoreOrder: POST и ответ §6.14.1 (cancelled_from=null)', async () => {
    const mock = vi.fn().mockResolvedValue(
      jsonResponse({ id: 12, status: 'confirmed', cancelled_from: null, updated_at: '2026-09-18T12:00:00Z' }),
    )
    vi.stubGlobal('fetch', mock)

    const restored = await restoreOrder(12)
    expect(restored).toEqual({ id: 12, status: 'confirmed', cancelled_from: null, updated_at: '2026-09-18T12:00:00Z' })
    const [url, options] = mock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/api/admin/orders/12/restore')
    expect(options.method).toBe('POST')
  })

  it('restoreOrder: ошибка 400/404 пробрасывается (не глотается)', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(
          { error: { code: 'VALIDATION_ERROR', message: 'Некорректные данные', details: { reason: 'restore_window_expired' } } },
          400,
        ),
      ),
    )
    await expect(restoreOrder(12)).rejects.toMatchObject({
      code: 'VALIDATION_ERROR',
      details: { reason: 'restore_window_expired' },
    })

    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(jsonResponse({ error: { code: 'NOT_FOUND', message: 'Заказ не найден', details: {} } }, 404)),
    )
    await expect(restoreOrder(12)).rejects.toMatchObject({ code: 'NOT_FOUND', status: 404 })
  })

  it('ошибка §26 → ApiError с code/details', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse({ error: { code: 'VALIDATION_ERROR', message: 'Некорректные данные', details: { name: 'x' } } }, 400),
      ),
    )
    await expect(createProduct({
      name: '', size_mm: '', pcs_per_m2: 0, weight_per_m2: 0,
      price_byn_minor: 0, description: '', is_active: true,
    })).rejects.toMatchObject({ code: 'VALIDATION_ERROR', details: { name: 'x' } })
  })
})