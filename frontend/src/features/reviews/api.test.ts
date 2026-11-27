import { afterEach, describe, expect, it, vi } from 'vitest'
import { fetchReviews, submitReview } from './api'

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

describe('features/reviews/api (API.md §5.6–5.7)', () => {
  it('fetchReviews: GET /api/reviews с пагинацией', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({
        items: [{ id: 1, name: 'Анна', rating: 5, text: 'Отлично', photos: [], created_at: '2026-09-14T12:00:00Z' }],
        total: 1,
        page: 1,
        per_page: 50,
      }),
    )
    vi.stubGlobal('fetch', fetchMock)

    const response = await fetchReviews({ page: 1, per_page: 50 })
    const [path] = fetchMock.mock.calls[0] as [string]
    expect(path).toBe('/api/reviews?page=1&per_page=50')
    expect(response.total).toBe(1)
    expect(response.items[0].name).toBe('Анна')

    await fetchReviews({})
    expect((fetchMock.mock.calls[1] as [string])[0]).toBe('/api/reviews')
  })

  it('submitReview: multipart с полями и photos[]', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ id: 17, status: 'pending' }, 201))
    vi.stubGlobal('fetch', fetchMock)

    const files = [new File(['x'], 'photo.png', { type: 'image/png' })]
    const created = await submitReview(
      { name: 'Анна', phone: '+375291234567', rating: 5, text: 'Отличная плитка, рекомендую!' },
      files,
    )

    const [path, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(path).toBe('/api/reviews')
    expect(init.method).toBe('POST')
    expect(init.body).toBeInstanceOf(FormData)
    const form = init.body as FormData
    expect(form.get('name')).toBe('Анна')
    expect(form.get('phone')).toBe('+375291234567')
    expect(form.get('rating')).toBe('5')
    expect(form.get('text')).toBe('Отличная плитка, рекомендую!')
    expect(form.getAll('photos[]')).toHaveLength(1)
    expect(created).toEqual({ id: 17, status: 'pending' })
  })

  it('415 и 429 парсятся единым форматом §26', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(
          { error: { code: 'UNSUPPORTED_MEDIA_TYPE', message: 'Недопустимый тип файла', details: {} } },
          415,
        ),
      ),
    )
    await expect(submitReview({ name: 'А', phone: 'x', rating: 5, text: 'тест' }, [])).rejects.toMatchObject({
      code: 'UNSUPPORTED_MEDIA_TYPE',
      status: 415,
    })

    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(
          { error: { code: 'RATE_LIMITED', message: 'Слишком много запросов', details: { retry_after_sec: 600 } } },
          429,
        ),
      ),
    )
    await expect(submitReview({ name: 'А', phone: 'x', rating: 5, text: 'тест' }, [])).rejects.toMatchObject({
      code: 'RATE_LIMITED',
      status: 429,
    })
  })
})