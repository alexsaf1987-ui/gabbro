// Форма обратной связи (§20, API.md §5.8): клиентская валидация §9,
// 201 → success, 429 → «слишком часто», ошибки — единый формат §26.

import { useState, type FormEvent } from 'react'
import { marketValue } from '../../../shared/content/market'
import { submitContact } from '../api'
import { describeContactError } from '../lib/errors'
import { validateContact, type ContactErrors } from '../lib/validateContact'
import type { ContactSubmit } from '../types'

const EMPTY_FORM: ContactSubmit = { name: '', phone: '', email: '', message: '' }

/** Форма «Связаться с нами»: имя, телефон, email (опционален), сообщение 10…5000. */
export function ContactForm() {
  const [form, setForm] = useState<ContactSubmit>(EMPTY_FORM)
  const [errors, setErrors] = useState<ContactErrors>({})
  const [error, setError] = useState('')
  const [success, setSuccess] = useState(false)
  const [sending, setSending] = useState(false)

  function update<K extends keyof ContactSubmit>(field: K, value: ContactSubmit[K]): void {
    setForm((current) => ({ ...current, [field]: value }))
  }

  async function handleSubmit(event: FormEvent): Promise<void> {
    event.preventDefault()
    setError('')
    setSuccess(false)

    const validation = validateContact(form)
    setErrors(validation.errors)
    if (Object.values(validation.errors).some(Boolean)) {
      return
    }

    setSending(true)
    try {
      await submitContact(validation.input)
      setSuccess(true)
      setForm(EMPTY_FORM)
    } catch (submitError) {
      setError(describeContactError(submitError))
    } finally {
      setSending(false)
    }
  }

  return (
    <section className="contact-form" aria-labelledby="contact-form-title">
      <h2 id="contact-form-title">Напишите нам</h2>
      <p className="lead">Заполните форму — мы свяжемся с вами в рабочее время.</p>

      {success && (
        <div className="checkout-success" role="status">
          Спасибо! Ваше сообщение отправлено, мы ответим в ближайшее время.
        </div>
      )}
      {error && (
        <div className="checkout-form__error-box" role="alert">
          {error}
        </div>
      )}

      <form className="checkout-form__grid" onSubmit={handleSubmit} noValidate>
        <div className="checkout-form__field">
          <label htmlFor="contact-name">Имя *</label>
          <input
            id="contact-name"
            className="ym-disable-keys ym-hide-content"
            type="text"
            autoComplete="name"
            value={form.name}
            aria-invalid={errors.name ? 'true' : undefined}
            onChange={(event) => update('name', event.target.value)}
          />
          {errors.name && <p className="checkout-form__error">{errors.name}</p>}
        </div>

        <div className="checkout-form__field">
          <label htmlFor="contact-phone">Телефон *</label>
          <input
            id="contact-phone"
            className="ym-disable-keys ym-hide-content"
            type="tel"
            inputMode="tel"
            autoComplete="tel"
            placeholder={marketValue('+375 (__) ___-__-__', '+7 (___) ___-__-__')}
            value={form.phone}
            aria-invalid={errors.phone ? 'true' : undefined}
            onChange={(event) => update('phone', event.target.value)}
          />
          {errors.phone && <p className="checkout-form__error">{errors.phone}</p>}
        </div>

        <div className="checkout-form__field">
          <label htmlFor="contact-email">Email</label>
          <input
            id="contact-email"
            className="ym-disable-keys ym-hide-content"
            type="email"
            autoComplete="email"
            value={form.email}
            aria-invalid={errors.email ? 'true' : undefined}
            onChange={(event) => update('email', event.target.value)}
          />
          {errors.email && <p className="checkout-form__error">{errors.email}</p>}
        </div>

        <div className="checkout-form__field checkout-form__field--wide">
          <label htmlFor="contact-message">Сообщение *</label>
          <textarea
            id="contact-message"
            className="ym-disable-keys ym-hide-content"
            rows={5}
            value={form.message}
            aria-invalid={errors.message ? 'true' : undefined}
            onChange={(event) => update('message', event.target.value)}
          />
          {errors.message && <p className="checkout-form__error">{errors.message}</p>}
        </div>

        <div className="checkout-form__actions checkout-form__actions--wide">
          <button type="submit" className="button button--primary" disabled={sending}>
            {sending ? 'Отправка…' : 'Отправить'}
          </button>
        </div>
      </form>
    </section>
  )
}