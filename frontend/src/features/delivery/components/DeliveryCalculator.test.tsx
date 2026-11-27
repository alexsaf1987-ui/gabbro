import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../shared/api/client'
import type { DeliveryQuote } from '../../../shared/api/types'
import { fetchDeliveryQuote, geocodeAddress, reverseGeocode } from '../api'
import { DeliveryCalculator } from './DeliveryCalculator'

vi.mock('../api', () => ({
  geocodeAddress: vi.fn(),
  fetchDeliveryQuote: vi.fn(),
  reverseGeocode: vi.fn(),
}))

// Карта мокается: тестируем логику калькулятора, а не Leaflet.
vi.mock('./DeliveryMap', () => ({
  DeliveryMap: ({
    onPick,
    routeGeometry,
    warehouse,
  }: {
    onPick: (lat: number, lon: number) => void
    routeGeometry?: string | null
    warehouse?: { lat: number; lon: number }
  }) => (
    <>
      <button type="button" onClick={() => onPick(54.2, 28.6)}>
        выбрать-на-карте
      </button>
      <span data-testid="map-route">{routeGeometry ?? ''}</span>
      <span data-testid="map-warehouse">{warehouse ? `${warehouse.lat},${warehouse.lon}` : ''}</span>
    </>
  ),
}))

const ITEMS = [{ product_id: 1, area_m2: 12.5 }]

const QUOTE: DeliveryQuote = {
  currency: 'BYN',
  lines: [
    {
      product_id: 1,
      name: 'Плитка габбро-диабаз 80×80×50 мм',
      area_m2: 12.5,
      quantity: 1513,
      weight_kg: 1537.5,
      unit_price_minor: 220000,
      line_total_minor: 2750000,
    },
  ],
  products_total_minor: 2750000,
  total_weight_kg: 1537.5,
  distance_km: 10.42,
  route_geometry: '_p~iF~ps|U_ulLnnqC',
  transport: { tariff_id: 2, name: 'До 5 т', max_weight_kg: 5000 },
  delivery_total_minor: 11563,
  total_minor: 2761563,
}

afterEach(() => {
  vi.clearAllMocks()
})

beforeEach(() => {
  // По умолчанию обратный геокодинг даёт адрес рядом с точкой клика (D-034).
  vi.mocked(reverseGeocode).mockResolvedValue({ lat: 54.2, lon: 28.6, display_name: 'Борисов, улица Ленина, 10' })
})

function pickPointAndCalculate() {
  fireEvent.click(screen.getByRole('button', { name: 'выбрать-на-карте' }))
  fireEvent.click(screen.getByRole('button', { name: 'Рассчитать доставку' }))
}

describe('DeliveryCalculator (§13.4: стоимость только с сервера)', () => {
  it('координаты склада из настроек пробрасываются в карту (D-052)', () => {
    render(<DeliveryCalculator items={ITEMS} warehouse={{ lat: 55.7558, lon: 37.6173, label: 'Склад (г. Москва)' }} />)
    expect(screen.getByTestId('map-warehouse')).toHaveTextContent('55.7558,37.6173')
  })

  it('подсказка блока объясняет, что адрес вводят и подтверждают «Найти» (TASK-152)', () => {
    render(<DeliveryCalculator items={ITEMS} />)
    expect(
      screen.getByText(/введите «Город, улица, дом» и нажмите «Найти»/),
    ).toBeInTheDocument()
  })

  it('точка на карте → серверный расчёт отображается', async () => {
    vi.mocked(fetchDeliveryQuote).mockResolvedValue(QUOTE)
    render(<DeliveryCalculator items={ITEMS} />)

    pickPointAndCalculate()

    expect(await screen.findByText(/10,42\s*км/)).toBeInTheDocument()
    expect(screen.getByText(/До 5 т/)).toBeInTheDocument()
    expect(screen.getByText(/115,63 BYN/)).toBeInTheDocument()
    expect(screen.getByText(/27\s*500,00 BYN/)).toBeInTheDocument()
    expect(screen.getByText(/27\s*615,63 BYN/)).toBeInTheDocument()
    expect(fetchDeliveryQuote).toHaveBeenCalledWith(ITEMS, { lat: 54.2, lon: 28.6 })
  })

  it('передаёт геометрию маршрута на карту после расчёта и сбрасывает при смене точки (D-035)', async () => {
    vi.mocked(fetchDeliveryQuote).mockResolvedValue(QUOTE)
    render(<DeliveryCalculator items={ITEMS} />)
    expect(screen.getByTestId('map-route').textContent).toBe('')

    pickPointAndCalculate()

    await screen.findByText(/10,42\s*км/)
    expect(screen.getByTestId('map-route').textContent).toBe(QUOTE.route_geometry)

    // Новая точка — старый маршрут больше не показываем.
    fireEvent.click(screen.getByRole('button', { name: 'выбрать-на-карте' }))
    expect(screen.getByTestId('map-route').textContent).toBe('')
  })

  it('поиск адреса: кандидаты → выбор задаёт точку Б (TASK-113)', async () => {
    vi.mocked(geocodeAddress).mockResolvedValue([{ lat: 54.1, lon: 28.5, display_name: 'Минск, Беларусь' }])
    render(<DeliveryCalculator items={ITEMS} />)

    fireEvent.change(screen.getByLabelText('Адрес доставки'), { target: { value: 'Минск' } })
    fireEvent.click(screen.getByRole('button', { name: 'Найти' }))

    const candidate = await screen.findByRole('option', { name: 'Минск, Беларусь' })
    fireEvent.click(candidate)

    expect(screen.getByText(/54\.10000, 28\.50000/)).toBeInTheDocument()
    expect(geocodeAddress).toHaveBeenCalledWith('Минск', expect.any(AbortSignal))
    expect(screen.getByLabelText('Адрес доставки')).toHaveValue('Минск, Беларусь')
  })

  it('адрес не найден — сообщение, цена не считается', async () => {
    vi.mocked(geocodeAddress).mockResolvedValue([])
    render(<DeliveryCalculator items={ITEMS} />)

    fireEvent.change(screen.getByLabelText('Адрес доставки'), { target: { value: 'абракадабра' } })
    fireEvent.click(screen.getByRole('button', { name: 'Найти' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('Адрес не найден')
    expect(screen.queryByRole('listbox')).toBeNull()
    expect(fetchDeliveryQuote).not.toHaveBeenCalled()
  })

  it('OVERWEIGHT → сообщение, без стоимости (§14, §40)', async () => {
    vi.mocked(fetchDeliveryQuote).mockRejectedValue(
      new ApiError('OVERWEIGHT', 422, 'Слишком тяжело', { total_weight_kg: 12300000, max_weight_kg: 20000 }),
    )
    render(<DeliveryCalculator items={ITEMS} />)

    pickPointAndCalculate()

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('грузоподъёмность')
    expect(screen.queryByText(/BYN/)).not.toBeInTheDocument()
  })

  it('502 OSRM → сообщение без «ложной» цены (§13.4)', async () => {
    vi.mocked(fetchDeliveryQuote).mockRejectedValue(
      new ApiError('EXTERNAL_SERVICE_UNAVAILABLE', 502, 'Сервис недоступен', { service: 'osrm' }),
    )
    render(<DeliveryCalculator items={ITEMS} />)

    pickPointAndCalculate()

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('временно недоступен')
    expect(screen.queryByText(/BYN/)).not.toBeInTheDocument()
  })

  it('пустая корзина: калькулятор не считает', () => {
    render(<DeliveryCalculator items={[]} />)

    expect(screen.getByRole('alert')).toHaveTextContent('Корзина пуста')
    expect(screen.getByRole('button', { name: 'Рассчитать доставку' })).toBeDisabled()
  })

  it('checkoutHref → CTA «Перейти к оформлению» после серверного расчёта', async () => {
    vi.mocked(fetchDeliveryQuote).mockResolvedValue(QUOTE)
    render(
      <MemoryRouter>
        <DeliveryCalculator items={ITEMS} checkoutHref="/checkout" />
      </MemoryRouter>,
    )

    pickPointAndCalculate()

    const link = await screen.findByRole('link', { name: 'Перейти к оформлению' })
    expect(link).toHaveAttribute('href', '/checkout')
  })

  it('onQuoteChange/onDestinationChange получают точку и серверный расчёт (checkout)', async () => {
    vi.mocked(fetchDeliveryQuote).mockResolvedValue(QUOTE)
    const onQuoteChange = vi.fn()
    const onDestinationChange = vi.fn()
    render(
      <DeliveryCalculator items={ITEMS} onQuoteChange={onQuoteChange} onDestinationChange={onDestinationChange} />,
    )

    pickPointAndCalculate()

    expect(onDestinationChange).toHaveBeenCalledWith({ lat: 54.2, lon: 28.6 })
    await waitFor(() => expect(onQuoteChange).toHaveBeenCalledWith(QUOTE))
  })

  it('клик по карте: адрес подставляется обратным геокодингом (D-034)', async () => {
    const onAddressChange = vi.fn()
    render(<DeliveryCalculator items={ITEMS} onAddressChange={onAddressChange} />)

    fireEvent.click(screen.getByRole('button', { name: 'выбрать-на-карте' }))

    await waitFor(() => expect(reverseGeocode).toHaveBeenCalledWith(54.2, 28.6, expect.any(AbortSignal)))
    await waitFor(() => expect(screen.getByLabelText('Адрес доставки')).toHaveValue('Борисов, улица Ленина, 10'))
    expect(onAddressChange).toHaveBeenCalledWith('Борисов, улица Ленина, 10')
  })

  it('клик по карте: далёкий адрес не подставляется (D-034)', async () => {
    vi.mocked(reverseGeocode).mockResolvedValue({ lat: 54.9, lon: 28.6, display_name: 'Далёкий адрес' })
    render(<DeliveryCalculator items={ITEMS} />)

    fireEvent.click(screen.getByRole('button', { name: 'выбрать-на-карте' }))

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('Адрес не определён')
    expect(screen.getByLabelText('Адрес доставки')).toHaveValue('')
  })

  it('клик по карте: ошибка reverse → сообщение, точка Б сохранена', async () => {
    vi.mocked(reverseGeocode).mockRejectedValue(
      new ApiError('EXTERNAL_SERVICE_UNAVAILABLE', 502, 'Сервис недоступен', { service: 'nominatim' }),
    )
    const onDestinationChange = vi.fn()
    render(<DeliveryCalculator items={ITEMS} onDestinationChange={onDestinationChange} />)

    fireEvent.click(screen.getByRole('button', { name: 'выбрать-на-карте' }))

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('Адрес не определён')
    expect(onDestinationChange).toHaveBeenCalledWith({ lat: 54.2, lon: 28.6 })
  })
})