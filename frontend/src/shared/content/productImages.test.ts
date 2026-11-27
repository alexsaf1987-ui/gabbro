import { afterEach, describe, expect, it, vi } from 'vitest'
import { demoCatalogImage, fallbackProductImage, productImagePlaceholder } from './productImages'

afterEach(() => {
  vi.unstubAllEnvs()
})

describe('productImagePlaceholder (§44, D-047)', () => {
  it('возвращает реальное фото по типоразмеру seed-товара', () => {
    expect(productImagePlaceholder('80x80x50')).toBe('/images/gabbro-tiles.jpg')
    expect(productImagePlaceholder('80x80x80')).toBe('/images/gabbro-setts.jpg')
    expect(productImagePlaceholder('100x100x50')).toBe('/images/gabbro-paving.jpg')
    expect(productImagePlaceholder('100x100x100')).toBe('/images/gabbro-setts.jpg')
  })

  it('для неизвестного или пустого размера — общий фолбэк', () => {
    expect(productImagePlaceholder('200x200x50')).toBe(fallbackProductImage)
    expect(productImagePlaceholder('')).toBe(fallbackProductImage)
    expect(productImagePlaceholder(undefined)).toBe(fallbackProductImage)
    expect(productImagePlaceholder(null)).toBe(fallbackProductImage)
  })

  it('фото-заглушки — JPEG-ассеты, а не нарисованные SVG', () => {
    for (const size of ['80x80x50', '80x80x80', '100x100x50', '100x100x100']) {
      expect(productImagePlaceholder(size)).toMatch(/^\/images\/gabbro-.+\.jpg$/)
    }
  })
})

describe('демо-профиль «Москва»: единое фото каталога (D-053)', () => {
  it('ассет демо-профиля — JPEG-путь', () => {
    expect(demoCatalogImage).toBe('/images/gabbro-demo.jpg')
  })

  it('в профиле moscow все размеры и фолбэк возвращают единый снимок', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')

    for (const size of ['80x80x50', '80x80x80', '100x100x50', '100x100x100', '200x200x50', '', undefined, null]) {
      expect(productImagePlaceholder(size)).toBe(demoCatalogImage)
    }
  })

  it('без профиля единый демо-снимок не используется (BY-дефолт)', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', '')

    expect(productImagePlaceholder('80x80x50')).toBe('/images/gabbro-tiles.jpg')
    expect(productImagePlaceholder('200x200x50')).toBe(fallbackProductImage)
  })
})
