// Клиентская валидация формы отзыва — зеркало API.md §9/§19 (сервер — источник истины).
import type { ReviewSubmit } from '../types'

const NAME_MIN = 2
const NAME_MAX = 100
const TEXT_MIN = 10
const TEXT_MAX = 2000
const PHOTO_MAX_BYTES = 5 * 1024 * 1024 // 5 MiB (API.md §9)
const PHOTO_MAX_COUNT = 5
const ALLOWED_PHOTO_TYPES = new Set(['image/jpeg', 'image/png', 'image/webp'])

export interface ReviewErrors {
  name?: string
  phone?: string
  rating?: string
  text?: string
  photos?: string
}

function normalizePhone(raw: string): string {
  let digits = ''
  for (let i = 0; i < raw.length; i += 1) {
    const char = raw[i]
    if (char >= '0' && char <= '9') digits += char
    else if (char === '+' && i === 0) continue
    else if (char === ' ' || char === '-' || char === '(' || char === ')') continue
    else return ''
  }
  if (digits.length < 9 || digits.length > 15) return ''
  return `+${digits}`
}

/** Валидация текстовых полей; возвращает нормализованную оценку и ошибки по полям. */
export function validateReviewText(input: ReviewSubmit): { errors: ReviewErrors; input: ReviewSubmit } {
  const errors: ReviewErrors = {}

  const name = input.name.trim()
  if (name.length < NAME_MIN || name.length > NAME_MAX) {
    errors.name = `Имя: от ${NAME_MIN} до ${NAME_MAX} символов`
  }

  const phone = normalizePhone(input.phone)
  if (!phone) {
    errors.phone = 'Телефон: 9…15 цифр, допускаются +, пробелы, дефисы и скобки'
  }

  if (!Number.isInteger(input.rating) || input.rating < 1 || input.rating > 5) {
    errors.rating = 'Оценка: целое число от 1 до 5'
  }

  const text = input.text.trim()
  if (text.length < TEXT_MIN || text.length > TEXT_MAX) {
    errors.text = `Текст отзыва: от ${TEXT_MIN} до ${TEXT_MAX} символов`
  }

  return {
    errors,
    input: {
      name,
      phone: phone === '' ? input.phone : phone,
      rating: input.rating,
      text,
    },
  }
}

/** Валидация списка фотографий (0…5, ≤5 MiB, jpeg/png/webp). */
export function validateReviewPhotos(files: File[]): string | null {
  if (files.length > PHOTO_MAX_COUNT) return `Фотографий: не более ${PHOTO_MAX_COUNT}`
  for (const file of files) {
    if (file.size <= 0) return 'Файл пустой'
    if (file.size > PHOTO_MAX_BYTES) return `Файл «${file.name}» больше 5 MiB`
    const type = (file.type || '').toLowerCase()
    const ext = file.name.split('.').pop()?.toLowerCase() ?? ''
    const looksLikeImage = ALLOWED_PHOTO_TYPES.has(type) || ['jpg', 'jpeg', 'png', 'webp'].includes(ext)
    if (!looksLikeImage) return `Файл «${file.name}» не является изображением (jpeg/png/webp)`
  }
  return null
}

export const REVIEW_LIMITS = { NAME_MIN, NAME_MAX, TEXT_MIN, TEXT_MAX, PHOTO_MAX_BYTES, PHOTO_MAX_COUNT } as const