import { render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { usePageMeta } from './usePageMeta'

afterEach(() => {
  vi.unstubAllEnvs()
})

function PageWithMeta({ title, jsonLd }: { title?: string; jsonLd?: Record<string, unknown> }) {
  usePageMeta({
    title: title ?? 'Тестовая страница | Габбро-диабаз',
    description: 'Описание тестовой страницы',
    path: '/catalog',
    jsonLd,
  })
  return <h1>Страница</h1>
}

describe('usePageMeta (§28)', () => {
  it('title, description, canonical, OG устанавливаются в head', () => {
    render(<PageWithMeta />)

    expect(document.title).toBe('Тестовая страница | Габбро-диабаз')
    expect(document.querySelector('meta[name="description"]')).toHaveAttribute('content', 'Описание тестовой страницы')
    expect(document.querySelector('meta[name="robots"]')).toHaveAttribute('content', 'index, follow')
    expect(document.querySelector('meta[property="og:title"]')).toHaveAttribute('content', 'Тестовая страница | Габбро-диабаз')
    expect(document.querySelector('meta[property="og:type"]')).toHaveAttribute('content', 'website')
    expect(document.querySelector('meta[property="og:url"]')).toHaveAttribute('content', expect.stringContaining('/catalog'))
  })

  it('JSON-LD добавляется одним блоком и удаляется при размонтировании', () => {
    const jsonLd = { '@context': 'https://schema.org', '@type': 'LocalBusiness', name: 'Габбро-диабаз' }
    const view = render(<PageWithMeta jsonLd={jsonLd} />)

    const scripts = document.head.querySelectorAll('script[data-page-meta]')
    expect(scripts.length).toBe(1)
    const parsed = JSON.parse(scripts[0].textContent ?? '{}') as { '@type': string }
    expect(parsed['@type']).toBe('LocalBusiness')

    view.unmount()
    expect(document.querySelectorAll('script[data-page-meta]').length).toBe(0)
    expect(document.querySelector('meta[name="description"]')).toBeNull()
    expect(document.title).not.toContain('Тестовая страница')
  })

  it('демо-профиль «Москва»: robots — noindex, nofollow (D-050)', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')
    render(<PageWithMeta />)
    expect(document.querySelector('meta[name="robots"]')).toHaveAttribute('content', 'noindex, nofollow')
  })

  it('несколько монтирований не дублируют meta-теги', async () => {
    const first = render(<PageWithMeta title="Первая | Габбро-диабаз" />)
    first.unmount()
    render(<PageWithMeta title="Вторая | Габбро-диабаз" />)

    await waitFor(() => {
      expect(document.querySelectorAll('meta[name="description"]').length).toBe(1)
      expect(document.title).toBe('Вторая | Габбро-диабаз')
      expect(screen.getByRole('heading', { name: 'Страница' })).toBeInTheDocument()
    })
  })
})