import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { ApiError } from '../shared/api/client'
import type { DeliveryQuote, OrderResponse, Product } from '../shared/api/types'
import { fetchCartProducts } from '../features/cart/api'
import { summarizeCart } from '../features/cart/lib/summary'
import { fetchPublicSettings } from '../features/contact/api'
import { CheckoutForm } from '../features/checkout/components/CheckoutForm'
import { fetchDeliveryQuote } from '../features/delivery/api'
import { formatDistanceKm } from '../features/delivery/lib/delivery'
import { describeDeliveryError } from '../features/delivery/lib/errors'
import { pageHeroContent } from '../shared/content/pageHero'
import { SEOTexts } from '../shared/content/seo'
import { siteContent } from '../shared/content/site'
import { usePageMeta } from '../shared/lib/usePageMeta'
import { PageHero } from '../shared/ui/PageHero'
import { PageLead } from '../shared/ui/PageLead'
import { clearCart, useCartItems } from '../shared/lib/cartStore'
import { clearDeliverySelection, useDeliverySelection } from '../shared/lib/deliveryStore'
import { formatAreaM2, formatBynFromMinor, formatQuantity, formatWeightKg } from '../shared/lib/money'

type PageStatus = 'loading' | 'error' | 'ready'
type QuoteStatus = 'idle' | 'loading' | 'error'

const STATUS_LABELS: Record<string, string> = {
  new: 'Новый',
  confirmed: 'Подтверждён',
  in_progress: 'В работе',
  completed: 'Выполнен',
  cancelled: 'Отменён',
}

/** Страница оформления заказа (§16, API.md §5.5, D-042): расчёт доставки уже сделан в корзине,
 *  здесь — короткая сводка (адрес/расстояние/стоимость) + форма покупателя. Суммы заново
 *  запрашиваются у сервера по сохранённой точке (цены в localStorage не хранятся, §40/D-004). */
export function CheckoutPage() {
  usePageMeta({ title: SEOTexts.checkout.title, description: SEOTexts.checkout.description })
  const items = useCartItems()
  const selection = useDeliverySelection()
  const [status, setStatus] = useState<PageStatus>('loading')
  const [products, setProducts] = useState<Product[]>([])
  const [errorMessage, setErrorMessage] = useState('')
  const [quote, setQuote] = useState<DeliveryQuote | null>(null)
  const [quoteStatus, setQuoteStatus] = useState<QuoteStatus>('idle')
  const [quoteMessage, setQuoteMessage] = useState('')
  const [order, setOrder] = useState<OrderResponse | null>(null)
  // Адрес склада для самовывоза: GET /api/settings/public (§5.9), fallback — site.ts (D-005/D-030).
  const [warehouseAddress, setWarehouseAddress] = useState(siteContent.address)

  useEffect(() => {
    const controller = new AbortController()

    fetchCartProducts(controller.signal)
      .then((list) => {
        setProducts(list)
        setStatus('ready')
      })
      .catch((error: unknown) => {
        if (error instanceof DOMException && error.name === 'AbortError') return
        setErrorMessage(error instanceof ApiError ? error.message : 'Не удалось получить данные каталога')
        setStatus('error')
      })

    return () => controller.abort()
  }, [])

  // Заказ создан — корзина и перенесённый выбор доставки больше не нужны (§18, D-042).
  useEffect(() => {
    if (!order) return
    clearCart()
    clearDeliverySelection()
  }, [order])

  // Самовывоз (D-030): показываем фактический адрес склада из настроек.
  useEffect(() => {
    const controller = new AbortController()
    fetchPublicSettings(controller.signal)
      .then((settings) => setWarehouseAddress(settings.warehouse.address))
      .catch(() => {
        // Fallback из site.ts — страница оформления не ломается без API/settings.
      })
    return () => controller.abort()
  }, [])

  const productsById = useMemo(() => new Map(products.map((product) => [product.id, product])), [products])
  const availableItems = items
    .filter((item) => productsById.has(item.product_id))
    .map((item) => ({ product_id: item.product_id, area_m2: item.area_m2 }))
  const unavailableItems = items.filter((item) => !productsById.has(item.product_id))
  // Превью итогов самовывоза (D-030): точные суммы вернёт сервер в ответе 201.
  const pickupSummary = summarizeCart(availableItems, productsById)

  const deliveryDestination = selection?.method === 'delivery' ? selection.destination : null
  const deliveryAddress = selection?.method === 'delivery' ? selection.address : ''
  // Подпись состава корзины: изменение состава — новый расчёт (эффект получает новые items).
  const itemsSignature = items.map((item) => `${item.product_id}:${item.area_m2}`).join('|')

  // Тихий перезапрос серверного расчёта (D-042 п. 2): в хранилище лежит только выбор,
  // суммы всегда приходят с сервера — «ложная» цена после подмены localStorage невозможна (§40).
  useEffect(() => {
    if (status !== 'ready' || order !== null || deliveryDestination === null) return

    const requestItems = items
      .filter((item) => productsById.has(item.product_id))
      .map((item) => ({ product_id: item.product_id, area_m2: item.area_m2 }))
    if (requestItems.length === 0) {
      setQuote(null)
      setQuoteStatus('error')
      setQuoteMessage('В корзине нет доступных товаров — вернитесь в корзину и обновите состав заказа.')
      return
    }

    const controller = new AbortController()
    setQuoteStatus('loading')
    setQuoteMessage('')
    fetchDeliveryQuote(requestItems, deliveryDestination, controller.signal)
      .then((result) => {
        if (controller.signal.aborted) return
        setQuote(result)
        setQuoteStatus('idle')
      })
      .catch((error: unknown) => {
        if (error instanceof DOMException && error.name === 'AbortError') return
        setQuote(null)
        setQuoteStatus('error')
        setQuoteMessage(describeDeliveryError(error))
      })

    return () => controller.abort()
  }, [status, order, deliveryDestination, items, productsById, itemsSignature])

  return (
    <>
      <PageHero eyebrow={pageHeroContent.checkout.eyebrow} title={pageHeroContent.checkout.title} />
      <section className="container checkout-page">
        <PageLead>{pageHeroContent.checkout.lead}</PageLead>

        {status === 'loading' && (
          <p className="catalog__status" role="status">
            Загрузка данных…
          </p>
        )}

        {status === 'error' && (
          <div className="catalog__error" role="alert">
            <p>{errorMessage}</p>
            <button type="button" className="button" onClick={() => window.location.reload()}>
              Повторить
            </button>
          </div>
        )}

        {status === 'ready' && order && (
          <div className="checkout-success">
            <h2>Заказ оформлен</h2>
            <p className="checkout-success__number">
              Номер заказа: <strong>{order.order_number}</strong>
            </p>
            <p>
              Статус: {STATUS_LABELS[order.status] ?? order.status}. Способ получения:{' '}
              {order.delivery_method === 'pickup' ? 'самовывоз со склада' : 'доставка'}. Мы свяжемся с вами для
              подтверждения.
            </p>
            <dl className="checkout-summary__list">
              <div>
                <dt>Стоимость товаров (с НДС)</dt>
                <dd>{formatBynFromMinor(order.products_total_minor)}</dd>
              </div>
              <div>
                <dt>Стоимость доставки</dt>
                <dd>{formatBynFromMinor(order.delivery_total_minor)}</dd>
              </div>
              <div>
                <dt>Расстояние</dt>
                <dd>{formatDistanceKm(order.distance_km)}</dd>
              </div>
              <div>
                <dt>Общий вес</dt>
                <dd>{formatWeightKg(order.total_weight_kg)}</dd>
              </div>
              <div className="checkout-summary__total-row">
                <dt>Итого</dt>
                <dd className="checkout-summary__total">{formatBynFromMinor(order.total_minor)}</dd>
              </div>
            </dl>
            <ul className="checkout-summary__lines">
              {order.lines.map((line) => (
                <li key={line.product_id} className="checkout-summary__line">
                  <span className="checkout-summary__name">{line.name}</span>
                  <span>{formatAreaM2(line.area_m2)}</span>
                  <span>{formatQuantity(line.quantity)}</span>
                  <span>{formatWeightKg(line.weight_kg)}</span>
                  <span className="checkout-summary__line-total">{formatBynFromMinor(line.line_total_minor)}</span>
                </li>
              ))}
            </ul>
            <Link className="button button--primary" to="/catalog">
              Вернуться в каталог
            </Link>
          </div>
        )}

        {status === 'ready' && !order && items.length === 0 && (
          <div className="cart__empty">
            <p>Корзина пуста — сначала добавьте товары.</p>
            <Link className="button button--primary" to="/catalog">
              Перейти в каталог
            </Link>
          </div>
        )}

        {status === 'ready' && !order && items.length > 0 && (
          <>
            {unavailableItems.length > 0 && (
              <div className="cart-unavailable" role="alert">
                <h2>Недоступные позиции</h2>
                {unavailableItems.map((item) => (
                  <div key={item.product_id} className="cart-unavailable__row">
                    <span>Товар #{item.product_id} недоступен и не будет включён в заказ.</span>
                  </div>
                ))}
              </div>
            )}

            {availableItems.length === 0 ? (
              <div className="checkout-page__hint" role="status">
                <p>В корзине нет доступных товаров — обновите состав заказа.</p>
                <Link className="button button--primary" to="/cart">
                  Перейти в корзину
                </Link>
              </div>
            ) : selection === null ? (
              // Прямой заход без выбора доставки (закладка/ссылка): сначала расчёт в корзине (D-042 п. 3).
              <div className="checkout-page__hint" role="status">
                <p>
                  Сначала рассчитайте доставку в корзине: выберите точку Б на карте и нажмите «Рассчитать доставку» —
                  после этого здесь появится форма заказа.
                </p>
                <Link className="button button--primary" to="/cart">
                  Перейти в корзину
                </Link>
              </div>
            ) : selection.method === 'pickup' ? (
              <>
                <div className="checkout-pickup">
                  <h2>Забрать со склада</h2>
                  <p>
                    Адрес склада: <strong>{warehouseAddress}</strong>. Стоимость доставки — {formatBynFromMinor(0)}; карта
                    и расчёт маршрута не нужны.
                  </p>
                  <p className="checkout-delivery__actions">
                    <Link to="/cart">Изменить</Link>
                  </p>
                </div>
                <CheckoutForm
                  method="pickup"
                  items={availableItems}
                  pickupSummary={pickupSummary}
                  onSuccess={setOrder}
                />
              </>
            ) : (
              <>
                <div className="checkout-delivery">
                  <h2>Доставка</h2>
                  {quoteStatus === 'loading' && (
                    <p className="catalog__status" role="status">
                      Проверяем стоимость доставки…
                    </p>
                  )}
                  {quoteStatus === 'error' && (
                    <div className="catalog__error" role="alert">
                      <p>{quoteMessage}</p>
                      <Link className="button button--secondary" to="/cart">
                        Вернуться в корзину
                      </Link>
                    </div>
                  )}
                  {quoteStatus === 'idle' && quote && (
                    <>
                      <dl className="checkout-summary__list">
                        <div>
                          <dt>Адрес</dt>
                          <dd>{deliveryAddress === '' ? '—' : deliveryAddress}</dd>
                        </div>
                        <div>
                          <dt>Расстояние</dt>
                          <dd>{formatDistanceKm(quote.distance_km)}</dd>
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
                      <p className="checkout-delivery__actions">
                        <Link to="/cart">Изменить</Link>
                      </p>
                    </>
                  )}
                </div>
                {quoteStatus === 'idle' && quote && (
                  <CheckoutForm
                    method="delivery"
                    quote={quote}
                    destination={selection.destination}
                    deliveryAddress={deliveryAddress}
                    items={availableItems}
                    onSuccess={setOrder}
                  />
                )}
              </>
            )}
          </>
        )}
      </section>
    </>
  )
}
