import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  DEMO_BANNER_TEXT,
  currencyLabel,
  isMoscowDemo,
  marketDeep,
  marketProfile,
  marketText,
  marketValue,
  moneySuffix,
  robotsContent,
} from './market'

afterEach(() => {
  vi.unstubAllEnvs()
})

describe('market — рыночный профиль (D-050)', () => {
  it('без VITE_DEMO_PROFILE — профиль BY, поведение прежнее', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', '')
    expect(marketProfile()).toBe('by')
    expect(isMoscowDemo()).toBe(false)
    expect(moneySuffix()).toBe(' BYN')
    expect(currencyLabel()).toBe('BYN')
    expect(robotsContent()).toBe('index, follow')
    expect(marketText('Доставка по всей Беларуси, склад в Борисове')).toBe(
      'Доставка по всей Беларуси, склад в Борисове',
    )
    expect(marketValue('BYN', '₽')).toBe('BYN')
    const source = { text: 'Беларусь' }
    expect(marketDeep(source)).toBe(source)
  })

  it('неизвестное значение профиля игнорируется (только moscow включает демо)', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'Moscow ') // регистр/пробелы нормализуются
    expect(isMoscowDemo()).toBe(true)
    vi.stubEnv('VITE_DEMO_PROFILE', 'minsk')
    expect(marketProfile()).toBe('by')
  })

  it('в профиле moscow: «₽», noindex, баннер, значение-переключатель', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')
    expect(moneySuffix()).toBe(' ₽')
    expect(currencyLabel()).toBe('₽')
    expect(robotsContent()).toBe('noindex, nofollow')
    expect(marketValue('BYN', '₽')).toBe('₽')
    expect(DEMO_BANNER_TEXT).toContain('Тестовый демонстрационный сайт')
    expect(DEMO_BANNER_TEXT).toContain('оплата не принимается')
  })

  it('в профиле moscow переводит географию BY → Москва/МО, не трогая остальное', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')
    expect(marketText('Плитка по всей Беларуси')).toBe('Плитка по Москве и Московской области')
    expect(marketText('Доставка по Беларуси')).toBe('Доставка по Москве и Московской области')
    expect(marketText('в Беларуси')).toBe('в Москве и Московской области')
    expect(marketText('всю Беларусь')).toBe('Москву и Московскую область')
    expect(marketText('со склада в Борисове')).toBe('со склада в Москве')
    expect(marketText('г. Борисов, ул. Примерная, 1')).toBe('г. Москва, ул. Примерная, 1')
    expect(marketText('по дорогам республики')).toBe('по дорогам Московской области')
    expect(marketText('Габбро-диабаз 80×80 мм')).toBe('Габбро-диабаз 80×80 мм')
  })

  it('marketDeep переводит строки во вложенных структурах', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')
    const source = {
      title: 'Доставка по всей Беларуси',
      items: ['склад в Борисове', { note: 'республики' }],
      count: 2,
    }
    expect(marketDeep(source)).toEqual({
      title: 'Доставка по Москве и Московской области',
      items: ['склад в Москве', { note: 'Московской области' }],
      count: 2,
    })
    // Исходный объект не мутируется.
    expect(source.title).toBe('Доставка по всей Беларуси')
  })
})
