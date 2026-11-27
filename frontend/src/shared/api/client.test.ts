import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError, apiGet } from './client'

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as unknown as Response
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('apiGet — единый парсер ответов и ошибок §26', () => {
  it('успешный ответ возвращает типизированный JSON', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ items: [] })))
    await expect(apiGet<{ items: number[] }>('/api/products')).resolves.toEqual({ items: [] })
  })

  it('404 с телом §26 → ApiError NOT_FOUND', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(jsonResponse({ error: { code: 'NOT_FOUND', message: 'Товар не найден' } }, 404)),
    )
    const error = await apiGet('/api/products/999').catch((value: unknown) => value)
    expect(error).toBeInstanceOf(ApiError)
    expect((error as ApiError).code).toBe('NOT_FOUND')
    expect((error as ApiError).status).toBe(404)
    expect((error as ApiError).message).toBe('Товар не найден')
  })

  it('тело с VALIDATION_ERROR + details сохраняет детали', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(
          { error: { code: 'VALIDATION_ERROR', message: 'Некорректные данные', details: { area: 'неверно' } } },
          400,
        ),
      ),
    )
    const error = await apiGet('/api/x').catch((value: unknown) => value)
    expect((error as ApiError).code).toBe('VALIDATION_ERROR')
    expect((error as ApiError).details).toEqual({ area: 'неверно' })
  })

  it('ошибка без тела §26 → INTERNAL_ERROR', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse('не json вообще', 502)))
    const error = await apiGet('/api/x').catch((value: unknown) => value)
    expect(error).toBeInstanceOf(ApiError)
    expect((error as ApiError).code).toBe('INTERNAL_ERROR')
  })

  it('транспортный сбой → NETWORK_ERROR', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    const error = await apiGet('/api/x').catch((value: unknown) => value)
    expect(error).toBeInstanceOf(ApiError)
    expect((error as ApiError).code).toBe('NETWORK_ERROR')
    expect((error as ApiError).status).toBe(0)
  })
})