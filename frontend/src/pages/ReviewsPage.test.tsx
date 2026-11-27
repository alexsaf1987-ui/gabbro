import { afterEach, describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import { fireEvent } from '@testing-library/react'
import { pageHeroContent } from '../shared/content/pageHero'
import { ReviewsPage } from './ReviewsPage'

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

describe('ReviewsPage (§19)', () => {
  it('список загружается из API и показывает форму', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse({
          items: [{ id: 1, name: 'Анна', rating: 5, text: 'Отличная плитка', photos: [], created_at: '2026-09-14T12:00:00Z' }],
          total: 1,
          page: 1,
          per_page: 50,
        }),
      ),
    )
    const { container } = render(<ReviewsPage />)
    expect(container.querySelector('.page-hero')).not.toBeNull()
    // D-045: в полосе только чип и заголовок; lead — первым абзацем контента.
    expect(container.querySelector('.page-hero__lead')).toBeNull()
    expect(container.querySelector('.reviews-page')?.firstElementChild).toHaveClass('page-lead')
    expect(screen.getByText(pageHeroContent.reviews.lead)).toHaveClass('page-lead')
    expect(screen.getByRole('heading', { level: 1, name: 'Отзывы' })).toBeInTheDocument()
    expect(await screen.findByText('Отличная плитка')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Оставить отзыв' })).toBeInTheDocument()
  })

  it('ошибка списка — повтор по кнопке', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(jsonResponse({ error: { code: 'INTERNAL_ERROR', message: 'Ошибка', details: {} } }, 500))
      .mockResolvedValueOnce(
        jsonResponse({ items: [], total: 0, page: 1, per_page: 50 }),
      )
    vi.stubGlobal('fetch', fetchMock)

    render(<ReviewsPage />)
    expect(await screen.findByText('Ошибка')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Повторить' }))
    expect(await screen.findByText('Отзывов пока нет. Будьте первым!')).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })
})