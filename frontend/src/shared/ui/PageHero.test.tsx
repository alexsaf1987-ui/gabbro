import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { PageHero } from './PageHero'

describe('PageHero (D-044/D-045): компактная полоса внутренних страниц', () => {
  it('полоса содержит только eyebrow-чип и заголовок-h1, без lead', () => {
    const { container } = render(<PageHero eyebrow="Каталог" title="Каталог плитки" />)

    expect(screen.getByRole('heading', { level: 1, name: 'Каталог плитки' })).toBeInTheDocument()
    expect(screen.getByText('Каталог')).toHaveClass('page-hero__eyebrow')
    expect(container.querySelector('.page-hero .page-hero__inner')).not.toBeNull()

    // D-045: подзаголовок в полосе не рендерится — он переехал в контент (PageLead).
    expect(container.querySelector('.page-hero__lead')).toBeNull()
    const hero = container.querySelector('.page-hero')
    expect(hero?.querySelectorAll('p')).toHaveLength(1)
    expect(hero?.querySelectorAll('h1')).toHaveLength(1)
  })

  it('без eyebrow выводится только h1, лишних элементов нет', () => {
    const { container } = render(<PageHero title="Доставка" />)

    expect(container.querySelector('.page-hero')).not.toBeNull()
    expect(container.querySelector('.page-hero__eyebrow')).toBeNull()
    expect(container.querySelector('.page-hero__lead')).toBeNull()
    expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1)
  })
})
