// Модерация отзывов §6.15–6.17: фильтр по статусу, approve/reject (только из pending),
// удаление. Отклонённые/одобренные можно посмотреть фильтрами.
import { useCallback, useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { deleteAdminReview, fetchAdminReviews, moderateReview } from '../../features/admin/api'
import { Pagination } from '../../features/admin/components/Pagination'
import { describeAdminError } from '../../features/admin/lib/errors'
import { REVIEW_STATUS_LABELS, type AdminReview, type ReviewStatus } from '../../features/admin/types'

const PER_PAGE = 20
const STATUS_OPTIONS: Array<{ value: ReviewStatus | 'all' | ''; label: string }> = [
  { value: 'pending', label: 'На модерации' },
  { value: 'approved', label: 'Одобренные' },
  { value: 'rejected', label: 'Отклонённые' },
  { value: 'all', label: 'Все' },
]

function formatDate(value: string): string {
  return new Intl.DateTimeFormat('ru-RU', { dateStyle: 'short', timeStyle: 'short' }).format(new Date(value))
}

export function AdminReviewsPage() {
  const [params, setParams] = useSearchParams()
  const rawStatus = params.get('status') ?? 'pending'
  const status = rawStatus === 'approved' || rawStatus === 'rejected' || rawStatus === 'all' ? rawStatus : 'pending'
  const page = Math.max(1, Number(params.get('page') ?? '1') || 1)

  const [items, setItems] = useState<AdminReview[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const load = useCallback(
    async (signal?: AbortSignal) => {
      setLoading(true)
      setError('')
      try {
        const response = await fetchAdminReviews({ status, page, per_page: PER_PAGE }, signal)
        setItems(response.items)
        setTotal(response.total)
      } catch (loadError) {
        if (!signal?.aborted) setError(describeAdminError(loadError))
      } finally {
        if (!signal?.aborted) setLoading(false)
      }
    },
    [page, status],
  )

  useEffect(() => {
    const controller = new AbortController()
    void load(controller.signal)
    return () => controller.abort()
  }, [load])

  function updateStatus(next: string): void {
    const nextParams = new URLSearchParams(params)
    nextParams.set('status', next)
    nextParams.set('page', '1')
    setParams(nextParams)
  }

  function setPage(next: number): void {
    const nextParams = new URLSearchParams(params)
    nextParams.set('page', String(next))
    setParams(nextParams)
  }

  async function moderate(review: AdminReview, action: 'approve' | 'reject'): Promise<void> {
    setError('')
    try {
      await moderateReview(review.id, action)
      await load() // статус изменился — обновить выборку
    } catch (moderateError) {
      const message = describeAdminError(moderateError)
      await load() // 409 already_moderated — показать актуальное состояние
      setError(message)
    }
  }

  async function remove(review: AdminReview): Promise<void> {
    if (!window.confirm(`Удалить отзыв «${review.name}»?`)) return
    setError('')
    try {
      await deleteAdminReview(review.id)
      await load()
    } catch (deleteError) {
      setError(describeAdminError(deleteError))
    }
  }

  return (
    <section className="admin-page">
      <div className="admin-page__head">
        <h1>Отзывы</h1>
      </div>

      <form
        className="admin-filters"
        onSubmit={(event) => {
          event.preventDefault()
          updateStatus(status)
        }}
      >
        <label className="admin-field admin-field--inline">
          <span>Статус</span>
          <select value={status} onChange={(event) => updateStatus(event.target.value)}>
            {STATUS_OPTIONS.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </select>
        </label>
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
        <p className="admin-muted">Отзывов с этим статусом нет.</p>
      ) : (
        <div className="admin-table-wrap">
          <table className="admin-table">
            <thead>
              <tr>
                <th>Автор</th>
                <th>Оценка</th>
                <th>Текст</th>
                <th>Фото</th>
                <th>Статус</th>
                <th>Создан</th>
                <th>Проверен</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {items.map((review) => (
                <tr key={review.id}>
                  <td>
                    {review.name}
                    <br />
                    <span className="admin-muted">{review.phone}</span>
                  </td>
                  <td>{review.rating} / 5</td>
                  <td>{review.text}</td>
                  <td>{review.photos.length > 0 ? `${review.photos.length} шт.` : '—'}</td>
                  <td>{REVIEW_STATUS_LABELS[review.status] ?? review.status}</td>
                  <td>{formatDate(review.created_at)}</td>
                  <td>{review.moderated_at ? formatDate(review.moderated_at) : '—'}</td>
                  <td className="admin-table__actions">
                    {review.status === 'pending' && (
                      <>
                        <button type="button" className="button" onClick={() => void moderate(review, 'approve')}>
                          Одобрить
                        </button>
                        <button type="button" className="button" onClick={() => void moderate(review, 'reject')}>
                          Отклонить
                        </button>
                      </>
                    )}
                    <button type="button" className="button button--danger" onClick={() => void remove(review)}>
                      Удалить
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <Pagination page={page} perPage={PER_PAGE} total={total} onPage={setPage} />
    </section>
  )
}