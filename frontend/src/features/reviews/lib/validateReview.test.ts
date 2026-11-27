import { describe, expect, it } from 'vitest'
import { validateReviewPhotos, validateReviewText } from './validateReview'

describe('validateReviewText (§9)', () => {
  const base = { name: 'Анна', phone: '+375 (29) 123-45-67', rating: 5, text: 'Отличная плитка, рекомендую!' }

  it('валидная форма проходит и нормализуется', () => {
    const { errors, input } = validateReviewText({ ...base, name: '  Анна  ', phone: '+375 (29) 123-45-67 ' })
    expect(errors).toEqual({})
    expect(input.name).toBe('Анна')
    expect(input.phone).toBe('+375291234567')
  })

  it('имя короче 2 и длиннее 100 символов → ошибка', () => {
    expect(validateReviewText({ ...base, name: 'А' }).errors.name).toBeTruthy()
    expect(validateReviewText({ ...base, name: 'а'.repeat(101) }).errors.name).toBeTruthy()
    expect(validateReviewText({ ...base, name: '' }).errors.name).toBeTruthy()
  })

  it('телефон: 9…15 цифр; разделители допустимы', () => {
    expect(validateReviewText({ ...base, phone: '+37529123456' }).errors.phone).toBeUndefined() // 12 цифр
    expect(validateReviewText({ ...base, phone: '+375 (29) 123-45-67' }).errors.phone).toBeUndefined()
    expect(validateReviewText({ ...base, phone: '+37529' }).errors.phone).toBeTruthy()
    expect(validateReviewText({ ...base, phone: 'abc' }).errors.phone).toBeTruthy()
    expect(validateReviewText({ ...base, phone: '' }).errors.phone).toBeTruthy()
  })

  it('оценка: целое 1…5', () => {
    for (const rating of [0, 6, 1.5, NaN]) {
      expect(validateReviewText({ ...base, rating }).errors.rating).toBeTruthy()
    }
    for (const rating of [1, 3, 5]) {
      expect(validateReviewText({ ...base, rating }).errors.rating).toBeUndefined()
    }
  })

  it('текст: 10…2000 символов', () => {
    expect(validateReviewText({ ...base, text: 'короткий' }).errors.text).toBeTruthy()
    expect(validateReviewText({ ...base, text: '' }).errors.text).toBeTruthy()
    expect(validateReviewText({ ...base, text: 'т'.repeat(2001) }).errors.text).toBeTruthy()
    expect(validateReviewText({ ...base, text: 'т'.repeat(2000) }).errors.text).toBeUndefined()
  })
})

describe('validateReviewPhotos (§20, §32)', () => {
  function photo(name: string, type: string, size = 1024): File {
    return new File([new Uint8Array(size)], name, { type })
  }

  it('0…5 файлов допустимо', () => {
    expect(validateReviewPhotos([])).toBeNull()
    expect(validateReviewPhotos([photo('a.png', 'image/png'), photo('b.jpg', 'image/jpeg')])).toBeNull()
  })

  it('больше 5 файлов → ошибка', () => {
    const files = Array.from({ length: 6 }, () => photo('a.png', 'image/png'))
    expect(validateReviewPhotos(files)).toBe('Фотографий: не более 5')
  })

  it('файл больше 5 MiB → ошибка', () => {
    expect(validateReviewPhotos([photo('big.png', 'image/png', 5 * 1024 * 1024 + 1)])).toContain('5 MiB')
  })

  it('не-изображение → ошибка', () => {
    expect(validateReviewPhotos([photo('script.sh', 'application/x-sh')])).toContain('не является изображением')
    expect(validateReviewPhotos([photo('photo.exe', 'application/octet-stream')])).toContain('не является изображением')
    expect(validateReviewPhotos([photo('photo.txt', 'text/plain')])).toContain('не является изображением')
    // Расширение-изображение с корректным типом проходит лишь по типу.
    expect(validateReviewPhotos([photo('photo.webp', 'image/webp')])).toBeNull()
  })
})