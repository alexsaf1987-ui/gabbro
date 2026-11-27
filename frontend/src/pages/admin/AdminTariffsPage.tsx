import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { createTariff, deleteTariff, fetchTariffs, updateTariff } from '../../features/admin/api'
import { describeAdminError } from '../../features/admin/lib/errors'
import {
  EMPTY_TARIFF_FORM,
  tariffFormToInput,
  tariffToForm,
  type TariffFormValues,
} from '../../features/admin/lib/form'
import type { DeliveryTariff } from '../../features/admin/types'
import { currencyLabel } from '../../shared/content/market'
import { formatBynFromMinor } from '../../shared/lib/money'

/** Тарифы доставки §6.18–6.21: список, создание, редактирование, удаление. */
export function AdminTariffsPage() {
  const [items, setItems] = useState<DeliveryTariff[]>([])
  const [form, setForm] = useState<TariffFormValues>(EMPTY_TARIFF_FORM)
  const [editingId, setEditingId] = useState<number | null>(null)
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  const load = useCallback(async (signal?: AbortSignal) => {
    setLoading(true)
    try {
      const response = await fetchTariffs(signal)
      setItems(response.items)
    } catch (loadError) {
      if (!signal?.aborted) setError(describeAdminError(loadError))
    } finally {
      if (!signal?.aborted) setLoading(false)
    }
  }, [])

  useEffect(() => {
    const controller = new AbortController()
    void load(controller.signal)
    return () => controller.abort()
  }, [load])

  function update<K extends keyof TariffFormValues>(field: K, value: TariffFormValues[K]): void {
    setForm((current) => ({ ...current, [field]: value }))
  }

  function startEdit(tariff: DeliveryTariff): void {
    setEditingId(tariff.id)
    setForm(tariffToForm(tariff))
    setErrors({})
    setMessage('')
  }

  function resetForm(): void {
    setEditingId(null)
    setForm(EMPTY_TARIFF_FORM)
    setErrors({})
  }

  async function handleSubmit(event: FormEvent): Promise<void> {
    event.preventDefault()
    const { input, errors: validationErrors } = tariffFormToInput(form)
    setErrors(validationErrors)
    setMessage('')
    setError('')
    if (input === null) return

    try {
      if (editingId === null) {
        await createTariff(input)
        setMessage('Тариф создан')
      } else {
        await updateTariff(editingId, input)
        setMessage('Тариф сохранён')
      }
      resetForm()
      await load()
    } catch (saveError) {
      setError(describeAdminError(saveError))
    }
  }

  async function toggleActive(tariff: DeliveryTariff): Promise<void> {
    setError('')
    try {
      await updateTariff(tariff.id, { is_active: !tariff.is_active })
      await load()
    } catch (toggleError) {
      setError(describeAdminError(toggleError))
    }
  }

  async function remove(tariff: DeliveryTariff): Promise<void> {
    if (!window.confirm(`Удалить тариф «${tariff.name}»? Исторические заказы не изменятся.`)) return
    setError('')
    try {
      await deleteTariff(tariff.id)
      if (editingId === tariff.id) resetForm()
      await load()
    } catch (deleteError) {
      setError(describeAdminError(deleteError))
    }
  }

  return (
    <section className="admin-page">
      <h1>Тарифы доставки</h1>
      <p className="admin-muted">
        Стоимость = базовая ставка + расстояние × ставка за км. Для заказа выбирается минимальный подходящий
        активный тариф по весу.
      </p>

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

      {loading ? (
        <p className="admin-status" role="status">
          Загрузка…
        </p>
      ) : (
        <div className="admin-table-wrap">
          <table className="admin-table">
            <thead>
              <tr>
                <th>Название</th>
                <th>До, кг</th>
                <th>База</th>
                <th>За км</th>
                <th>Порядок</th>
                <th>Активен</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {items.map((tariff) => (
                <tr key={tariff.id} className={tariff.is_active ? '' : 'admin-table__row--inactive'}>
                  <td>{tariff.name}</td>
                  <td>{tariff.max_weight_kg}</td>
                  <td>{formatBynFromMinor(tariff.base_rate_minor)}</td>
                  <td>{formatBynFromMinor(tariff.per_km_rate_minor)}</td>
                  <td>{tariff.sort_order}</td>
                  <td>{tariff.is_active ? 'да' : 'нет'}</td>
                  <td className="admin-table__actions">
                    <button type="button" className="button" onClick={() => startEdit(tariff)}>
                      Изменить
                    </button>
                    <button type="button" className="button" onClick={() => void toggleActive(tariff)}>
                      {tariff.is_active ? 'Отключить' : 'Включить'}
                    </button>
                    <button type="button" className="button button--danger" onClick={() => void remove(tariff)}>
                      Удалить
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <h2>{editingId === null ? 'Новый тариф' : `Тариф #${editingId}`}</h2>
      <form className="admin-form" onSubmit={handleSubmit} noValidate>
        <div className="admin-form__grid">
          <div className="admin-field">
            <label htmlFor="tariff-name">Название *</label>
            <input id="tariff-name" type="text" value={form.name} onChange={(event) => update('name', event.target.value)} />
            {errors.name && <p className="admin-field__error">{errors.name}</p>}
          </div>
          <div className="admin-field">
            <label htmlFor="tariff-weight">Грузоподъёмность, кг *</label>
            <input
              id="tariff-weight"
              type="text"
              inputMode="decimal"
              value={form.max_weight_kg}
              onChange={(event) => update('max_weight_kg', event.target.value)}
            />
            {errors.max_weight_kg && <p className="admin-field__error">{errors.max_weight_kg}</p>}
          </div>
          <div className="admin-field">
            <label htmlFor="tariff-base">Базовая ставка, {currencyLabel()} *</label>
            <input
              id="tariff-base"
              type="text"
              inputMode="decimal"
              value={form.base_rate}
              onChange={(event) => update('base_rate', event.target.value)}
            />
            {errors.base_rate && <p className="admin-field__error">{errors.base_rate}</p>}
          </div>
          <div className="admin-field">
            <label htmlFor="tariff-perkm">Ставка за км, {currencyLabel()} *</label>
            <input
              id="tariff-perkm"
              type="text"
              inputMode="decimal"
              value={form.per_km_rate}
              onChange={(event) => update('per_km_rate', event.target.value)}
            />
            {errors.per_km_rate && <p className="admin-field__error">{errors.per_km_rate}</p>}
          </div>
          <div className="admin-field">
            <label htmlFor="tariff-sort">Порядок сортировки</label>
            <input
              id="tariff-sort"
              type="number"
              min="0"
              value={form.sort_order}
              onChange={(event) => update('sort_order', event.target.value)}
            />
            {errors.sort_order && <p className="admin-field__error">{errors.sort_order}</p>}
          </div>
          <label className="admin-checkbox">
            <input type="checkbox" checked={form.is_active} onChange={(event) => update('is_active', event.target.checked)} />
            <span>Активен</span>
          </label>
        </div>
        <div className="admin-form__actions">
          <button type="submit" className="button button--primary">
            {editingId === null ? 'Создать тариф' : 'Сохранить'}
          </button>
          {editingId !== null && (
            <button type="button" className="button" onClick={resetForm}>
              Отмена
            </button>
          )}
        </div>
      </form>
    </section>
  )
}