// Доступный 5-звёздный рейтинг (D-025): controlled-радиогруппа.
// Hover подсвечивает звёзды слева-направо; клик фиксирует оценку, но её можно менять.
// Клавиатура: ←/→/↑/↓ меняют оценку, Home/End — 1/5 (roving tabindex).
// Заполненные/пустые звёзды различаются и формой (★/☆), и цветом.
import { useState, type KeyboardEvent } from 'react'

const STARS = [1, 2, 3, 4, 5]
const MIN_RATING = 1
const MAX_RATING = 5

interface StarRatingProps {
  value: number
  onChange: (value: number) => void
  /** Доступное имя радиогруппы (визуальная подпись «Оценка *»). */
  label?: string
  invalid?: boolean
}

export function StarRating({ value, onChange, label = 'Оценка', invalid = false }: StarRatingProps) {
  const [hovered, setHovered] = useState(0)
  const shown = hovered > 0 ? hovered : value

  function handleKeyDown(event: KeyboardEvent<HTMLDivElement>): void {
    if (event.key === 'ArrowRight' || event.key === 'ArrowUp') {
      event.preventDefault()
      onChange(Math.min(MAX_RATING, value + 1))
    } else if (event.key === 'ArrowLeft' || event.key === 'ArrowDown') {
      event.preventDefault()
      onChange(Math.max(MIN_RATING, value - 1))
    } else if (event.key === 'Home') {
      event.preventDefault()
      onChange(MIN_RATING)
    } else if (event.key === 'End') {
      event.preventDefault()
      onChange(MAX_RATING)
    }
  }

  return (
    <div
      className="star-rating"
      role="radiogroup"
      aria-label={label}
      aria-invalid={invalid ? 'true' : undefined}
      onKeyDown={handleKeyDown}
      onMouseLeave={() => setHovered(0)}
    >
      {STARS.map((star) => {
        const filled = star <= shown
        const checked = star === value
        return (
          <button
            key={star}
            type="button"
            role="radio"
            aria-checked={checked}
            aria-label={`${star} из 5`}
            tabIndex={checked ? 0 : -1}
            className={filled ? 'star-rating__star star-rating__star--filled' : 'star-rating__star'}
            onClick={() => onChange(star)}
            onMouseEnter={() => setHovered(star)}
          >
            <span aria-hidden="true">{filled ? '★' : '☆'}</span>
          </button>
        )
      })}
    </div>
  )
}

/** Статичный ряд звёзд для списка отзывов (без интерактива, D-025). */
export function StarRow({ value }: { value: number }) {
  return (
    <span className="star-rating star-rating--static" aria-hidden="true">
      {STARS.map((star) => (
        <span
          key={star}
          className={star <= value ? 'star-rating__star star-rating__star--filled' : 'star-rating__star'}
        >
          {star <= value ? '★' : '☆'}
        </span>
      ))}
    </span>
  )
}
