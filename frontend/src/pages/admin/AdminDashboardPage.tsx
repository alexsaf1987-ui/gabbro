import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { fetchDashboard } from '../../features/admin/api'
import { describeAdminError } from '../../features/admin/lib/errors'
import { ORDER_STATUS_LABELS, type DashboardStats, type OrderStatus } from '../../features/admin/types'
import { formatBynFromMinor } from '../../shared/lib/money'

function formatDate(value: string): string {
  return new Intl.DateTimeFormat('ru-RU', { dateStyle: 'short', timeStyle: 'short' }).format(new Date(value))
}

/** Dashboard §6.4: новые заказы, pending-отзывы, товары, последние заказы. */
export function AdminDashboardPage() {
  const [stats, setStats] = useState<DashboardStats | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    const controller = new AbortController()
    fetchDashboard(controller.signal)
      .then(setStats)
      .catch((loadError) => {
        if (!controller.signal.aborted) setError(describeAdminError(loadError))
      })
    return () => controller.abort()
  }, [])

  if (error) {
    return (
      <div className="admin-error" role="alert">
        {error}
      </div>
    )
  }
  if (stats === null) {
    return (
      <p className="admin-status" role="status">
        Загрузка…
      </p>
    )
  }

  const cards = [
    { label: 'Новые заказы', value: stats.new_orders, to: '/admin/orders?status=new' },
    { label: 'Отзывы на модерации', value: stats.pending_reviews, to: null },
    { label: 'Активные товары', value: stats.active_products, to: '/admin/products?is_active=true' },
    { label: 'Всего заказов', value: stats.total_orders, to: '/admin/orders' },
  ]

  return (
    <section className="admin-page">
      <h1>Dashboard</h1>

      <div className="admin-cards">
        {cards.map((card) => (
          <article key={card.label} className="admin-card">
            <p className="admin-card__label">{card.label}</p>
            <p className="admin-card__value">{card.value}</p>
            {card.to !== null && (
              <Link className="admin-card__link" to={card.to}>
                Открыть →
              </Link>
            )}
          </article>
        ))}
      </div>

      <h2>Последние заказы</h2>
      {stats.recent_orders.length === 0 ? (
        <p className="admin-muted">Заказов пока нет.</p>
      ) : (
        <div className="admin-table-wrap">
          <table className="admin-table">
            <thead>
              <tr>
                <th>Номер</th>
                <th>Клиент</th>
                <th>Сумма</th>
                <th>Статус</th>
                <th>Создан</th>
              </tr>
            </thead>
            <tbody>
              {stats.recent_orders.map((order) => (
                <tr key={order.id}>
                  <td>
                    <Link to={`/admin/orders/${order.id}`}>{order.order_number}</Link>
                  </td>
                  <td>{order.customer_name}</td>
                  <td>{formatBynFromMinor(order.total_minor)}</td>
                  <td>{ORDER_STATUS_LABELS[order.status as OrderStatus] ?? order.status}</td>
                  <td>{formatDate(order.created_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}