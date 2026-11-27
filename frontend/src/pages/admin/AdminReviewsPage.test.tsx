import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { AdminReview } from '../../features/admin/types'
import { AdminReviewsPage } from './AdminReviewsPage'

const REVIEW: AdminReview = {
  id: 1,
  name: 'Анна',
  phone: '+375291234567',
  rating: 5,
  text: 'Отличная плитка, рекомендую!',
  status: 'pending',
  photos: [{ id: 10, url: '/uploads/reviews/u1.png' }],
  created_at: '2026-09-14T12:00:00Z',
  moderated_at: null,
}

const APPROVED: AdminReview = { ...REVIEW, id: 2, name: 'Иван', status: 'approved', moderated_at: '2026-09-14T13:00:00Z' }

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as unknown as Response
}

function renderPage(initialEntry = '/admin/reviews') {
  return render(
    <MemoryRouter initialEntries={[initialEntry]}>
      <AdminReviewsPage />
    </MemoryRouter>,
  )
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('AdminReviewsPage (§6.15–6.17)', () => {
  it('default: список pending', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(jsonResponse({ items: [REVIEW], total: 1, page: 1, per_page: 20 })),
    )
    renderPage()

    expect(await screen.findByText('Анна')).toBeInTheDocument()
    expect(screen.getByRole('cell', { name: 'На модерации' })).toBeInTheDocument()
    expect(screen.getByText('5 / 5')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Одобрить' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Отклонить' })).toBeInTheDocument()

    const urls = vi.mocked(fetch).mock.calls.map((call) => call[0] as string)
    expect(urls[0]).toContain('status=pending')
  })

  it('approve → PATCH {action:approve} → список обновляется; 409 → сообщение + reload', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(jsonResponse({ items: [REVIEW], total: 1, page: 1, per_page: 20 })) // список
      .mockResolvedValueOnce(jsonResponse({ id: 1, status: 'approved', moderated_at: '2026-09-14T13:00:00Z' })) // approve
      .mockResolvedValueOnce(jsonResponse({ items: [], total: 0, page: 1, per_page: 20 })) // reload
      .mockResolvedValue(jsonResponse({ error: { code: 'INTERNAL_ERROR', message: 'Внутренняя ошибка' }, details: {} }, 500))
    vi.stubGlobal('fetch', fetchMock)

    renderPage()
    fireEvent.click(await screen.findByRole('button', { name: 'Одобрить' }))

    await waitFor(() => {
      const calls = fetchMock.mock.calls.map(([path, init]) => [path, (init as RequestInit)?.method, (init as RequestInit)?.body])
      expect(calls.some(([path, method, body]) => path === '/api/admin/reviews/1' && method === 'PATCH' && String(body).includes('approve'))).toBe(true)
    })
    expect(await screen.findByText('Отзывов с этим статусом нет.')).toBeInTheDocument()
  })

  it('409 already_moderated показывает ошибку и обновляет список', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(jsonResponse({ items: [REVIEW], total: 1, page: 1, per_page: 20 }))
      .mockResolvedValueOnce(
        jsonResponse(
          { error: { code: 'CONFLICT', message: 'Отзыв уже промодерирован', details: { reason: 'already_moderated' } } },
          409,
        ),
      )
      .mockResolvedValue(jsonResponse({ items: [APPROVED], total: 1, page: 1, per_page: 20 }))
    vi.stubGlobal('fetch', fetchMock)

    renderPage()
    fireEvent.click(await screen.findByRole('button', { name: 'Одобрить' }))
    await screen.findByText('Иван')
    expect(screen.getByRole('alert')).toHaveTextContent('Отзыв уже промодерирован')
  })

  it('фильтр статуса: approved → запрос с status=approved', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ items: [APPROVED], total: 1, page: 1, per_page: 20 }))
    vi.stubGlobal('fetch', fetchMock)

    renderPage('/admin/reviews?status=approved')
    expect(await screen.findByText('Иван')).toBeInTheDocument()
    expect(screen.getByText('Одобрен')).toBeInTheDocument()
    // У одобренного нет кнопок модерации, только удалить.
    expect(screen.queryByRole('button', { name: 'Одобрить' })).not.toBeInTheDocument()

    const urls = fetchMock.mock.calls.map((call) => call[0] as string)
    expect(urls[0]).toContain('status=approved')
  })

  it('delete → DELETE + reload', async () => {
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(jsonResponse({ items: [REVIEW], total: 1, page: 1, per_page: 20 }))
      .mockResolvedValueOnce(noContent())
      .mockResolvedValue(jsonResponse({ items: [], total: 0, page: 1, per_page: 20 }))
    vi.stubGlobal('fetch', fetchMock)

    renderPage()
    fireEvent.click(await screen.findByRole('button', { name: 'Удалить' }))
    await screen.findByText('Отзывов с этим статусом нет.')

    const calls = fetchMock.mock.calls.map(([path, init]) => [path, (init as RequestInit)?.method])
    expect(calls.some(([path, method]) => path === '/api/admin/reviews/1' && method === 'DELETE')).toBe(true)
    vi.restoreAllMocks()
  })
})

// noContent — ответ 204 без тела (apiDelete/apiPostNoContent, API.md §6.17).
function noContent(): Response {
  return { ok: true, status: 204, text: async () => '' } as unknown as Response
}