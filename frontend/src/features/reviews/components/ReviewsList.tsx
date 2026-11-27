// Список published-отзывов (API.md §5.6): только approved; текст рендерится как текст (XSS-safe, §20).
import type { ReviewItem } from '../types'
import { StarRow } from './StarRating'

function formatDate(value: string): string {
  return new Intl.DateTimeFormat('ru-RU', { dateStyle: 'long' }).format(new Date(value))
}

interface ReviewsListProps {
  items: ReviewItem[]
  loading: boolean
  error: string
  onRetry: () => void
}

export function ReviewsList({ items, loading, error, onRetry }: ReviewsListProps) {
  if (loading) {
    return (
      <p className="admin-status" role="status">
        Загрузка отзывов…
      </p>
    )
  }
  if (error) {
    return (
      <div className="checkout-form__error-box" role="alert">
        {error}{' '}
        <button type="button" className="button" onClick={onRetry}>
          Повторить
        </button>
      </div>
    )
  }
  if (items.length === 0) {
    return <p className="admin-muted">Отзывов пока нет. Будьте первым!</p>
  }

  return (
    <ul className="reviews-list">
      {items.map((review) => (
        <li key={review.id} className="reviews-list__item">
          <div className="reviews-list__head">
            <span className="reviews-list__name">{review.name}</span>
            <span className="reviews-list__rating" role="img" aria-label={`Оценка: ${review.rating} из 5`}>
              <StarRow value={review.rating} />
            </span>
            <time className="reviews-list__date" dateTime={review.created_at}>
              {formatDate(review.created_at)}
            </time>
          </div>
          <p className="reviews-list__text">{review.text}</p>
          {review.photos.length > 0 && (
            <div className="reviews-list__photos">
              {review.photos.map((photo) => (
                <a key={photo.id} href={photo.url} title="Фото отзыва">
                  <img src={photo.url} alt="Фотография из отзыва" loading="lazy" />
                </a>
              ))}
            </div>
          )}
        </li>
      ))}
    </ul>
  )
}