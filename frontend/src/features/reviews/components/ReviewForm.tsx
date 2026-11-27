// Форма отзыва (§19–20): клиентская валидация §9, сервер всегда возвращает pending.
import { useRef, useState, type FormEvent } from 'react'
import { marketValue } from '../../../shared/content/market'
import { submitReview } from '../api'
import { describeReviewError } from '../lib/errors'
import { validateReviewPhotos, validateReviewText, type ReviewErrors } from '../lib/validateReview'
import type { ReviewSubmit } from '../types'
import { StarRating } from './StarRating'

const EMPTY_FORM: ReviewSubmit = { name: '', phone: '', rating: 5, text: '' }
const ALLOWED_ACCEPT = 'image/jpeg,image/png,image/webp'

interface ReviewFormProps {
  onSubmitted: () => void
}

/** Форма отправки отзыва: multipart с photos[] (до 5 файлов по 5 MiB, §5.7). */
export function ReviewForm({ onSubmitted }: ReviewFormProps) {
  const [form, setForm] = useState<ReviewSubmit>(EMPTY_FORM)
  const [photos, setPhotos] = useState<File[]>([])
  const [errors, setErrors] = useState<ReviewErrors>({})
  const [error, setError] = useState('')
  const [success, setSuccess] = useState(false)
  const [sending, setSending] = useState(false)
  const fileInputRef = useRef<HTMLInputElement>(null)

  function update<K extends keyof ReviewSubmit>(field: K, value: ReviewSubmit[K]): void {
    setForm((current) => ({ ...current, [field]: value }))
  }

  function handleFiles(files: FileList | null): void {
    setPhotos(files ? Array.from(files) : [])
    setErrors((current) => ({ ...current, photos: undefined }))
  }

  async function handleSubmit(event: FormEvent): Promise<void> {
    event.preventDefault()
    setError('')
    setSuccess(false)

    const validation = validateReviewText(form)
    const photoError = validateReviewPhotos(photos)
    setErrors({ ...validation.errors, photos: photoError ?? undefined })
    if (validation.errors.name || validation.errors.phone || validation.errors.rating || validation.errors.text || photoError) {
      return
    }

    setSending(true)
    try {
      await submitReview(validation.input, photos)
      setSuccess(true)
      setForm(EMPTY_FORM)
      setPhotos([])
      // TASK-142: input[type=file] неуправляемый — состояние сбрасывается отдельно,
      // иначе после успешной отправки выбранные файлы остаются «прикреплёнными» в UI.
      if (fileInputRef.current !== null) fileInputRef.current.value = ''
      onSubmitted()
    } catch (submitError) {
      setError(describeReviewError(submitError))
    } finally {
      setSending(false)
    }
  }

  return (
    <section className="review-form" aria-labelledby="review-form-title">
      <h2 id="review-form-title">Оставить отзыв</h2>
      <p className="lead">Отзыв публикуется после проверки администратором (§19).</p>

      {success && (
        <div className="checkout-success" role="status">
          Спасибо! Отзыв отправлен на модерацию и появится на сайте после одобрения.
        </div>
      )}
      {error && (
        <div className="checkout-form__error-box" role="alert">
          {error}
        </div>
      )}

      <form className="checkout-form__grid" onSubmit={handleSubmit} noValidate>
        <div className="checkout-form__field">
          <label htmlFor="review-name">Имя *</label>
          <input
            id="review-name"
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
          <label htmlFor="review-phone">Телефон *</label>
          <input
            id="review-phone"
            className="ym-disable-keys ym-hide-content"
            type="tel"
            autoComplete="tel"
            value={form.phone}
            aria-invalid={errors.phone ? 'true' : undefined}
            placeholder={marketValue('+375 (__) ___-__-__', '+7 (___) ___-__-__')}
            onChange={(event) => update('phone', event.target.value)}
          />
          {errors.phone && <p className="checkout-form__error">{errors.phone}</p>}
        </div>

        <div className="checkout-form__field">
          <label>Оценка *</label>
          <StarRating
            value={form.rating}
            onChange={(rating) => update('rating', rating)}
            label="Оценка *"
            invalid={Boolean(errors.rating)}
          />
          {errors.rating && <p className="checkout-form__error">{errors.rating}</p>}
        </div>

        <div className="checkout-form__field checkout-form__field--wide">
          <label htmlFor="review-text">Текст отзыва *</label>
          <textarea
            id="review-text"
            className="ym-disable-keys ym-hide-content"
            rows={5}
            value={form.text}
            aria-invalid={errors.text ? 'true' : undefined}
            onChange={(event) => update('text', event.target.value)}
          />
          {errors.text && <p className="checkout-form__error">{errors.text}</p>}
        </div>

        <div className="checkout-form__field checkout-form__field--wide">
          <label htmlFor="review-photos">Фотографии (до 5, jpeg/png/webp, до 5 MiB каждая)</label>
          <input
            id="review-photos"
            ref={fileInputRef}
            type="file"
            accept={ALLOWED_ACCEPT}
            multiple
            onChange={(event) => handleFiles(event.target.files)}
          />
          {errors.photos && <p className="checkout-form__error">{errors.photos}</p>}
          {photos.length > 0 && !errors.photos && (
            <p className="checkout-form__error" style={{ color: 'var(--c-text-soft)' }}>
              Выбрано файлов: {photos.length}
            </p>
          )}
        </div>

        <div className="checkout-form__field checkout-form__field--wide">
          <button type="submit" className="button button--primary" disabled={sending}>
            {sending ? 'Отправка…' : 'Отправить отзыв'}
          </button>
        </div>
      </form>
    </section>
  )
}