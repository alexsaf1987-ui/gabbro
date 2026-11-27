import { useEffect, useState, type FormEvent } from 'react'
import { fetchSettings, updateSettings } from '../../features/admin/api'
import { describeAdminError } from '../../features/admin/lib/errors'
import {
  EMPTY_SETTINGS_FORM,
  settingsFormToPatch,
  settingsToForm,
  type SettingsFormValues,
} from '../../features/admin/lib/form'
import type { Messenger } from '../../features/admin/types'

/** Настройки сайта §6.22–6.23: контакты, мессенджеры, склад (§21, D-005). */
export function AdminSettingsPage() {
  const [form, setForm] = useState<SettingsFormValues>(EMPTY_SETTINGS_FORM)
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    const controller = new AbortController()
    fetchSettings(controller.signal)
      .then((settings) => {
        setForm(settingsToForm(settings))
        setLoading(false)
      })
      .catch((loadError) => {
        if (!controller.signal.aborted) {
          setError(describeAdminError(loadError))
          setLoading(false)
        }
      })
    return () => controller.abort()
  }, [])

  function update<K extends keyof SettingsFormValues>(field: K, value: SettingsFormValues[K]): void {
    setForm((current) => ({ ...current, [field]: value }))
  }

  function updateMessenger(index: number, patch: Partial<Messenger>): void {
    setForm((current) => ({
      ...current,
      messengers: current.messengers.map((messenger, i) => (i === index ? { ...messenger, ...patch } : messenger)),
    }))
  }

  function addMessenger(): void {
    setForm((current) => ({ ...current, messengers: [...current.messengers, { type: '', url: '' }] }))
  }

  function removeMessenger(index: number): void {
    setForm((current) => ({ ...current, messengers: current.messengers.filter((_, i) => i !== index) }))
  }

  async function handleSubmit(event: FormEvent): Promise<void> {
    event.preventDefault()
    if (saving) return
    const { patch, errors: validationErrors } = settingsFormToPatch(form)
    setErrors(validationErrors)
    setMessage('')
    setError('')
    if (patch === null) return

    setSaving(true)
    try {
      const saved = await updateSettings(patch)
      setForm(settingsToForm(saved))
      setMessage('Настройки сохранены')
    } catch (saveError) {
      setError(describeAdminError(saveError))
    } finally {
      setSaving(false)
    }
  }

  if (loading) {
    return (
      <p className="admin-status" role="status">
        Загрузка…
      </p>
    )
  }

  return (
    <section className="admin-page">
      <h1>Настройки</h1>
      <p className="admin-muted">Значения используются на публичном сайте и в расчёте доставки.</p>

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
        <h2>Контакты</h2>
        <div className="admin-form__grid">
          <div className="admin-field">
            <label htmlFor="settings-company">Название компании *</label>
            <input
              id="settings-company"
              type="text"
              value={form.company_name}
              onChange={(event) => update('company_name', event.target.value)}
            />
            {errors.company_name && <p className="admin-field__error">{errors.company_name}</p>}
          </div>
          <div className="admin-field">
            <label htmlFor="settings-phone">Телефон *</label>
            <input
              id="settings-phone"
              type="tel"
              value={form.contact_phone}
              onChange={(event) => update('contact_phone', event.target.value)}
            />
            {errors.contact_phone && <p className="admin-field__error">{errors.contact_phone}</p>}
          </div>
          <div className="admin-field">
            <label htmlFor="settings-email">Email *</label>
            <input
              id="settings-email"
              type="email"
              value={form.contact_email}
              onChange={(event) => update('contact_email', event.target.value)}
            />
            {errors.contact_email && <p className="admin-field__error">{errors.contact_email}</p>}
          </div>
          <div className="admin-field">
            <label htmlFor="settings-address">Адрес *</label>
            <input
              id="settings-address"
              type="text"
              value={form.contact_address}
              onChange={(event) => update('contact_address', event.target.value)}
            />
            {errors.contact_address && <p className="admin-field__error">{errors.contact_address}</p>}
          </div>
        </div>

        <h2>НДС</h2>
        <div className="admin-form__grid">
          <div className="admin-field">
            <label htmlFor="settings-vat">Ставка НДС, % *</label>
            <input
              id="settings-vat"
              type="number"
              min="0"
              max="100"
              step="1"
              value={form.vat_rate_percent}
              onChange={(event) => update('vat_rate_percent', event.target.value)}
            />
            {errors.vat_rate_percent && <p className="admin-field__error">{errors.vat_rate_percent}</p>}
            <p className="admin-muted">
              Цены товаров вводятся без НДС; на сайте показывается цена с НДС, а корзина и заказы считаются по этой
              ставке. Смена ставки пересчитывает цены каталога.
            </p>
          </div>
        </div>

        <h2>Склад (точка А доставки)</h2>
        <div className="admin-form__grid">
          <div className="admin-field">
            <label htmlFor="settings-lat">Широта *</label>
            <input
              id="settings-lat"
              type="text"
              inputMode="decimal"
              value={form.warehouse_lat}
              onChange={(event) => update('warehouse_lat', event.target.value)}
            />
            {errors.warehouse_lat && <p className="admin-field__error">{errors.warehouse_lat}</p>}
          </div>
          <div className="admin-field">
            <label htmlFor="settings-lon">Долгота *</label>
            <input
              id="settings-lon"
              type="text"
              inputMode="decimal"
              value={form.warehouse_lon}
              onChange={(event) => update('warehouse_lon', event.target.value)}
            />
            {errors.warehouse_lon && <p className="admin-field__error">{errors.warehouse_lon}</p>}
          </div>
          <div className="admin-field admin-field--wide">
            <label htmlFor="settings-warehouse-address">Адрес склада *</label>
            <input
              id="settings-warehouse-address"
              type="text"
              value={form.warehouse_address}
              onChange={(event) => update('warehouse_address', event.target.value)}
            />
            {errors.warehouse_address && <p className="admin-field__error">{errors.warehouse_address}</p>}
          </div>
        </div>

        <h2>Мессенджеры</h2>
        {form.messengers.length === 0 && <p className="admin-muted">Мессенджеры не указаны.</p>}
        {form.messengers.map((messenger, index) => (
          <div key={index} className="admin-messenger">
            <div className="admin-field">
              <label htmlFor={`messenger-type-${index}`}>Тип</label>
              <input
                id={`messenger-type-${index}`}
                type="text"
                placeholder="telegram"
                value={messenger.type}
                onChange={(event) => updateMessenger(index, { type: event.target.value })}
              />
              {errors[`messengers.${index}.type`] && (
                <p className="admin-field__error">{errors[`messengers.${index}.type`]}</p>
              )}
            </div>
            <div className="admin-field">
              <label htmlFor={`messenger-url-${index}`}>Ссылка</label>
              <input
                id={`messenger-url-${index}`}
                type="url"
                placeholder="https://t.me/…"
                value={messenger.url}
                onChange={(event) => updateMessenger(index, { url: event.target.value })}
              />
              {errors[`messengers.${index}.url`] && (
                <p className="admin-field__error">{errors[`messengers.${index}.url`]}</p>
              )}
            </div>
            <button type="button" className="button button--danger" onClick={() => removeMessenger(index)}>
              Удалить
            </button>
          </div>
        ))}
        <button type="button" className="button" onClick={addMessenger}>
          + Добавить мессенджер
        </button>

        <div className="admin-form__actions">
          <button type="submit" className="button button--primary" disabled={saving}>
            {saving ? 'Сохраняем…' : 'Сохранить настройки'}
          </button>
        </div>
      </form>
    </section>
  )
}