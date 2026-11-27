import { describe, expect, it } from 'vitest'
import { ApiError } from '../../../shared/api/client'
import { describeDeliveryError } from './errors'

describe('describeDeliveryError — без «ложной» цены (§40)', () => {
  it('OVERWEIGHT сообщает максимум по весу', () => {
    const message = describeDeliveryError(
      new ApiError('OVERWEIGHT', 422, 'Слишком тяжело', { total_weight_kg: 12300000, max_weight_kg: 20000 }),
    )
    expect(message).toContain('грузоподъёмность')
    expect(message).toMatch(/20\s*000/)
  })

  it('EXTERNAL_SERVICE_UNAVAILABLE — понятное сообщение', () => {
    const message = describeDeliveryError(
      new ApiError('EXTERNAL_SERVICE_UNAVAILABLE', 502, 'Сервис недоступен', { service: 'osrm' }),
    )
    expect(message).toContain('временно недоступен')
  })

  it('прочие ApiError — сообщение сервера; неизвестное — общее', () => {
    expect(describeDeliveryError(new ApiError('VALIDATION_ERROR', 400, 'Проверьте данные', {}))).toBe('Проверьте данные')
    expect(describeDeliveryError(new Error('boom'))).toBe('Не удалось выполнить запрос')
  })
})