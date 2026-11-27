// Человекочитаемые сообщения ошибок публичного API отзывов (единый формат §26).
import { ApiError } from '../../../shared/api/client'

export function describeReviewError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.code === 'VALIDATION_ERROR') {
      const details = Object.values(error.details).filter((value) => typeof value === 'string')
      if (details.length > 0) return details.join('; ')
      return error.message
    }
    if (error.code === 'RATE_LIMITED') {
      const retry = error.details.retry_after_sec
      return typeof retry === 'number'
        ? `Слишком много отправок. Повторите через ${retry} с.`
        : 'Слишком много отправок, попробуйте позже'
    }
    if (error.code === 'UNSUPPORTED_MEDIA_TYPE') {
      return 'Файл не является изображением (jpeg/png/webp)'
    }
    return error.message
  }
  return 'Не удалось выполнить операцию'
}