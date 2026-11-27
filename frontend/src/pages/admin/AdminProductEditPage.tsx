import { useEffect, useState, type ChangeEvent, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import {
  createProduct,
  deleteProduct,
  deleteProductImage,
  fetchProduct,
  fetchSettings,
  updateProduct,
  uploadProductImage,
} from '../../features/admin/api'
import { describeAdminError } from '../../features/admin/lib/errors'
import {
  EMPTY_PRODUCT_FORM,
  parseMoneyMinor,
  productFormToInput,
  productToForm,
  type ProductFormValues,
} from '../../features/admin/lib/form'
import type { AdminProduct } from '../../features/admin/types'
import { currencyLabel } from '../../shared/content/market'
import { formatBynFromMinor, grossFromNetMinor } from '../../shared/lib/money'

type LoadStatus = 'loading' | 'ready' | 'error'

/** Создание/редактирование товара (§6.6–6.11) + изображения. */
export function AdminProductEditPage() {
  const params = useParams<{ id: string }>()
  const navigate = useNavigate()
  // Маршрут products/new объявлен без :id (AppRoutes) — params.id отсутствует.
  // Регресс TASK-140: раньше такой переход оставлял страницу в вечном «Загрузка…».
  const isNew = params.id === undefined || params.id === 'new'
  const parsedId = isNew ? Number.NaN : Number(params.id)
  const productId = Number.isInteger(parsedId) && parsedId > 0 ? parsedId : null

  const [form, setForm] = useState<ProductFormValues>(EMPTY_PRODUCT_FORM)
  const [product, setProduct] = useState<AdminProduct | null>(null)
  // Ставка НДС (D-039): настройки недоступны → расчёт не показывается («—»), сохранение работает.
  const [vatRate, setVatRate] = useState<number | null>(null)
  const [status, setStatus] = useState<LoadStatus>(isNew ? 'ready' : 'loading')
  const [reloadToken, setReloadToken] = useState(0)
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [saving, setSaving] = useState(false)
  const [uploading, setUploading] = useState(false)

  useEffect(() => {
    if (isNew) return
    if (productId === null) {
      setError('Товар не найден: некорректный адрес страницы')
      setStatus('error')
      return
    }
    const controller = new AbortController()
    setError('')
    setStatus('loading')
    fetchProduct(productId, controller.signal)
      .then((loaded) => {
        setProduct(loaded)
        setForm(productToForm(loaded))
        setStatus('ready')
      })
      .catch((loadError) => {
        if (!controller.signal.aborted) {
          setError(describeAdminError(loadError))
          setStatus('error')
        }
      })
    return () => controller.abort()
  }, [isNew, productId, reloadToken])

  // Живой расчёт цены с НДС по текущей ставке (D-039), без сохранения: источник истины — сервер.
  useEffect(() => {
    const controller = new AbortController()
    fetchSettings(controller.signal)
      .then((settings) => setVatRate(settings.vat_rate_percent))
      .catch(() => {
        if (!controller.signal.aborted) setVatRate(null)
      })
    return () => controller.abort()
  }, [])

  const priceMinor = parseMoneyMinor(form.price)
  const vatPreview =
    priceMinor !== null && vatRate !== null
      ? formatBynFromMinor(grossFromNetMinor(priceMinor, vatRate))
      : '—'

  function update<K extends keyof ProductFormValues>(field: K, value: ProductFormValues[K]): void {
    setForm((current) => ({ ...current, [field]: value }))
  }

  async function handleSubmit(event: FormEvent): Promise<void> {
    event.preventDefault()
    if (saving) return

    const { input, errors: validationErrors } = productFormToInput(form)
    setErrors(validationErrors)
    setError('')
    setMessage('')
    if (input === null) return

    setSaving(true)
    try {
      if (isNew) {
        const created = await createProduct(input)
        navigate(`/admin/products/${created.id}`)
        return
      }
      const updated = await updateProduct(productId as number, input)
      setProduct(updated)
      setForm(productToForm(updated))
      setMessage('Сохранено')
    } catch (saveError) {
      setError(describeAdminError(saveError))
    } finally {
      setSaving(false)
    }
  }

  async function handleDelete(): Promise<void> {
    if (productId === null || product === null) return
    if (!window.confirm(`Удалить товар «${product.name}»?`)) return
    setError('')
    setMessage('')
    try {
      await deleteProduct(productId)
      navigate('/admin/products')
    } catch (deleteError) {
      setError(describeAdminError(deleteError))
    }
  }

  async function handleImageUpload(event: ChangeEvent<HTMLInputElement>): Promise<void> {
    const file = event.target.files?.[0]
    if (file === undefined || productId === null) return
    setUploading(true)
    setError('')
    try {
      await uploadProductImage(productId, file, '')
      const reloaded = await fetchProduct(productId)
      setProduct(reloaded)
    } catch (uploadError) {
      setError(describeAdminError(uploadError))
    } finally {
      setUploading(false)
      event.target.value = ''
    }
  }

  async function handleImageDelete(imageId: number): Promise<void> {
    if (productId === null || !window.confirm('Удалить изображение?')) return
    setError('')
    try {
      await deleteProductImage(productId, imageId)
      const reloaded = await fetchProduct(productId)
      setProduct(reloaded)
    } catch (deleteError) {
      setError(describeAdminError(deleteError))
    }
  }

  if (status === 'loading') {
    return (
      <p className="admin-status" role="status">
        Загрузка…
      </p>
    )
  }

  // Ошибка загрузки: сообщение §26 + повтор; форму с пустыми данными не показываем.
  if (status === 'error') {
    return (
      <section className="admin-page">
        <div className="admin-page__head">
          <h1>{isNew ? 'Новый товар' : `Товар #${params.id ?? ''}`}</h1>
          <Link className="button" to="/admin/products">
            ← К списку
          </Link>
        </div>
        <div className="admin-error" role="alert">
          {error}{' '}
          {productId !== null && (
            <button type="button" className="button" onClick={() => setReloadToken((token) => token + 1)}>
              Повторить
            </button>
          )}
        </div>
      </section>
    )
  }

  return (
    <section className="admin-page">
      <div className="admin-page__head">
        <h1>{isNew ? 'Новый товар' : `Товар #${productId}`}</h1>
        <Link className="button" to="/admin/products">
          ← К списку
        </Link>
      </div>

      {message && (
        <div className="admin-notice" role="status">
          {message}
        </div>
      )}
      {error && (
        <div className="admin-error" role="alert">
          {error}
        </div>
      )}

      <form className="admin-form" onSubmit={handleSubmit} noValidate>
        <div className="admin-form__grid">
          <div className="admin-field admin-field--wide">
            <label htmlFor="product-name">Название *</label>
            <input
              id="product-name"
              type="text"
              value={form.name}
              aria-invalid={Boolean(errors.name)}
              onChange={(event) => update('name', event.target.value)}
            />
            {errors.name && <p className="admin-field__error">{errors.name}</p>}
          </div>

          <div className="admin-field">
            <label htmlFor="product-size">Размер (size_mm) *</label>
            <input
              id="product-size"
              type="text"
              placeholder="80x80x50"
              value={form.size_mm}
              onChange={(event) => update('size_mm', event.target.value)}
            />
            {errors.size_mm && <p className="admin-field__error">{errors.size_mm}</p>}
          </div>

          <div className="admin-field">
            <label htmlFor="product-pcs">Штук на м² *</label>
            <input
              id="product-pcs"
              type="number"
              min="1"
              value={form.pcs_per_m2}
              onChange={(event) => update('pcs_per_m2', event.target.value)}
            />
            {errors.pcs_per_m2 && <p className="admin-field__error">{errors.pcs_per_m2}</p>}
          </div>

          <div className="admin-field">
            <label htmlFor="product-weight">Вес на м², кг *</label>
            <input
              id="product-weight"
              type="text"
              inputMode="decimal"
              value={form.weight_per_m2}
              onChange={(event) => update('weight_per_m2', event.target.value)}
            />
            {errors.weight_per_m2 && <p className="admin-field__error">{errors.weight_per_m2}</p>}
          </div>

          <div className="admin-field">
            <label htmlFor="product-price">Цена за м² без НДС, {currencyLabel()} *</label>
            <input
              id="product-price"
              type="text"
              inputMode="decimal"
              value={form.price}
              onChange={(event) => update('price', event.target.value)}
            />
            {errors.price && <p className="admin-field__error">{errors.price}</p>}
          </div>

          <div className="admin-field">
            <label htmlFor="product-vat">
              {vatRate === null ? 'Цена с НДС' : `Цена с НДС (${vatRate} %)`}
            </label>
            <input id="product-vat" type="text" value={vatPreview} readOnly />
            <p className="admin-muted">
              Рассчитывается автоматически по ставке НДС из настроек; на сайте и в заказах — цена с НДС.
            </p>
          </div>

          <div className="admin-field admin-field--wide">
            <label htmlFor="product-description">Описание</label>
            <textarea
              id="product-description"
              rows={4}
              value={form.description}
              onChange={(event) => update('description', event.target.value)}
            />
          </div>

          <label className="admin-checkbox">
            <input
              type="checkbox"
              checked={form.is_active}
              onChange={(event) => update('is_active', event.target.checked)}
            />
            <span>Товар активен (виден в каталоге)</span>
          </label>
        </div>

        <div className="admin-form__actions">
          <button type="submit" className="button button--primary" disabled={saving}>
            {saving ? 'Сохраняем…' : isNew ? 'Создать' : 'Сохранить'}
          </button>
          {!isNew && (
            <button type="button" className="button button--danger" onClick={() => void handleDelete()}>
              Удалить товар
            </button>
          )}
        </div>
      </form>

      {!isNew && product !== null && (
        <section className="admin-images">
          <h2>Изображения</h2>
          <p className="admin-muted">jpeg/png/webp до 10 MiB. Файлы хранятся под безопасным именем.</p>

          <label className="button admin-images__upload">
            {uploading ? 'Загружаем…' : 'Добавить изображение'}
            <input type="file" accept="image/jpeg,image/png,image/webp" hidden onChange={(event) => void handleImageUpload(event)} disabled={uploading} />
          </label>

          {product.images.length === 0 ? (
            <p className="admin-muted">Изображений нет.</p>
          ) : (
            <ul className="admin-images__list">
              {product.images.map((image) => (
                <li key={image.id} className="admin-images__item">
                  <img src={image.url} alt={image.alt_text ?? product.name} />
                  <div className="admin-images__meta">
                    <span>#{image.id}</span>
                    <span>{image.url}</span>
                  </div>
                  <button type="button" className="button button--danger" onClick={() => void handleImageDelete(image.id)}>
                    Удалить
                  </button>
                </li>
              ))}
            </ul>
          )}
        </section>
      )}
    </section>
  )
}