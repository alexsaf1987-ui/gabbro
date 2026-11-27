import { useEffect, useState, type FormEvent } from 'react'
import type {
  CartQuoteItem,
  DeliveryMethod,
  DeliveryQuote,
  Destination,
  OrderRequest,
  OrderResponse,
} from '../../../shared/api/types'
import { formatBynFromMinor, formatQuantity, formatWeightKg } from '../../../shared/lib/money'
import { marketValue } from '../../../shared/content/market'
import type { CartSummary } from '../../cart/lib/summary'
import { createOrder } from '../api'
import { formatDistanceKm } from '../../delivery/lib/delivery'
import { describeOrderError } from '../lib/orderError'
import { EMPTY_ORDER_FORM, validateOrderForm, type OrderFormValues } from '../lib/validateOrder'

export interface CheckoutFormProps {
  /** Способ получения (D-030): при pickup карта/расчёт доставки не требуются. */
  method: DeliveryMethod
  /** Серверный расчёт (POST /api/delivery/quote): обязателен для доставки (D-004). */
  quote?: DeliveryQuote
  /** Координаты точки Б — для доставки (D-030). */
  destination?: Destination
  /** Адрес из калькулятора доставки (поиск/карта) — предзаполняет поле (D-036). */
  deliveryAddress?: string
  /** Позиции {product_id, area_m2} (D-013) — только они уходят на сервер. */
  items: CartQuoteItem[]
  /** Превью итогов для самовывоза (суммы всё равно пересчитает сервер). */
  pickupSummary?: CartSummary
  /** Заказ создан: номер и суммы ответа 201 (API.md §5.5). */
  onSuccess: (order: OrderResponse) => void
}

type FormStatus = 'idle' | 'submitting' | 'error'

/** Итог заказа (§16) + форма покупателя + отправка POST /api/orders (API.md §5.5).
 *  Стоимость на клиенте не считается: доставка — из серверного quote (§40), самовывоз —
 *  превью из каталога, итог — из ответа сервера. */
export function CheckoutForm({ method, quote, destination, deliveryAddress, items, pickupSummary, onSuccess }: CheckoutFormProps) {
  const [values, setValues] = useState<OrderFormValues>({ ...EMPTY_ORDER_FORM, address: deliveryAddress ?? '' })
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [status, setStatus] = useState<FormStatus>('idle')
  const [message, setMessage] = useState('')

  // Адрес из калькулятора доставки подставляется автоматически, но поле остаётся редактируемым:
  // ручная правка не сбрасывается, пока адрес в калькуляторе не изменится (D-036).
  useEffect(() => {
    if (deliveryAddress === undefined) return
    setValues((current) =>
      current.address === deliveryAddress ? current : { ...current, address: deliveryAddress },
    )
  }, [deliveryAddress])

  function update(field: keyof OrderFormValues, value: string): void {
    setValues((current) => ({ ...current, [field]: value }))
  }

  async function handleSubmit(event: FormEvent): Promise<void> {
    event.preventDefault()
    if (status === 'submitting') return

    const validationErrors = validateOrderForm(values, method)
    setErrors(validationErrors)
    setMessage('')
    if (Object.keys(validationErrors).length > 0) {
      setStatus('idle')
      return
    }
    if (method === 'delivery' && destination === undefined) {
      setStatus('error')
      setMessage('Выберите точку доставки на карте или найдите адрес и рассчитайте доставку.')
      return
    }

    setStatus('submitting')
    try {
      const comment = values.comment.trim()
      const payload: OrderRequest = {
        customer: {
          name: values.name.trim(),
          phone: values.phone.trim(),
          email: values.email.trim(),
        },
        delivery_method: method,
        comment: comment === '' ? null : comment,
        items,
      }
      if (method === 'delivery') {
        payload.address = values.address.trim()
        payload.destination = destination
      }
      const order = await createOrder(payload)
      onSuccess(order)
    } catch (error) {
      setStatus('error')
      setMessage(describeOrderError(error))
    }
  }

  return (
    <section className="checkout">
      <h2>Данные для заказа</h2>

      {method === 'delivery' && quote ? (
        <div className="checkout-summary">
          <h3>Итог заказа</h3>
          <ul className="checkout-summary__lines">
            {quote.lines.map((line) => (
              <li key={line.product_id} className="checkout-summary__line">
                <span className="checkout-summary__name">{line.name}</span>
                <span>{formatQuantity(line.quantity)}</span>
                <span>{formatWeightKg(line.weight_kg)}</span>
                <span className="checkout-summary__line-total">{formatBynFromMinor(line.line_total_minor)}</span>
              </li>
            ))}
          </ul>
          <dl className="checkout-summary__list">
            <div>
              <dt>Стоимость товаров (с НДС)</dt>
              <dd>{formatBynFromMinor(quote.products_total_minor)}</dd>
            </div>
            <div>
              <dt>Общий вес</dt>
              <dd>{formatWeightKg(quote.total_weight_kg)}</dd>
            </div>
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
              <dt>Стоимость доставки</dt>
              <dd>{formatBynFromMinor(quote.delivery_total_minor)}</dd>
            </div>
            <div className="checkout-summary__total-row">
              <dt>Итого</dt>
              <dd className="checkout-summary__total">{formatBynFromMinor(quote.total_minor)}</dd>
            </div>
          </dl>
          <p className="checkout-summary__note">
            Суммы рассчитаны сервером. После отправки сервер пересчитает их по актуальным данным.
          </p>
        </div>
      ) : (
        <div className="checkout-summary">
          <h3>Самовывоз со склада</h3>
          <dl className="checkout-summary__list">
            <div>
              <dt>Стоимость товаров с НДС (превью)</dt>
              <dd>{formatBynFromMinor(pickupSummary?.totalMinor ?? 0)}</dd>
            </div>
            <div>
              <dt>Общий вес</dt>
              <dd>{formatWeightKg(pickupSummary?.totalWeightKg ?? 0)}</dd>
            </div>
            <div>
              <dt>Стоимость доставки</dt>
              <dd>{formatBynFromMinor(0)}</dd>
            </div>
            <div className="checkout-summary__total-row">
              <dt>Итого (превью)</dt>
              <dd className="checkout-summary__total">{formatBynFromMinor(pickupSummary?.totalMinor ?? 0)}</dd>
            </div>
          </dl>
          <p className="checkout-summary__note">
            Доставки нет — заказ ждёт вас на складе. Точные суммы сервер пересчитает при оформлении.
          </p>
        </div>
      )}

      <form className="checkout-form" onSubmit={handleSubmit} noValidate>
        <h3>Контактные данные</h3>

        <div className="checkout-form__grid">
          <div className="checkout-form__field">
            <label htmlFor="checkout-name">Имя *</label>
            <input
              id="checkout-name"
              className="ym-disable-keys ym-hide-content"
              type="text"
              autoComplete="name"
              value={values.name}
              aria-invalid={Boolean(errors.name)}
              onChange={(event) => update('name', event.target.value)}
            />
            {errors.name && (
              <p className="checkout-form__error" role="alert">
                {errors.name}
              </p>
            )}
          </div>

          <div className="checkout-form__field">
            <label htmlFor="checkout-phone">Телефон *</label>
            <input
              id="checkout-phone"
              className="ym-disable-keys ym-hide-content"
              type="tel"
              autoComplete="tel"
              placeholder={marketValue('+375 (29) 123-45-67', '+7 (999) 123-45-67')}
              value={values.phone}
              aria-invalid={Boolean(errors.phone)}
              onChange={(event) => update('phone', event.target.value)}
            />
            {errors.phone && (
              <p className="checkout-form__error" role="alert">
                {errors.phone}
              </p>
            )}
          </div>

          <div className="checkout-form__field">
            <label htmlFor="checkout-email">Email *</label>
            <input
              id="checkout-email"
              className="ym-disable-keys ym-hide-content"
              type="email"
              autoComplete="email"
              value={values.email}
              aria-invalid={Boolean(errors.email)}
              onChange={(event) => update('email', event.target.value)}
            />
            {errors.email && (
              <p className="checkout-form__error" role="alert">
                {errors.email}
              </p>
            )}
          </div>

          {method === 'delivery' && (
            <div className="checkout-form__field">
              <label htmlFor="checkout-address">Адрес доставки *</label>
              <input
                id="checkout-address"
                className="ym-disable-keys ym-hide-content"
                type="text"
                autoComplete="street-address"
                value={values.address}
                aria-invalid={Boolean(errors.address)}
                onChange={(event) => update('address', event.target.value)}
              />
              {errors.address && (
                <p className="checkout-form__error" role="alert">
                  {errors.address}
                </p>
              )}
            </div>
          )}

          <div className="checkout-form__field checkout-form__field--wide">
            <label htmlFor="checkout-comment">Комментарий</label>
            <textarea
              id="checkout-comment"
              className="ym-disable-keys ym-hide-content"
              rows={3}
              value={values.comment}
              onChange={(event) => update('comment', event.target.value)}
            />
            {errors.comment && (
              <p className="checkout-form__error" role="alert">
                {errors.comment}
              </p>
            )}
          </div>
        </div>

        {status === 'error' && (
          <div className="checkout-form__error-box" role="alert">
            {message}
          </div>
        )}

        <button type="submit" className="button button--primary checkout-form__submit" disabled={status === 'submitting'}>
          {status === 'submitting' ? 'Отправляем…' : 'Оформить заказ'}
        </button>
      </form>
    </section>
  )
}
