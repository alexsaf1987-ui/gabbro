import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../shared/api/client'
import type { DeliveryQuote, OrderResponse } from '../../../shared/api/types'
import { createOrder } from '../api'
import { CheckoutForm } from './CheckoutForm'

vi.mock('../api', () => ({
  createOrder: vi.fn(),
}))

const QUOTE: DeliveryQuote = {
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
  lines: [],
  created_at: '2026-09-14T12:00:00Z',
}

const PROPS = {
  method: 'delivery' as const,
  quote: QUOTE,
  destination: { lat: 54.123456, lon: 28.654321 },
  items: [{ product_id: 1, area_m2: 12.5 }],
}

function fillValidForm(): void {
  fireEvent.change(screen.getByLabelText(/^Имя/), { target: { value: 'Иван Петров' } })
  fireEvent.change(screen.getByLabelText(/^Телефон/), { target: { value: '+375 (29) 123-45-67' } })
  fireEvent.change(screen.getByLabelText(/^Email/), { target: { value: 'ivan@example.com' } })
  fireEvent.change(screen.getByLabelText(/^Адрес доставки/), { target: { value: 'г. Минск, ул. Примерная, 10' } })
}

afterEach(() => {
  vi.clearAllMocks()
  vi.unstubAllEnvs()
})

describe('CheckoutForm (§16, API.md §5.5)', () => {
  it('итог заказа — числа только с сервера (D-004), суммы с НДС (D-039)', () => {
    render(<CheckoutForm {...PROPS} onSuccess={vi.fn()} />)

    expect(screen.getByText(/10,42\s*км/)).toBeInTheDocument()
    expect(screen.getByText(/До 5 т/)).toBeInTheDocument()
    expect(screen.getByText(/115,63 BYN/)).toBeInTheDocument()
    expect(screen.getByText('Стоимость товаров (с НДС)')).toBeInTheDocument()
    expect(screen.getByText(/30\s*365,63 BYN/)).toBeInTheDocument()
  })

  it('клиентская валидация §9: пустая форма не отправляется', () => {
    render(<CheckoutForm {...PROPS} onSuccess={vi.fn()} />)

    fireEvent.click(screen.getByRole('button', { name: 'Оформить заказ' }))

    expect(screen.getByText(/^Имя:/)).toBeInTheDocument()
    expect(screen.getByText(/^Телефон:/)).toBeInTheDocument()
    expect(screen.getByText(/^Email:/)).toBeInTheDocument()
    expect(screen.getByText(/^Адрес:/)).toBeInTheDocument()
    expect(createOrder).not.toHaveBeenCalled()
  })

  it('успешная отправка: поля §5.5, без цен; onSuccess с номером', async () => {
    vi.mocked(createOrder).mockResolvedValue(ORDER)
    const onSuccess = vi.fn()
    render(<CheckoutForm {...PROPS} onSuccess={onSuccess} />)

    fillValidForm()
    fireEvent.change(screen.getByLabelText(/^Комментарий/), { target: { value: 'Позвонить за час' } })
    fireEvent.click(screen.getByRole('button', { name: 'Оформить заказ' }))

    await waitFor(() => expect(onSuccess).toHaveBeenCalledWith(ORDER))
    expect(createOrder).toHaveBeenCalledWith({
      customer: { name: 'Иван Петров', phone: '+375 (29) 123-45-67', email: 'ivan@example.com' },
      delivery_method: 'delivery',
      address: 'г. Минск, ул. Примерная, 10',
      destination: { lat: 54.123456, lon: 28.654321 },
      comment: 'Позвонить за час',
      items: [{ product_id: 1, area_m2: 12.5 }],
    })
  })

  it('пустой комментарий отправляется как null', async () => {
    vi.mocked(createOrder).mockResolvedValue(ORDER)
    render(<CheckoutForm {...PROPS} onSuccess={vi.fn()} />)

    fillValidForm()
    fireEvent.click(screen.getByRole('button', { name: 'Оформить заказ' }))

    await waitFor(() => expect(createOrder).toHaveBeenCalled())
    expect(vi.mocked(createOrder).mock.calls[0][0].comment).toBeNull()
  })

  it('502 — сообщение без «ложной» цены; заказ не оформлен (§40)', async () => {
    vi.mocked(createOrder).mockRejectedValue(
      new ApiError('EXTERNAL_SERVICE_UNAVAILABLE', 502, 'Сервис недоступен', { service: 'osrm' }),
    )
    render(<CheckoutForm {...PROPS} onSuccess={vi.fn()} />)

    fillValidForm()
    fireEvent.click(screen.getByRole('button', { name: 'Оформить заказ' }))

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('Заказ не оформлен')
    expect(alert).not.toHaveTextContent('BYN')
  })

  it('OVERWEIGHT — сообщение с максимумом, без суммы', async () => {
    vi.mocked(createOrder).mockRejectedValue(
      new ApiError('OVERWEIGHT', 422, 'Превышение', { total_weight_kg: 30000, max_weight_kg: 20000 }),
    )
    render(<CheckoutForm {...PROPS} onSuccess={vi.fn()} />)

    fillValidForm()
    fireEvent.click(screen.getByRole('button', { name: 'Оформить заказ' }))

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('грузоподъёмность')
    expect(alert).not.toHaveTextContent('BYN')
  })

  it('во время отправки кнопка заблокирована (повторная отправка невозможна)', async () => {
    let resolveOrder: (order: OrderResponse) => void = () => {}
    vi.mocked(createOrder).mockImplementation(
      () => new Promise<OrderResponse>((resolve) => (resolveOrder = resolve)),
    )
    render(<CheckoutForm {...PROPS} onSuccess={vi.fn()} />)

    fillValidForm()
    const submit = screen.getByRole('button', { name: 'Оформить заказ' })
    fireEvent.click(submit)

    const pending = await screen.findByRole('button', { name: 'Отправляем…' })
    expect(pending).toBeDisabled()
    fireEvent.click(pending)
    expect(createOrder).toHaveBeenCalledTimes(1)

    resolveOrder(ORDER)
    await waitFor(() => expect(createOrder).toHaveBeenCalledTimes(1))
  })

  it('самовывоз (D-030): без адреса/карты, payload delivery_method=pickup, доставка 0', async () => {
    const pickupOrder: OrderResponse = {
      ...ORDER,
      delivery_method: 'pickup',
      delivery_total_minor: 0,
      total_minor: 3025000,
      distance_km: 0,
    }
    vi.mocked(createOrder).mockResolvedValue(pickupOrder)
    const onSuccess = vi.fn()
    render(
      <CheckoutForm
        method="pickup"
        items={PROPS.items}
        pickupSummary={{ totalAreaM2: 12.5, totalQuantity: 1513, totalWeightKg: 1537.5, totalMinor: 3025000, availableLines: 1 }}
        onSuccess={onSuccess}
      />,
    )

    // Адреса доставки в форме нет; итог — превью из каталога.
    expect(screen.queryByLabelText(/^Адрес доставки/)).toBeNull()
    expect(screen.getByText(/Самовывоз со склада/)).toBeInTheDocument()
    // Превью итога: стоимость товаров (с НДС) и итог совпадают (доставка 0) — минимум одно значение.
    expect(screen.getByText('Стоимость товаров с НДС (превью)')).toBeInTheDocument()
    expect(screen.getAllByText(/30\s*250,00 BYN/).length).toBeGreaterThan(0)

    fireEvent.change(screen.getByLabelText(/^Имя/), { target: { value: 'Иван Петров' } })
    fireEvent.change(screen.getByLabelText(/^Телефон/), { target: { value: '+375 (29) 123-45-67' } })
    fireEvent.change(screen.getByLabelText(/^Email/), { target: { value: 'ivan@example.com' } })
    fireEvent.click(screen.getByRole('button', { name: 'Оформить заказ' }))

    await waitFor(() => expect(onSuccess).toHaveBeenCalledWith(pickupOrder))
    const payload = vi.mocked(createOrder).mock.calls[0][0]
    expect(payload.delivery_method).toBe('pickup')
    expect(payload.address).toBeUndefined()
    expect(payload.destination).toBeUndefined()
    expect(payload.comment).toBeNull()
  })

  it('D-036: адрес из калькулятора предзаполняет поле и уходит в заказ', async () => {
    vi.mocked(createOrder).mockResolvedValue(ORDER)
    render(
      <CheckoutForm {...PROPS} deliveryAddress="ул. Комсомольская 39, Смолевичи" onSuccess={vi.fn()} />,
    )

    expect(screen.getByLabelText(/^Адрес доставки/)).toHaveValue('ул. Комсомольская 39, Смолевичи')
    fireEvent.change(screen.getByLabelText(/^Имя/), { target: { value: 'Иван Петров' } })
    fireEvent.change(screen.getByLabelText(/^Телефон/), { target: { value: '+375 (29) 123-45-67' } })
    fireEvent.change(screen.getByLabelText(/^Email/), { target: { value: 'ivan@example.com' } })
    fireEvent.click(screen.getByRole('button', { name: 'Оформить заказ' }))

    await waitFor(() => expect(createOrder).toHaveBeenCalled())
    expect(vi.mocked(createOrder).mock.calls[0][0].address).toBe('ул. Комсомольская 39, Смолевичи')
  })

  it('D-036: ручная правка поля не сбрасывается, новое значение калькулятора подставляется', async () => {
    const { rerender } = render(
      <CheckoutForm {...PROPS} deliveryAddress="Смолевичи, Комсомольская 39" onSuccess={vi.fn()} />,
    )
    const input = screen.getByLabelText(/^Адрес доставки/)

    fireEvent.change(input, { target: { value: 'Смолевичи, Комсомольская 39, кв. 5' } })
    expect(input).toHaveValue('Смолевичи, Комсомольская 39, кв. 5')

    // Новый выбор точки в калькуляторе — поле обновляется.
    rerender(<CheckoutForm {...PROPS} deliveryAddress="Минск, улица Ленина 10" onSuccess={vi.fn()} />)
    await waitFor(() => expect(input).toHaveValue('Минск, улица Ленина 10'))
  })
})

describe('демо-профиль «Москва»: подсказки форм (D-053)', () => {
  it('без профиля плейсхолдер телефона — BY-дефолт', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', '')
    render(<CheckoutForm {...PROPS} onSuccess={vi.fn()} />)

    expect(screen.getByLabelText(/^Телефон/)).toHaveAttribute('placeholder', '+375 (29) 123-45-67')
  })

  it('в профиле moscow плейсхолдер телефона — +7', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')
    render(<CheckoutForm {...PROPS} onSuccess={vi.fn()} />)

    expect(screen.getByLabelText(/^Телефон/)).toHaveAttribute('placeholder', '+7 (999) 123-45-67')
  })
})