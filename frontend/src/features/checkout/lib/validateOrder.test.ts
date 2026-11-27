import { describe, expect, it } from 'vitest'
import { isValidPhone, validateOrderForm, type OrderFormValues } from './validateOrder'

const VALID: OrderFormValues = {
  name: 'Иван Петров',
  phone: '+375 (29) 123-45-67',
  email: 'ivan@example.com',
  address: 'г. Минск, ул. Примерная, 10',
  comment: '',
}

describe('validateOrderForm (§9: зеркало серверных правил)', () => {
  it('валидные данные — без ошибок', () => {
    expect(validateOrderForm(VALID)).toEqual({})
  })

  it.each([
    ['короткое имя', { name: 'И' }, 'name'],
    ['имя 101 символ', { name: 'я'.repeat(101) }, 'name'],
    ['телефон без цифр', { phone: 'abc' }, 'phone'],
    ['телефон 8 цифр', { phone: '12345678' }, 'phone'],
    ['телефон 16 цифр', { phone: '1234567890123456' }, 'phone'],
    ['телефон с буквой', { phone: '+375 29 123 45 6a' }, 'phone'],
    ['email без @', { email: 'ivan.example.com' }, 'email'],
    ['email с @ в конце', { email: 'ivan@' }, 'email'],
    ['email с пробелом', { email: 'ivan @example.com' }, 'email'],
    ['короткий адрес', { address: 'дом' }, 'address'],
    ['длинный адрес', { address: 'у'.repeat(501) }, 'address'],
    ['длинный комментарий', { comment: 'к'.repeat(2001) }, 'comment'],
  ])('%s → ошибка поля %s', (_name, patch, field) => {
    const errors = validateOrderForm({ ...VALID, ...patch })
    expect(Object.keys(errors)).toContain(field)
  })

  it('номер без плюса и с разделителями допустим (§9)', () => {
    expect(isValidPhone('375 29 123-45-67')).toBe(true)
    expect(isValidPhone('+375291234567')).toBe(true)
    expect(isValidPhone('+375(29)1234567')).toBe(true)
    expect(isValidPhone('+375;291234567')).toBe(false)
  })

  it('комментарий пустой/пробельный — допустим', () => {
    expect(validateOrderForm({ ...VALID, comment: '   ' })).toEqual({})
  })
})