import { useCallback, useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { fetchOrders } from '../../features/admin/api'
import { Pagination } from '../../features/admin/components/Pagination'
import { describeAdminError } from '../../features/admin/lib/errors'
import { ORDER_STATUSES, ORDER_STATUS_LABELS, type AdminOrderSummary, type OrderStatus } from '../../features/admin/types'
import { formatBynFromMinor } from '../../shared/lib/money'

const PER_PAGE = 20

function formatDate(value: string): string {
  return new Intl.DateTimeFormat('ru-RU', { dateStyle: 'short', timeStyle: 'short' }).format(new Date(value))
}

/** Список заказов §6.12: фильтр по статусу, поиск, пагинация. */
export function AdminOrdersPage() {
  const [params, setParams] = useSearchParams()
  const status = params.get('status') ?? ''
  const q = params.get('q') ?? ''
  const page = Math.max(1, Number(params.get('page') ?? '1') || 1)

  const [items, setItems] = useState<AdminOrderSummary[]>([])
  const [total, setTotal] = useState(0)
  const [search, setSearch] = useState(q)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const load = useCallback(
    async (signal?: AbortSignal) => {
      setLoading(true)
      setError('')
      try {
        const response = await fetchOrders({ page, per_page: PER_PAGE, q, status }, signal)
        setItems(response.items)
        setTotal(response.total)
      } catch (loadError) {
        if (!signal?.aborted) setError(describeAdminError(loadError))
      } finally {
        if (!signal?.aborted) setLoading(false)
      }
    },
    [page, q, status],
  )

  useEffect(() => {
    const controller = new AbortController()
    void load(controller.signal)
    return () => controller.abort()
  }, [load])

  function updateParams(patch: Record<string, string>): void {
    const next = new URLSearchParams(params)
    for (const [key, value] of Object.entries(patch)) {
      if (value === '') next.delete(key)
      else next.set(key, value)
    }
    setParams(next)
  }

  return (
    <section className="admin-page">
      <div className="admin-page__head">
        <h1>Заказы</h1>
      </div>

      <form
        className="admin-filters"
        onSubmit={(event) => {
          event.preventDefault()
          updateParams({ q: search.trim(), page: '1' })
        }}
      >
        <label className="admin-field admin-field--inline">
          <span>Статус</span>
          <select value={status} onChange={(event) => updateParams({ status: event.target.value, page: '1' })}>
            <option value="">Все</option>
            {ORDER_STATUSES.map((value) => (
              <option key={value} value={value}>
                {ORDER_STATUS_LABELS[value]}
              </option>
            ))}
          </select>
        </label>
        <label className="admin-field admin-field--inline">
          <span>Поиск</span>
          <input
            type="search"
            placeholder="Номер, имя, телефон, email"
            value={search}
            onChange={(event) => setSearch(event.target.value)}
          />
        </label>
        <button type="submit" className="button">
          Найти
        </button>
      </form>

      {error && (
        <div className="admin-error" role="alert">
          {error}
        </div>
      )}

      {loading ? (
        <p className="admin-status" role="status">
          Загрузка…
        </p>
      ) : items.length === 0 ? (
        <p className="admin-muted">Заказы не найдены.</p>
      ) : (
        <div className="admin-table-wrap">
          <table className="admin-table">
            <thead>
              <tr>
                <th>Номер</th>
                <th>Клиент</th>
                <th>Телефон</th>
                <th>Сумма</th>
                <th>Статус</th>
                <th>Создан</th>
              </tr>
            </thead>
            <tbody>
              {items.map((order) => (
                <tr key={order.id}>
                  <td>
                    <Link to={`/admin/orders/${order.id}`}>{order.order_number}</Link>
                  </td>
                  <td>{order.customer_name}</td>
                  <td>{order.phone}</td>
                  <td>{formatBynFromMinor(order.total_minor)}</td>
                  <td>{ORDER_STATUS_LABELS[order.status as OrderStatus] ?? order.status}</td>
                  <td>{formatDate(order.created_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <Pagination page={page} perPage={PER_PAGE} total={total} onPage={(next) => updateParams({ page: String(next) })} />
    </section>
  )
}