import { describe, expect, it } from 'vitest'
import { ApiError } from '../../../shared/api/client'
import { describeOrderError } from './orderError'

describe('describeOrderError (§26: сообщения без «ложной» цены)', () => {
  it('OVERWEIGHT — вес и максимум, без суммы', () => {
    const message = describeOrderError(
      new ApiError('OVERWEIGHT', 422, 'Превышение', { total_weight_kg: 30000, max_weight_kg: 20000 }),
    )
    expect(message).toContain('грузоподъёмность')
    expect(message).toMatch(/20\s*000/)
    expect(message).toContain('Заказ не оформлен')
    expect(message).not.toContain('BYN')
  })

  it('EXTERNAL_SERVICE_UNAVAILABLE — заказ не оформлен', () => {
    const message = describeOrderError(
      new ApiError('EXTERNAL_SERVICE_UNAVAILABLE', 502, 'Недоступен', { service: 'osrm' }),
    )
    expect(message).toContain('Заказ не оформлен')
    expect(message).not.toContain('BYN')
  })

  it('RATE_LIMITED — retry_after_sec из details', () => {
    const message = describeOrderError(new ApiError('RATE_LIMITED', 429, 'Лимит', { retry_after_sec: 120 }))
    expect(message).toContain('120')
  })

  it('VALIDATION_ERROR — просьба проверить поля', () => {
    expect(describeOrderError(new ApiError('VALIDATION_ERROR', 400, 'Некорректно', {}))).toContain(
      'Проверьте поля',
    )
  })

  it('неизвестная ошибка — общее сообщение', () => {
    expect(describeOrderError(new Error('boom'))).toContain('Не удалось оформить заказ')
  })
})