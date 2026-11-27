import { ApiError } from '../../../shared/api/client'

/** Человекочитаемое описание ошибки admin-API (единый формат §26). */
export function describeAdminError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.code === 'VALIDATION_ERROR') {
      const details = Object.values(error.details).filter((value) => typeof value === 'string')
      if (details.length > 0) return details.join('; ')
      return error.message
    }
    if (error.code === 'RATE_LIMITED') {
      const retry = error.details.retry_after_sec
      return typeof retry === 'number'
        ? `Слишком много попыток. Повторите через ${retry} с.`
        : 'Слишком много попыток, повторите позже'
    }
    return error.message
  }
  return 'Не удалось выполнить операцию'
}