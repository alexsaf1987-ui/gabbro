import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { fetchOrder, restoreOrder, updateOrderStatus } from '../../features/admin/api'
import { describeAdminError } from '../../features/admin/lib/errors'
import { allowedTransitions, canRestoreOrder } from '../../features/admin/lib/form'
import { ORDER_STATUS_LABELS, type AdminOrder, type OrderStatus } from '../../features/admin/types'
import { formatAreaM2, formatBynFromMinor, formatQuantity, formatWeightKg } from '../../shared/lib/money'

function formatDate(value: string): string {
  return new Intl.DateTimeFormat('ru-RU', { dateStyle: 'long', timeStyle: 'short' }).format(new Date(value))
}

/** Карточка заказа §6.13 + смена статуса строго по переходам §7 (§6.14). */
export function AdminOrderDetailPage() {
  const params = useParams<{ id: string }>()
  const orderId = Number(params.id)

  const [order, setOrder] = useState<AdminOrder | null>(null)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [updating, setUpdating] = useState(false)
  const [restoring, setRestoring] = useState(false)

  useEffect(() => {
    if (Number.isNaN(orderId) || orderId <= 0) return
    const controller = new AbortController()
    fetchOrder(orderId, controller.signal)
      .then(setOrder)
      .catch((loadError) => {
        if (!controller.signal.aborted) setError(describeAdminError(loadError))
      })
    return () => controller.abort()
  }, [orderId])

  async function changeStatus(next: OrderStatus): Promise<void> {
    if (updating) return
    setUpdating(true)
    setError('')
    setNotice('')
    try {
      const updated = await updateOrderStatus(orderId, next)
      setOrder((current) => (current === null ? current : { ...current, status: updated.status, updated_at: updated.updated_at }))
      setNotice(`Статус изменён на «${ORDER_STATUS_LABELS[next]}»`)
    } catch (updateError) {
      setError(describeAdminError(updateError))
    } finally {
      setUpdating(false)
    }
  }

  // Снятие отмены (D-040, API.md §6.14.1): возвращает заказ на прежнюю стадию.
  async function handleRestore(): Promise<void> {
    if (restoring) return
    setRestoring(true)
    setError('')
    setNotice('')
    try {
      const updated = await restoreOrder(orderId)
      setOrder((current) =>
        current === null
          ? current
          : { ...current, status: updated.status, cancelled_from: updated.cancelled_from, updated_at: updated.updated_at },
      )
      const label = ORDER_STATUS_LABELS[updated.status as OrderStatus] ?? updated.status
      setNotice(`Заказ возвращён в статус «${label}»`)
    } catch (restoreError) {
      setError(describeAdminError(restoreError))
    } finally {
      setRestoring(false)
    }
  }

  if (error && order === null) {
    return (
      <div className="admin-error" role="alert">
        {error}
      </div>
    )
  }
  if (order === null) {
    return (
      <p className="admin-status" role="status">
        Загрузка…
      </p>
    )
  }

  const transitions = allowedTransitions(order.status)
  const restoreAvailable = canRestoreOrder(order)

  return (
    <section className="admin-page">
      <div className="admin-page__head">
        <h1>Заказ {order.order_number}</h1>
        <Link className="button" to="/admin/orders">
          ← К списку
        </Link>
      </div>

      {notice && (
        <div className="admin-notice" role="status">
          {notice}
        </div>
      )}
      {error && (
        <div className="admin-error" role="alert">
          {error}
        </div>
      )}

      <div className="admin-order">
        <div className="admin-order__card">
          <h2>Клиент</h2>
          <dl className="admin-dl">
            <div>
              <dt>Имя</dt>
              <dd>{order.customer.name}</dd>
            </div>
            <div>
              <dt>Телефон</dt>
              <dd>{order.customer.phone}</dd>
            </div>
            <div>
              <dt>Email</dt>
              <dd>{order.customer.email}</dd>
            </div>
            <div>
              <dt>Адрес</dt>
              <dd>{order.address}</dd>
            </div>
            <div>
              <dt>Комментарий</dt>
              <dd>{order.comment ?? '—'}</dd>
            </div>
          </dl>
        </div>

        <div className="admin-order__card">
          <h2>Доставка</h2>
          <dl className="admin-dl">
            <div>
              <dt>Способ получения</dt>
              <dd>{order.delivery_method === 'pickup' ? 'Самовывоз со склада' : 'Доставка'}</dd>
            </div>
            <div>
              <dt>Расстояние</dt>
              <dd>{order.delivery.distance_km} км</dd>
            </div>
            <div>
              <dt>Координаты</dt>
              <dd>
                {order.delivery.lat.toFixed(5)}, {order.delivery.lon.toFixed(5)}
              </dd>
            </div>
            <div>
              <dt>Вес</dt>
              <dd>{formatWeightKg(order.total_weight_kg)}</dd>
            </div>
            <div>
              <dt>Создан</dt>
              <dd>{formatDate(order.created_at)}</dd>
            </div>
            <div>
              <dt>Обновлён</dt>
              <dd>{formatDate(order.updated_at)}</dd>
            </div>
          </dl>
        </div>

        <div className="admin-order__card admin-order__card--wide">
          <h2>Статус: {ORDER_STATUS_LABELS[order.status as OrderStatus] ?? order.status}</h2>
          {order.status === 'cancelled' ? (
            restoreAvailable ? (
              <div className="admin-order__statuses">
                <button
                  type="button"
                  className="button button--primary"
                  disabled={restoring}
                  onClick={() => void handleRestore()}
                >
                  Вернуть заказ
                </button>
              </div>
            ) : (
              <p className="admin-muted">Срок возврата (30 дней) истёк.</p>
            )
          ) : transitions.length === 0 ? (
            <p className="admin-muted">Статус терминальный — переходы недоступны.</p>
          ) : (
            <div className="admin-order__statuses">
              {transitions.map((next) => (
                <button
                  key={next}
                  type="button"
                  className="button button--primary"
                  disabled={updating}
                  onClick={() => void changeStatus(next)}
                >
                  → {ORDER_STATUS_LABELS[next]}
                </button>
              ))}
            </div>
          )}
        </div>

        <div className="admin-order__card admin-order__card--wide">
          <h2>Состав заказа</h2>
          <div className="admin-table-wrap">
            <table className="admin-table">
              <thead>
                <tr>
                  <th>Товар</th>
                  <th>Размер</th>
                  <th>Площадь</th>
                  <th>Кол-во</th>
                  <th>Вес</th>
                  <th>Цена за м²</th>
                  <th>Сумма</th>
                </tr>
              </thead>
              <tbody>
                {order.items.map((item, index) => (
                  <tr key={`${item.product_id}-${index}`}>
                    <td>{item.product_name}</td>
                    <td>{item.size_mm}</td>
                    <td>{formatAreaM2(item.area_m2)}</td>
                    <td>{formatQuantity(item.quantity)}</td>
                    <td>{formatWeightKg(item.weight_kg)}</td>
                    <td>{formatBynFromMinor(item.unit_price_minor)}</td>
                    <td>{formatBynFromMinor(item.line_total_minor)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <dl className="admin-dl admin-dl--totals">
            <div>
              <dt>Товары</dt>
              <dd>{formatBynFromMinor(order.products_total_minor)}</dd>
            </div>
            <div>
              <dt>Доставка</dt>
              <dd>{formatBynFromMinor(order.delivery_total_minor)}</dd>
            </div>
            <div className="admin-dl__total">
              <dt>Итого</dt>
              <dd>{formatBynFromMinor(order.total_minor)}</dd>
            </div>
          </dl>
        </div>
      </div>
    </section>
  )
}