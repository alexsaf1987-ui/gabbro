import { describe, expect, it } from 'vitest'
import { parseSizeMm } from './size'

describe('parseSizeMm', () => {
  it('80x80x50 → размер и толщина', () => {
    expect(parseSizeMm('80x80x50')).toEqual({
      widthMm: 80,
      heightMm: 80,
      thicknessMm: 50,
      label: '80×80×50 мм',
    })
  })

  it('100x100x100', () => {
    expect(parseSizeMm('100x100x100')?.thicknessMm).toBe(100)
  })

  it('некорректные значения → null', () => {
    expect(parseSizeMm('abc')).toBeNull()
    expect(parseSizeMm('80x80')).toBeNull()
    expect(parseSizeMm('80x80x-5')).toBeNull()
    expect(parseSizeMm('80x80x0')).toBeNull()
  })
})