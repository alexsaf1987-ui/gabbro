import { useCallback, useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { deleteProduct, fetchProducts, updateProduct } from '../../features/admin/api'
import { Pagination } from '../../features/admin/components/Pagination'
import { describeAdminError } from '../../features/admin/lib/errors'
import type { AdminProduct } from '../../features/admin/types'
import { formatBynFromMinor } from '../../shared/lib/money'

const PER_PAGE = 20

/** Список товаров §6.5: поиск, фильтр активности, пагинация, CRUD-переходы. */
export function AdminProductsPage() {
  const [params, setParams] = useSearchParams()
  const q = params.get('q') ?? ''
  const isActive = params.get('is_active')
  const page = Math.max(1, Number(params.get('page') ?? '1') || 1)

  const [items, setItems] = useState<AdminProduct[]>([])
  const [total, setTotal] = useState(0)
  const [search, setSearch] = useState(q)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  const load = useCallback(
    async (signal?: AbortSignal) => {
      setLoading(true)
      setError('')
      try {
        const response = await fetchProducts(
          { page, per_page: PER_PAGE, q, is_active: isActive === 'true' ? true : isActive === 'false' ? false : undefined },
          signal,
        )
        setItems(response.items)
        setTotal(response.total)
      } catch (loadError) {
        if (!signal?.aborted) setError(describeAdminError(loadError))
      } finally {
        if (!signal?.aborted) setLoading(false)
      }
    },
    [page, q, isActive],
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

  async function handleDelete(product: AdminProduct): Promise<void> {
    if (!window.confirm(`Удалить товар «${product.name}»? Действие необратимо.`)) return
    setError('')
    setNotice('')
    try {
      await deleteProduct(product.id)
      setNotice(`Товар «${product.name}» удалён`)
      await load()
    } catch (deleteError) {
      setError(describeAdminError(deleteError))
    }
  }

  async function toggleActive(product: AdminProduct): Promise<void> {
    setError('')
    try {
      await updateProduct(product.id, { is_active: !product.is_active })
      await load()
    } catch (toggleError) {
      setError(describeAdminError(toggleError))
    }
  }

  return (
    <section className="admin-page">
      <div className="admin-page__head">
        <h1>Товары</h1>
        <Link className="button button--primary" to="/admin/products/new">
          Создать товар
        </Link>
      </div>

      <form
        className="admin-filters"
        onSubmit={(event) => {
          event.preventDefault()
          updateParams({ q: search.trim(), page: '1' })
        }}
      >
        <label className="admin-field admin-field--inline">
          <span>Поиск</span>
          <input
            type="search"
            placeholder="Название или размер"
            value={search}
            onChange={(event) => setSearch(event.target.value)}
          />
        </label>
        <label className="admin-field admin-field--inline">
          <span>Активность</span>
          <select
            value={isActive ?? ''}
            onChange={(event) => updateParams({ is_active: event.target.value, page: '1' })}
          >
            <option value="">Все</option>
            <option value="true">Активные</option>
            <option value="false">Неактивные</option>
          </select>
        </label>
        <button type="submit" className="button">
          Найти
        </button>
      </form>

      {notice && (
        <div className="admin-notice" role="status">
          {notice}
        </div>
      )}
      {error && (
        <div className="admin-error" role="alert">
          {error}{' '}
          <button type="button" className="button" onClick={() => void load()}>
            Повторить
          </button>
        </div>
      )}

      {loading ? (
        <p className="admin-status" role="status">
          Загрузка…
        </p>
      ) : error ? null : items.length === 0 ? (
        <p className="admin-muted">Товары не найдены.</p>
      ) : (
        <div className="admin-table-wrap">
          <table className="admin-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>Название</th>
                <th>Размер</th>
                <th>Цена без НДС</th>
                <th>Цена с НДС</th>
                <th>Активен</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {items.map((product) => (
                <tr key={product.id} className={product.is_active ? '' : 'admin-table__row--inactive'}>
                  <td>{product.id}</td>
                  <td>
                    <Link to={`/admin/products/${product.id}`}>{product.name}</Link>
                  </td>
                  <td>{product.size_mm}</td>
                  <td>{formatBynFromMinor(product.price_byn_minor)}</td>
                  <td>{formatBynFromMinor(product.price_byn_vat_minor)}</td>
                  <td>{product.is_active ? 'да' : 'нет'}</td>
                  <td className="admin-table__actions">
                    <Link className="button" to={`/admin/products/${product.id}`}>
                      Изменить
                    </Link>
                    <button type="button" className="button" onClick={() => void toggleActive(product)}>
                      {product.is_active ? 'Деактивировать' : 'Активировать'}
                    </button>
                    <button type="button" className="button button--danger" onClick={() => void handleDelete(product)}>
                      Удалить
                    </button>
                  </td>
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