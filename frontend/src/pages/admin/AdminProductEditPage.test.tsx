import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { AdminProduct, AdminSettings } from '../../features/admin/types'
import { AdminProductEditPage } from './AdminProductEditPage'

const PRODUCT: AdminProduct = {
  id: 42,
  name: 'Смоук-плитка 100×100×50',
  size_mm: '100x100x50',
  pcs_per_m2: 100,
  weight_per_m2: 100,
  price_byn_minor: 10000,
  price_byn_vat_minor: 11000,
  description: '',
  images: [],
  is_active: true,
}

const SETTINGS: AdminSettings = {
  company_name: 'Габбро-диабаз',
  contact_phone: '+375 (00) 000-00-00',
  contact_email: 'info@example.by',
  contact_address: 'г. Борисов, ул. Примерная, 1',
  messengers: [],
  warehouse_lat: 54.2279,
  warehouse_lon: 28.505,
  warehouse_address: 'г. Борисов (заглушка)',
  vat_rate_percent: 10,
}

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as unknown as Response
}

interface ApiStub {
  settings?: 'error' | Response
  product?: (call: number) => Response
  create?: Response
  update?: Response
}

/** Стаб fetch: /api/admin/settings + товарные запросы; возвращает mock для проверки вызовов. */
function stubApi(options: ApiStub = {}): ReturnType<typeof vi.fn> {
  let productCalls = 0
  const fetchMock = vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    const method = init?.method ?? 'GET'
    if (url === '/api/admin/settings') {
      if (options.settings === 'error') return Promise.reject(new TypeError('Failed to fetch'))
      return Promise.resolve(options.settings ?? jsonResponse(SETTINGS))
    }
    if (method === 'POST' && url === '/api/admin/products' && options.create) {
      return Promise.resolve(options.create)
    }
    if (method === 'PATCH' && options.update) {
      return Promise.resolve(options.update)
    }
    if (url.startsWith('/api/admin/products/')) {
      productCalls += 1
      return Promise.resolve(options.product?.(productCalls) ?? jsonResponse(PRODUCT))
    }
    return Promise.resolve(jsonResponse({ items: [], total: 0, page: 1, per_page: 20 }))
  })
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

/** Маршруты как в AppRoutes: `products/new` объявлен БЕЗ :id (регресс TASK-140). */
function renderAt(path: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <Routes>
        <Route path="/admin">
          <Route path="products/new" element={<AdminProductEditPage />} />
          <Route path="products/:id" element={<AdminProductEditPage />} />
        </Route>
      </Routes>
    </MemoryRouter>,
  )
}

function fillProductForm(): void {
  fireEvent.change(screen.getByLabelText('Название *'), { target: { value: PRODUCT.name } })
  fireEvent.change(screen.getByLabelText('Размер (size_mm) *'), { target: { value: PRODUCT.size_mm } })
  fireEvent.change(screen.getByLabelText('Штук на м² *'), { target: { value: String(PRODUCT.pcs_per_m2) } })
  fireEvent.change(screen.getByLabelText('Вес на м², кг *'), { target: { value: String(PRODUCT.weight_per_m2) } })
  fireEvent.change(screen.getByLabelText('Цена за м² без НДС, BYN *'), { target: { value: '100,00' } })
}

function productRequestCalls(fetchMock: ReturnType<typeof vi.fn>): Array<[string, RequestInit | undefined]> {
  return fetchMock.mock.calls.filter((call) =>
    String(call[0]).startsWith('/api/admin/products'),
  ) as Array<[string, RequestInit | undefined]>
}

/** Значение input без неразрывных пробелов (Intl ru-RU) — для сравнения с ожидаемым текстом. */
function inputValue(element: HTMLElement): string {
  return (element as HTMLInputElement).value.replace(/\u00A0/g, ' ')
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('AdminProductEditPage (§6.6–6.8, D-039)', () => {
  it('products/new без :id → форма создания, а не вечный «Загрузка…» (регресс TASK-140)', async () => {
    const fetchMock = stubApi()

    renderAt('/admin/products/new')

    expect(screen.getByRole('heading', { level: 1, name: 'Новый товар' })).toBeInTheDocument()
    expect(screen.getByLabelText('Название *')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Создать' })).toBeInTheDocument()
    expect(screen.queryByText('Загрузка…')).toBeNull()
    expect(productRequestCalls(fetchMock)).toHaveLength(0)
  })

  it('живой расчёт цены с НДС → по ставке из настроек (ввод 2200 → 2 420,00), пусто/ошибка → «—»', async () => {
    stubApi()

    renderAt('/admin/products/new')
    await screen.findByLabelText('Цена с НДС (10 %)')

    const priceInput = screen.getByLabelText('Цена за м² без НДС, BYN *')
    const vatInput = screen.getByLabelText('Цена с НДС (10 %)')

    expect(vatInput).toHaveValue('—')
    fireEvent.change(priceInput, { target: { value: '2200' } })
    expect(inputValue(vatInput)).toBe('2 420,00 BYN')

    fireEvent.change(priceInput, { target: { value: '99,90' } })
    expect(inputValue(vatInput)).toBe('109,89 BYN')

    fireEvent.change(priceInput, { target: { value: '' } })
    expect(vatInput).toHaveValue('—')
    fireEvent.change(priceInput, { target: { value: 'abc' } })
    expect(vatInput).toHaveValue('—')
  })

  it('настройки ставки недоступны → «—», но сохранение работает (без поля с НДС в теле)', async () => {
    const fetchMock = stubApi({ settings: 'error', create: jsonResponse(PRODUCT, 201) })

    renderAt('/admin/products/new')
    await screen.findByText('Новый товар')
    expect(screen.getByLabelText('Цена с НДС')).toHaveValue('—')

    fillProductForm()
    fireEvent.click(screen.getByRole('button', { name: 'Создать' }))

    expect(await screen.findByRole('heading', { level: 1, name: 'Товар #42' })).toBeInTheDocument()
    const [, init] = productRequestCalls(fetchMock).find(([, call]) => call?.method === 'POST') as [string, RequestInit]
    const body = JSON.parse(String(init.body)) as Record<string, unknown>
    expect(body.price_byn_minor).toBe(10000)
    expect(body).not.toHaveProperty('price_byn_vat_minor')
  })

  it('создание товара: POST §6.6 без цены с НДС, переход в карточку созданного товара', async () => {
    const fetchMock = stubApi({ create: jsonResponse(PRODUCT, 201) })

    renderAt('/admin/products/new')
    fillProductForm()
    fireEvent.click(screen.getByRole('button', { name: 'Создать' }))

    expect(await screen.findByRole('heading', { level: 1, name: 'Товар #42' })).toBeInTheDocument()
    const post = productRequestCalls(fetchMock).find(([, call]) => call?.method === 'POST')
    expect(post?.[0]).toBe('/api/admin/products')
    const body = JSON.parse(String(post?.[1]?.body)) as Record<string, unknown>
    expect(body.name).toBe(PRODUCT.name)
    expect(body.price_byn_minor).toBe(10000)
    expect(body.is_active).toBe(true)
    expect(body).not.toHaveProperty('price_byn_vat_minor')
  })

  it('сбой загрузки карточки → сообщение §26 + «Повторить» (не вечный лоадер)', async () => {
    const fetchMock = stubApi({
      product: (call) =>
        call === 1
          ? jsonResponse({ error: { code: 'INTERNAL_ERROR', message: 'Внутренняя ошибка' } }, 500)
          : jsonResponse({ ...PRODUCT, id: 7 }),
    })

    renderAt('/admin/products/7')

    expect(await screen.findByRole('alert')).toHaveTextContent('Внутренняя ошибка')
    expect(screen.queryByText('Загрузка…')).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Повторить' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Товар #7' })).toBeInTheDocument()
    expect(productRequestCalls(fetchMock)).toHaveLength(2)
  })

  it('некорректный id в URL → ошибка с возвратом к списку, без вечного лоадера', async () => {
    const fetchMock = stubApi()

    renderAt('/admin/products/not-a-number')

    expect(await screen.findByRole('alert')).toHaveTextContent('некорректный адрес страницы')
    expect(screen.queryByText('Загрузка…')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Повторить' })).toBeNull()
    expect(screen.getByRole('link', { name: '← К списку' })).toHaveAttribute('href', '/admin/products')
    expect(productRequestCalls(fetchMock)).toHaveLength(0)
  })

  it('сбой создания: форма сохраняет введённое, кнопка снова доступна', async () => {
    stubApi({
      create: jsonResponse({ error: { code: 'INTERNAL_ERROR', message: 'Внутренняя ошибка' } }, 500),
    })

    renderAt('/admin/products/new')
    fillProductForm()
    fireEvent.click(screen.getByRole('button', { name: 'Создать' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('Внутренняя ошибка')
    expect(screen.getByLabelText('Название *')).toHaveValue(PRODUCT.name)
    await waitFor(() => expect(screen.getByRole('button', { name: 'Создать' })).toBeEnabled())
  })
})
