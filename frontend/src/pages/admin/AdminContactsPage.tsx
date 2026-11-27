// Админка: сообщения формы обратной связи (API.md §6.24) — список DESC + пагинация.
import { useCallback, useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { fetchAdminContactMessages } from '../../features/contact/api'
import { Pagination } from '../../features/admin/components/Pagination'
import { describeAdminError } from '../../features/admin/lib/errors'
import type { AdminContactMessage } from '../../features/contact/types'

const PER_PAGE = 20

function formatDate(value: string): string {
  return new Intl.DateTimeFormat('ru-RU', { dateStyle: 'short', timeStyle: 'short' }).format(new Date(value))
}

/** Сообщения обратной связи §6.24: пагинация, created_at DESC, email опционален. */
export function AdminContactsPage() {
  const [params, setParams] = useSearchParams()
  const page = Math.max(1, Number(params.get('page') ?? '1') || 1)

  const [items, setItems] = useState<AdminContactMessage[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const load = useCallback(async (signal?: AbortSignal) => {
    setLoading(true)
    setError('')
    try {
      const response = await fetchAdminContactMessages({ page, per_page: PER_PAGE }, signal)
      setItems(response.items)
      setTotal(response.total)
    } catch (loadError) {
      if (!signal?.aborted) setError(describeAdminError(loadError))
    } finally {
      if (!signal?.aborted) setLoading(false)
    }
  }, [page])

  useEffect(() => {
    const controller = new AbortController()
    void load(controller.signal)
    return () => controller.abort()
  }, [load])

  function changePage(nextPage: number): void {
    const next = new URLSearchParams(params)
    next.set('page', String(nextPage))
    setParams(next)
  }

  return (
    <section className="admin-section">
      <h1>Сообщения</h1>
      <p className="admin-section__hint">Форма обратной связи (§6.24) — новые сверху.</p>

      {error && <p className="admin-error" role="alert">{error}</p>}

      {!error && loading && <p className="admin-loading">Загрузка…</p>}

      {!error && !loading && items.length === 0 && (
        <p>Сообщений пока нет.</p>
      )}

      {!error && !loading && items.length > 0 && (
        <>
          <div className="admin-table-wrap">
            <table className="admin-table">
              <thead>
                <tr>
                  <th>Дата</th>
                  <th>Имя</th>
                  <th>Телефон</th>
                  <th>Email</th>
                  <th>Сообщение</th>
                </tr>
              </thead>
              <tbody>
                {items.map((message) => (
                  <tr key={message.id}>
                    <td className="admin-table__muted">{formatDate(message.created_at)}</td>
                    <td>{message.name}</td>
                    <td>{message.phone}</td>
                    <td>{message.email ?? '—'}</td>
                    <td className="admin-table__message">{message.message}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <Pagination page={page} perPage={PER_PAGE} total={total} onPage={changePage} />
        </>
      )}
    </section>
  )
}