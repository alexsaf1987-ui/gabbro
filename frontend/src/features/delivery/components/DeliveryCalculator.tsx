import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import type { CartQuoteItem, DeliveryQuote } from '../../../shared/api/types'
import { formatBynFromMinor, formatWeightKg } from '../../../shared/lib/money'
import { fetchDeliveryQuote, reverseGeocode } from '../api'
import type { WarehouseConfig } from '../config'
import { formatDestination, formatDistanceKm, isReverseResultUsable, type LatLon } from '../lib/delivery'
import { describeDeliveryError } from '../lib/errors'
import { AddressAutocomplete } from './AddressAutocomplete'
import { DeliveryMap } from './DeliveryMap'

type RequestStatus = 'idle' | 'loading' | 'error'

export interface DeliveryCalculatorProps {
  /** Доступные позиции корзины: {product_id, area_m2} (D-013). */
  items: CartQuoteItem[]
  /** Серверный расчёт получен/сброшен (checkout использует для формы заказа). */
  onQuoteChange?: (quote: DeliveryQuote | null) => void
  /** Точка Б выбрана/сброшена (checkout передаёт координаты в POST /api/orders). */
  onDestinationChange?: (destination: LatLon | null) => void
  /** Адрес точки Б изменился (поиск, клик по карте, ручной ввод) — D-036. */
  onAddressChange?: (address: string) => void
  /** Если задан — после расчёта показывается переход к оформлению заказа (§39). */
  checkoutHref?: string
  /** Точка А карты — координаты склада из настроек §5.9 (D-052); без prop — build-time конфиг (D-005). */
  warehouse?: WarehouseConfig
}

/** Карта точки Б + серверный расчёт доставки (API.md §5.4/§5.10).
 *  Клиент не считает стоимость: все суммы приходят из ответа сервера (§13.4, D-004). */
export function DeliveryCalculator({ items, onQuoteChange, onDestinationChange, onAddressChange, checkoutHref, warehouse }: DeliveryCalculatorProps) {
  const [destination, setDestination] = useState<{ lat: number; lon: number } | null>(null)
  const [address, setAddress] = useState('')
  const [addressMessage, setAddressMessage] = useState('')
  const [quote, setQuote] = useState<DeliveryQuote | null>(null)
  const [quoteStatus, setQuoteStatus] = useState<RequestStatus>('idle')
  const [quoteMessage, setQuoteMessage] = useState('')
  const reverseAbortRef = useRef<AbortController | null>(null)

  // Адрес не только показывается, но и уходит в форму заказа (D-036).
  function updateAddress(next: string): void {
    setAddress(next)
    setAddressMessage('')
    onAddressChange?.(next)
  }

  useEffect(() => () => reverseAbortRef.current?.abort(), [])

  function chooseDestination(lat: number, lon: number) {
    setDestination({ lat, lon })
    setQuote(null)
    setQuoteStatus('idle')
    setQuoteMessage('')
    onDestinationChange?.({ lat, lon })
    onQuoteChange?.(null)
  }

  // Клик по карте: точку ставим сразу, адрес подтягиваем обратным геокодингом (D-034).
  async function handleMapPick(lat: number, lon: number): Promise<void> {
    chooseDestination(lat, lon)
    setAddressMessage('')
    reverseAbortRef.current?.abort()
    const controller = new AbortController()
    reverseAbortRef.current = controller
    try {
      const result = await reverseGeocode(lat, lon, controller.signal)
      if (controller.signal.aborted) return
      if (result.display_name !== '' && isReverseResultUsable({ lat, lon }, result)) {
        updateAddress(result.display_name)
      } else {
        setAddressMessage('Адрес не определён — уточните вручную.')
      }
    } catch (error) {
      if (error instanceof DOMException && error.name === 'AbortError') return
      setAddressMessage('Адрес не определён — уточните вручную.')
    }
  }

  async function handleCalculate() {
    if (!destination || items.length === 0 || quoteStatus === 'loading') return
    setQuoteStatus('loading')
    setQuoteMessage('')
    try {
      const result = await fetchDeliveryQuote(items, destination)
      setQuote(result)
      setQuoteStatus('idle')
      onQuoteChange?.(result)
    } catch (error) {
      setQuote(null)
      setQuoteStatus('error')
      setQuoteMessage(describeDeliveryError(error))
      onQuoteChange?.(null)
    }
  }

  return (
    <section className="delivery">
      <h2>Расчёт доставки</h2>
      <p className="delivery__hint">
        Точка А — склад. Укажите точку Б: кликните по карте или введите «Город, улица, дом» и нажмите «Найти».
        Стоимость доставки рассчитывает сервер по фактическому маршруту.
      </p>

      <DeliveryMap
        destination={destination}
        routeGeometry={quote?.route_geometry ?? null}
        onPick={handleMapPick}
        warehouse={warehouse}
      />

      <AddressAutocomplete
        value={address}
        onValueChange={updateAddress}
        onSelect={(candidate) => chooseDestination(candidate.lat, candidate.lon)}
      />

      {addressMessage && (
        <p className="delivery__message" role="alert">
          {addressMessage}
        </p>
      )}

      <div className="delivery-destination">
        <p>
          <strong>Точка Б:</strong>{' '}
          {destination ? formatDestination(destination) : 'не выбрана'}
        </p>
        <button
          type="button"
          className="button button--primary"
          onClick={handleCalculate}
          disabled={!destination || items.length === 0 || quoteStatus === 'loading'}
        >
          {quoteStatus === 'loading' ? 'Расчёт…' : 'Рассчитать доставку'}
        </button>
      </div>

      {items.length === 0 && (
        <p className="delivery__message" role="alert">
          Корзина пуста — добавьте товары в каталоге.
        </p>
      )}

      {quoteStatus === 'error' && (
        <div className="delivery__error" role="alert">
          {quoteMessage}
        </div>
      )}

      {quote && (
        <div className="delivery-quote">
          <h3>Стоимость доставки</h3>
          <dl className="delivery-quote__list">
            <div>
              <dt>Расстояние</dt>
              <dd>{formatDistanceKm(quote.distance_km)}</dd>
            </div>
            <div>
              <dt>Транспорт</dt>
              <dd>
                {quote.transport.name} (до {formatWeightKg(quote.transport.max_weight_kg)})
              </dd>
            </div>
            <div>
              <dt>Вес заказа</dt>
              <dd>{formatWeightKg(quote.total_weight_kg)}</dd>
            </div>
            <div>
              <dt>Стоимость товаров</dt>
              <dd>{formatBynFromMinor(quote.products_total_minor)}</dd>
            </div>
            <div>
              <dt>Стоимость доставки</dt>
              <dd>{formatBynFromMinor(quote.delivery_total_minor)}</dd>
            </div>
            <div>
              <dt>Итого</dt>
              <dd className="delivery-quote__total">{formatBynFromMinor(quote.total_minor)}</dd>
            </div>
          </dl>
          <p className="delivery-quote__note">Суммы рассчитаны сервером по актуальным данным.</p>
          {checkoutHref && (
            <p className="delivery-quote__actions">
              <Link className="button button--primary" to={checkoutHref}>
                Перейти к оформлению
              </Link>
            </p>
          )}
        </div>
      )}
    </section>
  )
}