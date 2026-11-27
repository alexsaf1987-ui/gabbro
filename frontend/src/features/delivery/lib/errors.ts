// Понятные сообщения об ошибках расчёта доставки — без «ложной» цены (§13.4, §40).
import { ApiError } from '../../../shared/api/client'

export function describeDeliveryError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.code === 'OVERWEIGHT') {
      const max = error.details.max_weight_kg
      const maxText = typeof max === 'number' ? ` (максимум ${new Intl.NumberFormat('ru-RU').format(max)} кг)` : ''
      return `Вес заказа превышает грузоподъёмность доступного транспорта${maxText}. Стандартный расчёт невозможен.`
    }
    if (error.code === 'EXTERNAL_SERVICE_UNAVAILABLE') {
      return 'Сервис расчёта маршрута временно недоступен. Стоимость не рассчитана — попробуйте позже.'
    }
    return error.message
  }
  return 'Не удалось выполнить запрос'
}