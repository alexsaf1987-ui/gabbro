import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Product } from '../shared/api/types'
import { Header } from '../shared/ui/Header'
import { addItem, clearCart, getCartItems } from '../shared/lib/cartStore'
import {
  DELIVERY_STORAGE_KEY,
  clearDeliverySelection,
  getDeliverySelection,
} from '../shared/lib/deliveryStore'
import { CartPage } from './CartPage'
import { pageHeroContent } from '../shared/content/pageHero'

// Калькулятор (Leaflet + серверный quote) мокается: корзина проверяется отдельно (D-042).
vi.mock('../features/delivery/components/DeliveryCalculator', () => ({
  DeliveryCalculator: ({
    items,
    onQuoteChange,
    onDestinationChange,
    onAddressChange,
    warehouse,
  }: {
    items: Array<{ product_id: number }>
    onQuoteChange?: (quote: unknown) => void
    onDestinationChange?: (destination: { lat: number; lon: number }) => void
    onAddressChange?: (address: string) => void
    warehouse?: { lat: number; lon: number }
  }) => (
    <div data-testid="delivery-calculator">
      <span>позиций: {items.length}</span>
      <span data-testid="calc-warehouse">{warehouse ? `${warehouse.lat},${warehouse.lon}` : ''}</span>
      <button
        type="button"
        onClick={() => {
          onDestinationChange?.({ lat: 54.123456, lon: 28.654321 })
          onAddressChange?.('ул. Комсомольская 39, Смолевичи')
          onQuoteChange?.({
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
          })
        }}
      >
        получить-расчёт
      </button>
      <button type="button" onClick={() => onQuoteChange?.(null)}>
        сбросить-расчёт
      </button>
    </div>
  ),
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

const PRODUCT_B: Product = {
  id: 2,
  name: 'Плитка габбро-диабаз 100×100×100 мм',
  size_mm: '100x100x100',
  pcs_per_m2: 81,
  weight_per_m2: 259,
  price_byn_minor: 260000,
  price_byn_vat_minor: 286000,
  description: 'Описание B',
  images: [],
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

function mockApi(products: Product[], settings: unknown = WAREHOUSE_SETTINGS) {
  vi.stubGlobal(
    'fetch',
    vi.fn((url: string) => {
      if (String(url).includes('/api/settings/public')) return Promise.resolve(jsonResponse(settings))
      return Promise.resolve(jsonResponse({ items: products }))
    }),
  )
}

function mockProducts(products: Product[]) {
  mockApi(products)
}

function renderCart() {
  return render(
    <MemoryRouter initialEntries={['/cart']}>
      <Routes>
        <Route path="/cart" element={<CartPage />} />
        <Route path="/checkout" element={<div>Страница оформления (заглушка)</div>} />
      </Routes>
    </MemoryRouter>,
  )
}

beforeEach(() => {
  clearCart()
  clearDeliverySelection()
})

afterEach(() => {
  clearCart()
  clearDeliverySelection()
  vi.unstubAllGlobals()
})

describe('CartPage — «каменная» полоса (D-044/D-045)', () => {
  it('полоса с заголовком «Корзина», lead — первым абзацем контента', () => {
    mockProducts([PRODUCT_A])
    const { container } = renderCart()
    expect(container.querySelector('.page-hero')).not.toBeNull()
    expect(screen.getByRole('heading', { level: 1, name: 'Корзина' })).toBeInTheDocument()
    // D-045: в полосе только чип и заголовок; lead переехал в контент.
    expect(container.querySelector('.page-hero__lead')).toBeNull()
    expect(container.querySelector('.cart')?.firstElementChild).toHaveClass('page-lead')
    expect(screen.getByText(pageHeroContent.cart.lead)).toHaveClass('page-lead')
  })
})

describe('CartPage — состояния (§12)', () => {
  it('loading → пустая корзина с переходом в каталог', async () => {
    mockProducts([PRODUCT_A])
    renderCart()
    expect(screen.getByRole('status')).toHaveTextContent('Загрузка корзины')
    expect(await screen.findByText('Корзина пуста.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Перейти в каталог' })).toHaveAttribute('href', '/catalog')
  })

  it('транспортный сбой → понятная ошибка', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    addItem(1, 5)
    renderCart()
    expect(await screen.findByRole('alert')).toHaveTextContent('Не удалось связаться с сервером')
  })
})

describe('CartPage — позиции, превью §4 и итоги §12', () => {
  it('две позиции: строки и общие итоги по живым данным API', async () => {
    mockProducts([PRODUCT_A, PRODUCT_B])
    addItem(1, 12.5)
    addItem(2, 10)
    renderCart()

    expect(await screen.findByText(PRODUCT_A.name)).toBeInTheDocument()
    expect(screen.getByText(PRODUCT_B.name)).toBeInTheDocument()

    // строка A: 12.5 м² → 1513 шт / 1537.5 кг / 3 025 000 коп (с НДС, §5.4/D-039)
    expect(screen.getAllByText(/1\s*513\s*шт/).length).toBeGreaterThan(0)
    expect(screen.getAllByText(/1\s*537,5\s*кг/).length).toBeGreaterThan(0)
    expect(screen.getAllByText(/30\s*250,00 BYN/).length).toBeGreaterThan(0)

    // итоги: площадь 22.5, штук 2323, вес 4127.5, сумма 5 885 000 коп (3025000 + 2860000)
    expect(screen.getByText(/22,5\s*м²/)).toBeInTheDocument()
    expect(screen.getByText(/2\s*323\s*шт/)).toBeInTheDocument()
    expect(screen.getByText(/4\s*127,5\s*кг/)).toBeInTheDocument()
    expect(screen.getByText('Стоимость товаров (с НДС)')).toBeInTheDocument()
    expect(screen.getByText(/58\s*850,00 BYN/)).toBeInTheDocument()
  })

  it('изменение площади пересчитывает строку и итоги', async () => {
    mockProducts([PRODUCT_A, PRODUCT_B])
    addItem(1, 12.5)
    addItem(2, 10)
    renderCart()
    await screen.findByText(PRODUCT_A.name)

    const areaInputs = screen.getAllByLabelText('Площадь, м²')
    fireEvent.change(areaInputs[0], { target: { value: '13' } })

    await waitFor(() => {
      // строка A: 13 × 242000 = 3 146 000; итог 3 146 000 + 2 860 000 = 6 006 000
      expect(screen.getAllByText(/31\s*460,00 BYN/).length).toBeGreaterThan(0)
      expect(screen.getByText(/60\s*060,00 BYN/)).toBeInTheDocument()
      expect(screen.getAllByText(/1\s*573\s*шт/).length).toBeGreaterThan(0)
    })
    expect(getCartItems()).toEqual([
      { product_id: 1, area_m2: 13 },
      { product_id: 2, area_m2: 10 },
    ])
  })

  it('невалидная площадь не попадает в store и сбрасывается на blur (§40)', async () => {
    mockProducts([PRODUCT_A])
    addItem(1, 12.5)
    renderCart()
    await screen.findByText(PRODUCT_A.name)

    const input = screen.getByLabelText('Площадь, м²')
    fireEvent.change(input, { target: { value: '0' } })
    expect(screen.getByRole('alert')).toHaveTextContent('Площадь')
    expect(getCartItems()).toEqual([{ product_id: 1, area_m2: 12.5 }])

    fireEvent.blur(input)
    expect(input).toHaveValue('12,5')
    expect(getCartItems()).toEqual([{ product_id: 1, area_m2: 12.5 }])
  })

  it('удаление позиций и очистка корзины', async () => {
    mockProducts([PRODUCT_A, PRODUCT_B])
    addItem(1, 12.5)
    addItem(2, 10)
    renderCart()
    await screen.findByText(PRODUCT_A.name)

    fireEvent.click(screen.getAllByRole('button', { name: 'Удалить' })[0])
    await waitFor(() => expect(screen.queryByText(PRODUCT_A.name)).not.toBeInTheDocument())
    expect(getCartItems()).toEqual([{ product_id: 2, area_m2: 10 }])

    fireEvent.click(screen.getByRole('button', { name: 'Очистить корзину' }))
    expect(await screen.findByText('Корзина пуста.')).toBeInTheDocument()
    expect(getCartItems()).toEqual([])
  })

  it('штуки — справочно от площади: степпера нет, ввод площади пересчитывает количество (D-046)', async () => {
    mockProducts([PRODUCT_A])
    addItem(1, 12.5)
    renderCart()
    await screen.findByText(PRODUCT_A.name)

    expect(screen.queryByRole('button', { name: 'Увеличить количество' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Уменьшить количество' })).not.toBeInTheDocument()
    expect(screen.getAllByText(/≈1\s*513\s*шт/).length).toBeGreaterThan(0)

    fireEvent.change(screen.getByLabelText('Площадь, м²'), { target: { value: '13' } })

    expect(getCartItems()).toEqual([{ product_id: 1, area_m2: 13 }])
    await waitFor(() => expect(screen.getAllByText(/≈1\s*573\s*шт/).length).toBeGreaterThan(0))
  })

  it('удаление позиции обновляет бейдж корзины в шапке без перезагрузки (TASK-116)', async () => {
    mockProducts([PRODUCT_A, PRODUCT_B])
    addItem(1, 12.5)
    addItem(2, 10)
    render(
      <MemoryRouter initialEntries={['/cart']}>
        <Header />
        <CartPage />
      </MemoryRouter>,
    )
    await screen.findByText(PRODUCT_A.name)
    expect(screen.getByLabelText('позиций: 2')).toBeInTheDocument()

    fireEvent.click(screen.getAllByRole('button', { name: 'Удалить' })[0])

    await waitFor(() => expect(screen.getByLabelText('позиций: 1')).toBeInTheDocument())
    expect(getCartItems()).toEqual([{ product_id: 2, area_m2: 10 }])
  })

  it('недоступный товар (нет в GET /api/products) показан отдельно и не входит в итоги (§40)', async () => {
    mockProducts([PRODUCT_A])
    addItem(1, 10)
    addItem(999, 5)
    renderCart()
    await screen.findByText(PRODUCT_A.name)

    expect(screen.getByText(/Товар #999 недоступен/)).toBeInTheDocument()
    // итоги только по доступной позиции (с НДС): 10 м² × 242000 = 2 420 000
    expect(screen.getByText('Стоимость товаров (с НДС)')).toBeInTheDocument()
    expect(screen.getAllByText(/24\s*200,00 BYN/).length).toBeGreaterThan(0)
    expect(screen.getByText(/10\s*м²/)).toBeInTheDocument()

    fireEvent.click(within(screen.getByRole('alert')).getByRole('button', { name: 'Удалить' }))
    await waitFor(() => expect(screen.queryByText(/Товар #999 недоступен/)).not.toBeInTheDocument())
    expect(getCartItems()).toEqual([{ product_id: 1, area_m2: 10 }])
  })
})

describe('CartPage — способ получения и расчёт доставки (D-042)', () => {
  it('доставка: калькулятор, «Оформить заказ» заблокирована до расчёта, полный итог после', async () => {
    mockProducts([PRODUCT_A])
    addItem(1, 12.5)
    renderCart()
    await screen.findByText(PRODUCT_A.name)

    // По умолчанию — доставка: калькулятор показан, расчёт не выполнен.
    expect(screen.getByRole('radio', { name: 'Доставка' })).toBeChecked()
    expect(screen.getByTestId('delivery-calculator')).toHaveTextContent('позиций: 1')
    expect(screen.queryByRole('button', { name: 'Рассчитать доставку' })).not.toBeInTheDocument()

    const checkout = screen.getByRole('button', { name: 'Оформить заказ' })
    expect(checkout).toBeDisabled()
    expect(screen.getByText(/выберите точку Б и нажмите «Рассчитать доставку»/)).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'получить-расчёт' }))

    // Полный итог: товары 3 025 000 + доставка 11 563 = 3 036 563 (§40: суммы с сервера).
    await waitFor(() => expect(screen.getByText(/30\s*365,63 BYN/)).toBeInTheDocument())
    expect(screen.getByText(/115,63 BYN/)).toBeInTheDocument()
    expect(screen.getAllByText(/30\s*250,00 BYN/).length).toBeGreaterThan(0)
    expect(screen.getByRole('button', { name: 'Оформить заказ' })).toBeEnabled()

    // Выбор перенесён в checkout (D-042): только {method, destination, address}, без цен.
    expect(getDeliverySelection()).toEqual({
      method: 'delivery',
      destination: { lat: 54.123456, lon: 28.654321 },
      address: 'ул. Комсомольская 39, Смолевичи',
    })
    const stored = window.localStorage.getItem(DELIVERY_STORAGE_KEY) ?? ''
    expect(stored).not.toMatch(/minor|total|price|delivery_total/i)
  })

  it('«Оформить заказ» после расчёта ведёт на /checkout', async () => {
    mockProducts([PRODUCT_A])
    addItem(1, 12.5)
    renderCart()
    await screen.findByText(PRODUCT_A.name)

    fireEvent.click(screen.getByRole('button', { name: 'получить-расчёт' }))
    await waitFor(() => expect(screen.getByRole('button', { name: 'Оформить заказ' })).toBeEnabled())

    fireEvent.click(screen.getByRole('button', { name: 'Оформить заказ' }))
    expect(await screen.findByText('Страница оформления (заглушка)')).toBeInTheDocument()
  })

  it('изменение площади сбрасывает расчёт и блокирует оформление (D-042 п. 2)', async () => {
    mockProducts([PRODUCT_A])
    addItem(1, 12.5)
    renderCart()
    await screen.findByText(PRODUCT_A.name)

    fireEvent.click(screen.getByRole('button', { name: 'получить-расчёт' }))
    await waitFor(() => expect(screen.getByRole('button', { name: 'Оформить заказ' })).toBeEnabled())
    expect(getDeliverySelection()).not.toBeNull()

    fireEvent.change(screen.getByLabelText('Площадь, м²'), { target: { value: '13' } })

    await waitFor(() => expect(screen.getByRole('button', { name: 'Оформить заказ' })).toBeDisabled())
    // Суммы доставки больше не показываются до нового расчёта, выбор в store сброшен.
    expect(screen.queryByText(/115,63 BYN/)).not.toBeInTheDocument()
    expect(screen.getAllByText('—').length).toBeGreaterThanOrEqual(2)
    expect(getDeliverySelection()).toBeNull()
  })

  it('самовывоз: без карты/расчёта, доставка 0 BYN, адрес склада из настроек, кнопка активна', async () => {
    mockProducts([PRODUCT_A])
    addItem(1, 12.5)
    renderCart()
    await screen.findByText(PRODUCT_A.name)

    fireEvent.click(screen.getByRole('radio', { name: 'Самовывоз со склада' }))

    expect(screen.queryByTestId('delivery-calculator')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Рассчитать доставку' })).not.toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Забрать со склада' })).toBeInTheDocument()
    expect(screen.getByText(WAREHOUSE_SETTINGS.warehouse.address)).toBeInTheDocument()
    // Доставка 0 BYN и итог равен стоимости товаров (3 025 000 коп).
    expect(screen.getByText('Стоимость доставки')).toBeInTheDocument()
    expect(screen.getAllByText(/0,00 BYN/).length).toBeGreaterThan(0)
    expect(screen.getAllByText(/30\s*250,00 BYN/).length).toBeGreaterThan(0)

    const checkout = screen.getByRole('button', { name: 'Оформить заказ' })
    expect(checkout).toBeEnabled()
    expect(getDeliverySelection()).toEqual({ method: 'pickup' })

    fireEvent.click(checkout)
    expect(await screen.findByText('Страница оформления (заглушка)')).toBeInTheDocument()
  })

  it('координаты склада из настроек передаются в карту (D-052)', async () => {
    addItem(1, 12.5)
    mockApi([PRODUCT_A], {
      ...WAREHOUSE_SETTINGS,
      warehouse: { lat: 55.7558, lon: 37.6173, address: 'г. Москва, ул. Примерная, 1' },
    })
    renderCart()

    await waitFor(() => {
      expect(screen.getByTestId('calc-warehouse')).toHaveTextContent('55.7558,37.6173')
    })
  })

  it('fallback адреса склада при недоступных настройках (D-005)', async () => {
    mockApi([PRODUCT_A], null)
    vi.mocked(fetch).mockImplementation((url: unknown) => {
      if (String(url).includes('/api/settings/public')) return Promise.reject(new TypeError('Failed to fetch'))
      return Promise.resolve(jsonResponse({ items: [PRODUCT_A] }))
    })
    addItem(1, 12.5)
    renderCart()
    await screen.findByText(PRODUCT_A.name)

    // Координаты карты — fallback build-time конфига (D-005/D-052).
    expect(screen.getByTestId('calc-warehouse')).toHaveTextContent('54.2279,28.505')

    fireEvent.click(screen.getByRole('radio', { name: 'Самовывоз со склада' }))
    expect(screen.getByText('г. Борисов, ул. Примерная, 1')).toBeInTheDocument()
  })

  it('смена способа получения сбрасывает расчёт доставки и store', async () => {
    mockProducts([PRODUCT_A])
    addItem(1, 12.5)
    renderCart()
    await screen.findByText(PRODUCT_A.name)

    fireEvent.click(screen.getByRole('button', { name: 'получить-расчёт' }))
    await waitFor(() => expect(getDeliverySelection()?.method).toBe('delivery'))

    fireEvent.click(screen.getByRole('radio', { name: 'Самовывоз со склада' }))
    expect(getDeliverySelection()).toEqual({ method: 'pickup' })

    fireEvent.click(screen.getByRole('radio', { name: 'Доставка' }))
    expect(screen.getByRole('button', { name: 'Оформить заказ' })).toBeDisabled()
    expect(getDeliverySelection()).toBeNull()
  })

  it('очистка корзины очищает выбор доставки (D-042 п. 2)', async () => {
    mockProducts([PRODUCT_A])
    addItem(1, 12.5)
    renderCart()
    await screen.findByText(PRODUCT_A.name)

    fireEvent.click(screen.getByRole('button', { name: 'получить-расчёт' }))
    await waitFor(() => expect(getDeliverySelection()).not.toBeNull())

    fireEvent.click(screen.getByRole('button', { name: 'Очистить корзину' }))
    expect(await screen.findByText('Корзина пуста.')).toBeInTheDocument()
    await waitFor(() => expect(getDeliverySelection()).toBeNull())
  })
})
