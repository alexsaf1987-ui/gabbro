import { useEffect, useMemo, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { ApiError } from '../shared/api/client'
import type { DeliveryMethod, DeliveryQuote, Destination, Product } from '../shared/api/types'
import { fetchCartProducts } from '../features/cart/api'
import { CartLine } from '../features/cart/components/CartLine'
import { summarizeCart } from '../features/cart/lib/summary'
import { fetchPublicSettings } from '../features/contact/api'
import { DeliveryCalculator } from '../features/delivery/components/DeliveryCalculator'
import { WAREHOUSE, warehouseFromSettings, type WarehouseConfig } from '../features/delivery/config'
import { clearCart, removeItem, setArea, useCartItems } from '../shared/lib/cartStore'
import { clearDeliverySelection, setDeliverySelection } from '../shared/lib/deliveryStore'
import { pageHeroContent } from '../shared/content/pageHero'
import { SEOTexts } from '../shared/content/seo'
import { siteContent } from '../shared/content/site'
import { usePageMeta } from '../shared/lib/usePageMeta'
import { PageHero } from '../shared/ui/PageHero'
import { PageLead } from '../shared/ui/PageLead'
import { formatAreaM2, formatBynFromMinor, formatQuantity, formatWeightKg } from '../shared/lib/money'

type CartStatus = 'loading' | 'error' | 'ready'

/** Страница корзины (§12, D-042): позиции {product_id, area_m2}, превью по живым данным API,
 *  способ получения, серверный расчёт доставки (только суммы с сервера, §40) и полный итог.
 *  Выбранные {method, destination, address} переносятся в checkout через deliveryStore. */
export function CartPage() {
  usePageMeta({ title: SEOTexts.cart.title, description: SEOTexts.cart.description })
  const items = useCartItems()
  const navigate = useNavigate()
  const [status, setStatus] = useState<CartStatus>('loading')
  const [products, setProducts] = useState<Product[]>([])
  const [errorMessage, setErrorMessage] = useState('')
  const [method, setMethod] = useState<DeliveryMethod>('delivery')
  const [quote, setQuote] = useState<DeliveryQuote | null>(null)
  const [destination, setDestination] = useState<Destination | null>(null)
  // Адрес, выбранный в калькуляторе (поиск/карта), — переносится в форму заказа (D-036/D-042).
  const [address, setAddress] = useState('')
  // Адрес склада для самовывоза: GET /api/settings/public (§5.9), fallback — site.ts (D-005/D-030).
  const [warehouseAddress, setWarehouseAddress] = useState(siteContent.address)
  // Точка А карты — те же настройки §5.9 (D-052), fallback — build-time конфиг (D-005).
  const [warehouse, setWarehouse] = useState<WarehouseConfig>(WAREHOUSE)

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

  useEffect(() => {
    const controller = new AbortController()
    fetchPublicSettings(controller.signal)
      .then((settings) => {
        setWarehouseAddress(settings.warehouse.address)
        setWarehouse(warehouseFromSettings(settings.warehouse))
      })
      .catch(() => {
        // Fallback из site.ts/WAREHOUSE — корзина не ломается без API/settings.
      })
    return () => controller.abort()
  }, [])

  const productsById = useMemo(() => new Map(products.map((product) => [product.id, product])), [products])
  const summary = summarizeCart(items, productsById)
  const availableItems = items
    .filter((item) => productsById.has(item.product_id))
    .map((item) => ({ product_id: item.product_id, area_m2: item.area_m2 }))
  const unavailableItems = items.filter((item) => !productsById.has(item.product_id))

  // Состав корзины в виде подписи: изменение площади/позиции сбрасывает устаревший расчёт (D-042).
  const cartSignature = useMemo(
    () => items.map((item) => `${item.product_id}:${item.area_m2}`).join('|'),
    [items],
  )

  useEffect(() => {
    // Расчёт привязан к составу корзины: после любого изменения его нужно запросить заново.
    setQuote(null)
    setDestination(null)
    setAddress('')
    clearDeliverySelection()
  }, [cartSignature])

  // Перенос выбора в checkout (D-042): доставка — только после успешного серверного расчёта;
  // цены/тарифы/расстояние в хранилище не попадают (§40).
  useEffect(() => {
    if (method === 'pickup') {
      setDeliverySelection({ method: 'pickup' })
      return
    }
    if (quote && destination) {
      setDeliverySelection({ method: 'delivery', destination, address })
      return
    }
    clearDeliverySelection()
  }, [method, quote, destination, address])

  function chooseMethod(next: DeliveryMethod): void {
    if (next === method) return
    setMethod(next)
    setQuote(null)
    setDestination(null)
    setAddress('')
  }

  const isPickup = method === 'pickup'
  const productsTotalMinor = !isPickup && quote ? quote.products_total_minor : summary.totalMinor
  const deliveryMinor = isPickup ? 0 : quote ? quote.delivery_total_minor : null
  const totalMinor = isPickup ? summary.totalMinor : quote ? quote.total_minor : null
  const canCheckout = availableItems.length > 0 && (isPickup || quote !== null)

  return (
    <>
      <PageHero eyebrow={pageHeroContent.cart.eyebrow} title={pageHeroContent.cart.title} />
      <section className="container cart">
        <PageLead>{pageHeroContent.cart.lead}</PageLead>

        {status === 'loading' && (
          <p className="catalog__status" role="status">
            Загрузка корзины…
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

        {status === 'ready' && items.length === 0 && (
          <div className="cart__empty">
            <p>Корзина пуста.</p>
            <Link className="button button--primary" to="/catalog">
              Перейти в каталог
            </Link>
          </div>
        )}

        {status === 'ready' && items.length > 0 && (
          <>
            <div className="cart-lines">
              {availableItems.map((item) => {
                const product = productsById.get(item.product_id)
                if (!product) return null
                return (
                  <CartLine
                    key={item.product_id}
                    item={item}
                    product={product}
                    onAreaChange={setArea}
                    onRemove={removeItem}
                  />
                )
              })}
            </div>

            {unavailableItems.length > 0 && (
              <div className="cart-unavailable" role="alert">
                <h2>Недоступные позиции</h2>
                {unavailableItems.map((item) => (
                  <div key={item.product_id} className="cart-unavailable__row">
                    <span>Товар #{item.product_id} недоступен (снят с продажи или удалён) — заказать его нельзя.</span>
                    <button
                      type="button"
                      className="button button--secondary"
                      onClick={() => removeItem(item.product_id)}
                    >
                      Удалить
                    </button>
                  </div>
                ))}
              </div>
            )}

            <div className="checkout-method" role="radiogroup" aria-label="Способ получения">
              <label>
                <input
                  type="radio"
                  name="cart-delivery-method"
                  value="delivery"
                  checked={method === 'delivery'}
                  onChange={() => chooseMethod('delivery')}
                />
                Доставка
              </label>
              <label>
                <input
                  type="radio"
                  name="cart-delivery-method"
                  value="pickup"
                  checked={method === 'pickup'}
                  onChange={() => chooseMethod('pickup')}
                />
                Самовывоз со склада
              </label>
            </div>

            {isPickup ? (
              <div className="checkout-pickup">
                <h2>Забрать со склада</h2>
                <p>
                  Адрес склада: <strong>{warehouseAddress}</strong>. Стоимость доставки — {formatBynFromMinor(0)}; карта
                  и расчёт маршрута не нужны.
                </p>
              </div>
            ) : (
              <DeliveryCalculator
                key={cartSignature}
                warehouse={warehouse}
                items={availableItems}
                onQuoteChange={setQuote}
                onDestinationChange={setDestination}
                onAddressChange={setAddress}
              />
            )}

            <div className="cart-summary">
              <h2>Итог заказа</h2>
              <dl className="cart-summary__list">
                <div>
                  <dt>Общая площадь</dt>
                  <dd>{formatAreaM2(summary.totalAreaM2)}</dd>
                </div>
                <div>
                  <dt>Количество плитки</dt>
                  <dd>≈{formatQuantity(summary.totalQuantity)}</dd>
                </div>
                <div>
                  <dt>Общий вес</dt>
                  <dd>{formatWeightKg(summary.totalWeightKg)}</dd>
                </div>
                <div>
                  <dt>Стоимость товаров (с НДС)</dt>
                  <dd>{formatBynFromMinor(productsTotalMinor)}</dd>
                </div>
                <div>
                  <dt>Стоимость доставки</dt>
                  <dd>{deliveryMinor === null ? '—' : formatBynFromMinor(deliveryMinor)}</dd>
                </div>
                <div className="cart-summary__total-row">
                  <dt>Итого</dt>
                  <dd className="cart-summary__total">
                    {totalMinor === null ? '—' : formatBynFromMinor(totalMinor)}
                  </dd>
                </div>
              </dl>
              <p className="cart-summary__note">
                {isPickup
                  ? 'Доставки нет — заказ ждёт вас на складе. Суммы сервер пересчитает при оформлении заказа.'
                  : 'Суммы рассчитаны сервером и будут пересчитаны при оформлении заказа.'}
              </p>
              {!isPickup && !quote && (
                <p className="cart-summary__note" role="status">
                  Чтобы оформить заказ с доставкой, выберите точку Б и нажмите «Рассчитать доставку».
                </p>
              )}
              <div className="cart-summary__actions">
                <button
                  type="button"
                  className="button button--primary"
                  onClick={() => navigate('/checkout')}
                  disabled={!canCheckout}
                >
                  Оформить заказ
                </button>
                <button type="button" className="button button--secondary" onClick={clearCart}>
                  Очистить корзину
                </button>
              </div>
            </div>
          </>
        )}
      </section>
    </>
  )
}
