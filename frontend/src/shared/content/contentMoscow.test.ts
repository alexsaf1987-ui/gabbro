// Контентные модули §7 в демо-профиле «Москва» (D-050, Этап 28).
// Профиль читается модулями при импорте, поэтому тест сбрасывает модульный кэш и
// импортирует их заново уже с `VITE_DEMO_PROFILE=moscow` (BY-режим проверяется отдельно).
import { afterEach, describe, expect, it, vi } from 'vitest'

const BY_WORDS = ['Беларус', 'Борисов', 'республик', 'Республик']

function collectStrings(value: unknown, out: string[] = []): string[] {
  if (typeof value === 'string') {
    out.push(value)
  } else if (Array.isArray(value)) {
    for (const item of value) collectStrings(item, out)
  } else if (typeof value === 'object' && value !== null) {
    for (const item of Object.values(value)) collectStrings(item, out)
  }
  return out
}

/** Все публичные контентные модули (тексты, SEO, hero, конфиг склада). */
async function loadContentModules() {
  return Promise.all([
    import('./site'),
    import('./seo'),
    import('./about'),
    import('./delivery'),
    import('./home'),
    import('./pageHero'),
    import('../../features/delivery/config'),
  ])
}

afterEach(() => {
  vi.unstubAllEnvs()
  vi.resetModules()
})

describe('контент в демо-профиле «Москва» (D-050)', () => {
  it('без профиля BY-тексты остаются дефолтом (откат не ломает сайт)', async () => {
    vi.stubEnv('VITE_DEMO_PROFILE', '')
    vi.resetModules()
    const [site, , , delivery, , , config] = await loadContentModules()

    expect(site.siteContent.tagline).toBe('Плитка из габбро-диабаза по всей Беларуси')
    expect(site.siteContent.phone).toBe('+375 (00) 000-00-00')
    expect(site.siteContent.address).toBe('г. Борисов, ул. Примерная, 1')
    expect(delivery.deliveryContent.eyebrow).toBe('Доставка по Беларуси')
    expect(config.WAREHOUSE.label).toBe('Склад (г. Борисов)')
  })

  it('в профиле moscow нет «Беларус/Борисов/республик», метки «Москв…» есть', async () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')
    vi.resetModules()
    const modules = await loadContentModules()
    const strings = modules.flatMap((module) => collectStrings(module))
    const joined = strings.join('\n')

    for (const word of BY_WORDS) {
      expect(joined).not.toContain(word)
    }
    expect(joined).toContain('Москв')
    expect(strings.some((value) => value.includes('Московской области'))).toBe(true)
  })

  it('в профиле moscow контакты-fallback и склад — московские', async () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')
    vi.resetModules()
    const [site, , , , , , config] = await loadContentModules()

    expect(site.siteContent.phone).toBe('+7 (495) 000-00-00')
    expect(site.siteContent.email).toBe('info@example.ru')
    expect(site.siteContent.address).toBe('г. Москва, ул. Примерная, 1')
    expect(config.WAREHOUSE.label).toBe('Склад (г. Москва)')
  })

  it('в профиле moscow галерея главной — единый демо-снимок (D-054)', async () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')
    vi.resetModules()
    const { homeContent } = await import('./home')

    expect(homeContent.gallery.map((item) => item.src)).toEqual([
      '/images/gabbro-demo.jpg',
      '/images/gabbro-demo.jpg',
      '/images/gabbro-demo.jpg',
    ])
  })

  it('без профиля галерея главной — прежние фото (D-047, откат)', async () => {
    vi.stubEnv('VITE_DEMO_PROFILE', '')
    vi.resetModules()
    const { homeContent } = await import('./home')

    expect(homeContent.gallery.map((item) => item.src)).toEqual([
      '/images/gabbro-setts.jpg',
      '/images/gabbro-tiles.jpg',
      '/images/gabbro-paving.jpg',
    ])
  })
})
