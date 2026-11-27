import { afterEach, describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import { fireEvent } from '@testing-library/react'
import { ReviewsList } from './ReviewsList'
import type { ReviewItem } from '../types'

const item: ReviewItem = {
  id: 1,
  name: 'Анна',
  rating: 5,
  text: 'Отличная плитка, рекомендую!',
  photos: [{ id: 10, url: '/uploads/reviews/u1.png' }],
  created_at: '2026-09-14T12:00:00Z',
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('ReviewsList (§5.6)', () => {
  it('показывает approved-отзывы с оценкой и фото (ленивая загрузка)', () => {
    render(<ReviewsList items={[item]} loading={false} error="" onRetry={vi.fn()} />)
    expect(screen.getByText('Анна')).toBeInTheDocument()
    expect(screen.getByText('Отличная плитка, рекомендую!')).toBeInTheDocument()
    const image = screen.getByRole('img', { name: 'Фотография из отзыва' })
    expect(image).toHaveAttribute('src', '/uploads/reviews/u1.png')
    expect(image).toHaveAttribute('loading', 'lazy')
    expect(screen.getByLabelText('Оценка: 5 из 5')).toBeInTheDocument()
    expect(screen.getByLabelText('Оценка: 5 из 5').querySelectorAll('.star-rating__star--filled')).toHaveLength(5)
  })

  it('оценка в списке: золотые звёзды и aria-label (3 из 5)', () => {
    const three: ReviewItem = { ...item, id: 2, rating: 3 }
    render(<ReviewsList items={[three]} loading={false} error="" onRetry={vi.fn()} />)
    const rating = screen.getByLabelText('Оценка: 3 из 5')
    expect(rating.querySelectorAll('.star-rating__star--filled')).toHaveLength(3)
    expect(rating.querySelectorAll('.star-rating__star:not(.star-rating__star--filled)')).toHaveLength(2)
  })

  it('текст рендерится как текст — HTML не исполняется (§20 XSS)', () => {
    const xss: ReviewItem = { ...item, text: '<img src=x onerror=alert(1)> приятно' }
    render(<ReviewsList items={[xss]} loading={false} error="" onRetry={vi.fn()} />)
    expect(screen.queryByRole('img', { name: 'Фотография из отзыва' })).toBeInTheDocument()
    // В тексте НЕ должно появиться <img> из пользовательского ввода:
    expect(screen.getByText('<img src=x onerror=alert(1)> приятно')).toBeInTheDocument()
    expect(document.querySelector('img[onerror]')).toBeNull()
  })

  it('loading/empty/error состояния', () => {
    const { rerender } = render(<ReviewsList items={[]} loading={true} error="" onRetry={vi.fn()} />)
    expect(screen.getByText('Загрузка отзывов…')).toBeInTheDocument()

    rerender(<ReviewsList items={[]} loading={false} error="" onRetry={vi.fn()} />)
    expect(screen.getByText('Отзывов пока нет. Будьте первым!')).toBeInTheDocument()

    const onRetry = vi.fn()
    rerender(<ReviewsList items={[]} loading={false} error="Сеть недоступна" onRetry={onRetry} />)
    expect(screen.getByText('Сеть недоступна')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Повторить' }))
    expect(onRetry).toHaveBeenCalled()
  })
})