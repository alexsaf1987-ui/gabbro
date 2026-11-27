import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { DEMO_BANNER_TEXT } from '../content/market'
import { DemoBanner } from './DemoBanner'

afterEach(() => {
  vi.unstubAllEnvs()
})

describe('DemoBanner (D-050): пометка «тестовый сайт»', () => {
  it('без демо-профиля не рендерится', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', '')
    const { container } = render(<DemoBanner />)
    expect(container).toBeEmptyDOMElement()
  })

  it('в профиле moscow показывает текст пометки', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')
    render(<DemoBanner />)
    expect(screen.getByRole('note')).toHaveTextContent(DEMO_BANNER_TEXT)
  })
})
