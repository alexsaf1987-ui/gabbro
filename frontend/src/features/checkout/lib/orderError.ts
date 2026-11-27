// Понятные сообщения об ошибках оформления заказа — без «ложной» цены (§16, §40).
import { ApiError } from '../../../shared/api/client'

export function describeOrderError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.code === 'OVERWEIGHT') {
      const max = error.details.max_weight_kg
      const maxText = typeof max === 'number' ? ` (максимум ${new Intl.NumberFormat('ru-RU').format(max)} кг)` : ''
      return `Вес заказа превышает грузоподъёмность доступного транспорта${maxText}. Заказ не оформлен.`
    }
    if (error.code === 'EXTERNAL_SERVICE_UNAVAILABLE') {
      return 'Не удалось построить маршрут: сервис расчёта временно недоступен. Заказ не оформлен — попробуйте позже.'
    }
    if (error.code === 'RATE_LIMITED') {
      const retry = error.details.retry_after_sec
      const retryText = typeof retry === 'number' ? ` Повторите через ${retry} с.` : ''
      return `Слишком много попыток оформления.${retryText}`
    }
    if (error.code === 'VALIDATION_ERROR') {
      return 'Проверьте поля заказа: сервер отклонил данные.'
    }
    return error.message
  }
  return 'Не удалось оформить заказ. Попробуйте позже.'
}