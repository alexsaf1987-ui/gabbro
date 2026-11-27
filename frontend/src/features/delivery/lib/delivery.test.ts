import { describe, expect, it } from 'vitest'
import {
  decodePolyline,
  formatDestination,
  formatDistanceKm,
  isReverseResultUsable,
  isValidCoordinates,
  distanceMeters,
} from './delivery'

describe('isValidCoordinates (API.md §9)', () => {
  it('принимает границы и обычные точки', () => {
    expect(isValidCoordinates(54.2279, 28.505)).toBe(true)
    expect(isValidCoordinates(0, 0)).toBe(true)
    expect(isValidCoordinates(-90, -180)).toBe(true)
    expect(isValidCoordinates(90, 180)).toBe(true)
  })

  it('отвергает NaN/Infinity и выход за диапазоны', () => {
    expect(isValidCoordinates(Number.NaN, 0)).toBe(false)
    expect(isValidCoordinates(0, Number.POSITIVE_INFINITY)).toBe(false)
    expect(isValidCoordinates(90.0001, 0)).toBe(false)
    expect(isValidCoordinates(0, -180.0001)).toBe(false)
  })
})

describe('форматирование', () => {
  it('distance_km с двумя знаками', () => {
    expect(formatDistanceKm(10.42)).toMatch(/10,42\s*км/)
    expect(formatDistanceKm(0)).toMatch(/0,00\s*км/)
  })

  it('координаты точки Б', () => {
    expect(formatDestination({ lat: 54.1, lon: 28.5 })).toBe('54.10000, 28.50000')
  })
})

describe('обратный геокодинг: порог расхождения (D-034)', () => {
  it('distanceMeters считает расстояние по гаверсинусу', () => {
    expect(distanceMeters({ lat: 54.2279, lon: 28.505 }, { lat: 54.2279, lon: 28.505 })).toBe(0)
    // ~0.01° по широте ≈ 1.11 км.
    expect(distanceMeters({ lat: 54.2, lon: 28.6 }, { lat: 54.21, lon: 28.6 })).toBeGreaterThan(1000)
  })

  it('isReverseResultUsable: близкий адрес — да, далёкий — нет', () => {
    const click = { lat: 54.043225, lon: 28.085944 }
    expect(isReverseResultUsable(click, { lat: 54.0432249, lon: 28.0859443 })).toBe(true)
    // Точка в поле: Nominatim вернул дом в километрах — не подставляем.
    expect(isReverseResultUsable({ lat: 54.02, lon: 28.1 }, { lat: 54.043225, lon: 28.085944 })).toBe(false)
  })
})

describe('decodePolyline (encoded polyline, D-035)', () => {
  it('декодирует контрольный пример (precision 5)', () => {
    expect(decodePolyline('_p~iF~ps|U_ulLnnqC_mqNvxq`@')).toEqual([
      { lat: 38.5, lon: -120.2 },
      { lat: 40.7, lon: -120.95 },
      { lat: 43.252, lon: -126.453 },
    ])
  })

  it('пустая или битая строка → [] (линию не рисуем)', () => {
    expect(decodePolyline('')).toEqual([])
    expect(decodePolyline('ab')).toEqual([])
    expect(decodePolyline('_p~iF~ps|U_###')).toEqual([])
  })
})