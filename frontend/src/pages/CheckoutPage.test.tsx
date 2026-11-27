import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { OrderResponse, Product } from '../shared/api/types'
import { ApiError } from '../shared/api/client'
import { addItem, clearCart, getCartItems } from '../shared/lib/cartStore'
import {
  clearDeliverySelection,
  getDeliverySelection,
  setDeliverySelection,
} from '../shared/lib/deliveryStore'
import { fetchDeliveryQuote } from '../features/delivery/api'
import { createOrder } from '../features/checkout/api'
import { pageHeroContent } from '../shared/content/pageHero'
import { CheckoutPage } from './CheckoutPage'

// Расчёт доставки в checkout повторно запрашивается у сервера (D-042): в store цен нет.
vi.mock('../features/delivery/api', () => ({
  fetchDeliveryQuote: vi.fn(),
}))

vi.mock('../features/checkout/api', () => ({
  createOrder: vi.fn(),
}))

const PRODUCT_A: Product = {
  id: 1,
  name: 'Плитка габбро-диабаз 80×80×50 мм',
  size_mm: '80x80x50',
  pcs_per_m2: 121,
  weight_per_m2: 123,
  price_byn_minor: 220000,
  price_byn_vat_minor: 242000,
  description: 'Описание A',
  images: [],
}

const DESTINATION = { lat: 54.123456, lon: 28.654321 }
const ADDRESS = 'ул. Комсомольская 39, Смолевичи'

const QUOTE = {
  currency: 'BYN',
  lines: [
    {
      product_id: 1,
      name: 'Плитка габбро-диабаз 80×80×50 мм',
      area_m2: 12.5,
      quantity: 1513,
      weight_kg: 1537.5,
      unit_price_minor: 242000,
      line_total_minor: 3025000,
    },
  ],
  products_total_minor: 3025000,
  total_weight_kg: 1537.5,
  distance_km: 10.42,
  transport: { tariff_id: 2, name: 'До 5 т', max_weight_kg: 5000 },
  delivery_total_minor: 11563,
  total_minor: 3036563,
}

const ORDER: OrderResponse = {
  order_number: 'GBR-20260914-7K2M4Q',
  status: 'new',
  delivery_method: 'delivery',
  currency: 'BYN',
  products_total_minor: 3025000,
  delivery_total_minor: 11563,
  total_minor: 3036563,
  distance_km: 10.42,
  total_weight_kg: 1537.5,
  lines: [
    {
      product_id: 1,
      name: 'Плитка габбро-диабаз 80×80×50 мм',
      area_m2: 12.5,
      quantity: 1513,
      weight_kg: 1537.5,
      unit_price_minor: 242000,
      line_total_minor: 3025000,
    },
  ],
  created_at: '2026-09-14T12:00:00Z',
}

const WAREHOUSE_SETTINGS = {
  company_name: 'Габбро-диабаз',
  contact_phone: '+375 (29) 123-45-67',
  contact_email: 'sales@gabbro.by',
  contact_address: 'г. Борисов, ул. Складская, 1',
  messengers: [],
  warehouse: { lat: 54.2279, lon: 28.505, address: 'г. Борисов, ул. Складская, 1' },
}

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as unknown as Response
}

function stubFetch(products: Product[] = [PRODUCT_A]) {
  vi.stubGlobal(
    'fetch',
    vi.fn((url: string) => {
      if (String(url).includes('/api/settings/public')) {
        return Promise.resolve(jsonResponse(WAREHOUSE_SETTINGS))
      }
      return Promise.resolve(jsonResponse({ items: products }))
    }),
  )
}

function renderPage() {
  return render(
    <MemoryRouter initialEntries={['/checkout']}>
      <CheckoutPage />
    </MemoryRouter>,
  )
}

function fillContacts(): void {
  fireEvent.change(screen.getByLabelText(/^Имя/), { target: { value: 'Иван Петров' } })
  fireEvent.change(screen.getByLabelText(/^Телефон/), { target: { value: '+375 (29) 123-45-67' } })
  fireEvent.change(screen.getByLabelText(/^Email/), { target: { value: 'ivan@example.com' } })
}

beforeEach(() => {
  clearCart()
  clearDeliverySelection()
  vi.mocked(fetchDeliveryQuote).mockReset()
  vi.mocked(createOrder).mockReset()
})

afterEach(() => {
  clearCart()
  clearDeliverySelection()
  vi.unstubAllGlobals()
})

describe('CheckoutPage — «каменная» полоса (D-044/D-045)', () => {
  it('полоса с заголовком «Оформление заказа», lead — первым абзацем контента', () => {
    stubFetch()
    const { container } = renderPage()
    expect(container.querySelector('.page-hero')).not.toBeNull()
    expect(screen.getByRole('heading', { level: 1, name: 'Оформление заказа' })).toBeInTheDocument()
    // D-045: в полосе только чип и заголовок; lead переехал в контент.
    expect(container.querySelector('.page-hero__lead')).toBeNull()
    expect(container.querySelector('.checkout-page')?.firstElementChild).toHaveClass('page-lead')
    expect(screen.getByText(pageHeroContent.checkout.lead)).toHaveClass('page-lead')
  })
})

describe('CheckoutPage — короткая форма после расчёта в корзине (D-042)', () => {
  it('пустая корзина — подсказка и переход в каталог', async () => {
    stubFetch()
    renderPage()

    expect(await screen.findByText('Корзина пуста — сначала добавьте товары.')).toBeInTheDocument()
  })

  it('прямой заход без выбора доставки: подсказка и ссылка в корзину, формы/карты нет', async () => {
    stubFetch()
    addItem(1, 12.5)
    renderPage()

    expect(await screen.findByText(/Сначала рассчитайте доставку в корзине/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Перейти в корзину' })).toHaveAttribute('href', '/cart')
    expect(screen.queryByRole('heading', { name: 'Данные для заказа' })).not.toBeInTheDocument()
    expect(document.querySelector('.delivery-map')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Рассчитать доставку' })).not.toBeInTheDocument()
    expect(fetchDeliveryQuote).not.toHaveBeenCalled()
  })

  it('выбор в store: сводка + форма, адрес предзаполнен, заказ с координатами, корзина/store очищены', async () => {
    stubFetch()
    vi.mocked(fetchDeliveryQuote).mockResolvedValue(QUOTE)
    vi.mocked(createOrder).mockResolvedValue(ORDER)
    addItem(1, 12.5)
    setDeliverySelection({ method: 'delivery', destination: DESTINATION, address: ADDRESS })
    renderPage()

    // Суммы заново запрошены у сервера по сохранённой точке (в хранилище цен нет).
    await waitFor(() =>
      expect(fetchDeliveryQuote).toHaveBeenCalledWith(
        [{ product_id: 1, area_m2: 12.5 }],
        DESTINATION,
        expect.anything(),
      ),
    )

    // Сводка доставки: адрес, расстояние, стоимость, «Изменить» → /cart.
    expect(await screen.findByText(ADDRESS)).toBeInTheDocument()
    expect(screen.getAllByText(/10,42 км/).length).toBeGreaterThan(0)
    expect(screen.getAllByText(/115,63 BYN/).length).toBeGreaterThan(0)
    expect(screen.getByRole('link', { name: 'Изменить' })).toHaveAttribute('href', '/cart')

    // Карты и кнопки расчёта на checkout нет.
    expect(document.querySelector('.delivery-map')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Рассчитать доставку' })).not.toBeInTheDocument()

    // Адрес из store предзаполнен (D-036/D-042).
    expect(screen.getByLabelText(/^Адрес доставки/)).toHaveValue(ADDRESS)
    expect(await screen.findByRole('heading', { name: 'Данные для заказа' })).toBeInTheDocument()

    fillContacts()
    fireEvent.click(screen.getByRole('button', { name: 'Оформить заказ' }))

    expect(await screen.findByRole('heading', { name: 'Заказ оформлен' })).toBeInTheDocument()
    expect(screen.getByText('GBR-20260914-7K2M4Q')).toBeInTheDocument()
    expect(vi.mocked(createOrder).mock.calls[0][0]).toMatchObject({
      delivery_method: 'delivery',
      address: ADDRESS,
      destination: DESTINATION,
      items: [{ product_id: 1, area_m2: 12.5 }],
    })

    await waitFor(() => expect(getCartItems()).toHaveLength(0))
    await waitFor(() => expect(getDeliverySelection()).toBeNull())
  })

  it('ошибка повторного расчёта: сообщение без цены, ссылка в корзину, формы нет', async () => {
    stubFetch()
    vi.mocked(fetchDeliveryQuote).mockRejectedValue(
      new ApiError('EXTERNAL_SERVICE_UNAVAILABLE', 502, 'Сервис недоступен', {}),
    )
    addItem(1, 12.5)
    setDeliverySelection({ method: 'delivery', destination: DESTINATION, address: ADDRESS })
    renderPage()

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('Сервис расчёта маршрута временно недоступен')
    expect(alert).not.toHaveTextContent('BYN')
    expect(screen.getByRole('link', { name: 'Вернуться в корзину' })).toHaveAttribute('href', '/cart')
    expect(screen.queryByRole('heading', { name: 'Данные для заказа' })).not.toBeInTheDocument()
  })

  it('самовывоз (D-030): адрес склада, доставка 0, заказ pickup без координат', async () => {
    stubFetch()
    vi.mocked(createOrder).mockResolvedValue({
      ...ORDER,
      delivery_method: 'pickup',
      delivery_total_minor: 0,
      total_minor: 3025000,
      distance_km: 0,
    })
    addItem(1, 12.5)
    setDeliverySelection({ method: 'pickup' })
    renderPage()

    expect(await screen.findByRole('heading', { name: 'Забрать со склада' })).toBeInTheDocument()
    expect(screen.getByText(WAREHOUSE_SETTINGS.warehouse.address)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Изменить' })).toHaveAttribute('href', '/cart')
    expect(screen.queryByLabelText(/^Адрес доставки/)).toBeNull()
    expect(fetchDeliveryQuote).not.toHaveBeenCalled()

    fillContacts()
    fireEvent.click(screen.getByRole('button', { name: 'Оформить заказ' }))

    expect(await screen.findByRole('heading', { name: 'Заказ оформлен' })).toBeInTheDocument()
    expect(screen.getByText(/самовывоз со склада/)).toBeInTheDocument()
    const payload = vi.mocked(createOrder).mock.calls[0][0]
    expect(payload.delivery_method).toBe('pickup')
    expect(payload.address).toBeUndefined()
    expect(payload.destination).toBeUndefined()
    await waitFor(() => expect(getDeliverySelection()).toBeNull())
  })

  it('недоступная позиция не попадает в расчёт и заказ (§40)', async () => {
    stubFetch()
    vi.mocked(fetchDeliveryQuote).mockResolvedValue(QUOTE)
    addItem(1, 12.5)
    addItem(999, 3)
    setDeliverySelection({ method: 'delivery', destination: DESTINATION, address: ADDRESS })
    renderPage()

    expect(await screen.findByText(/Товар #999 недоступен/)).toBeInTheDocument()
    await waitFor(() =>
      expect(fetchDeliveryQuote).toHaveBeenCalledWith([{ product_id: 1, area_m2: 12.5 }], DESTINATION, expect.anything()),
    )
  })
})
