// Клиентская валидация формы обратной связи — зеркало API.md §9
// (сервер — источник истины, §20: server + client validation).

import type { ContactSubmit } from '../types'

const NAME_MIN = 2
const NAME_MAX = 100
const MESSAGE_MIN = 10
const MESSAGE_MAX = 5000
const EMAIL_MAX = 254

export interface ContactErrors {
  name?: string
  phone?: string
  email?: string
  message?: string
}

function normalizePhone(raw: string): string {
  let digits = ''
  for (let i = 0; i < raw.length; i += 1) {
    const char = raw[i]
    if (char >= '0' && char <= '9') digits += char
    else if (char === '+' && i === 0) continue
    else if (char === ' ' || char === '-' || char === '(' || char === ')') continue
    else return ''
  }
  if (digits.length < 9 || digits.length > 15) return ''
  return `+${digits}`
}

/** Валидация и нормализация полей формы (§9); возвращает ошибки и нормализованный ввод. */
export function validateContact(input: ContactSubmit): { errors: ContactErrors; input: ContactSubmit } {
  const errors: ContactErrors = {}

  const name = input.name.trim()
  if (name.length < NAME_MIN || name.length > NAME_MAX) {
    errors.name = `Имя: от ${NAME_MIN} до ${NAME_MAX} символов`
  }

  const phone = normalizePhone(input.phone.trim())
  if (phone === '') {
    errors.phone = 'Телефон: 9…15 цифр, допускаются +, пробелы, дефисы и скобки'
  }

  const email = input.email.trim()
  if (email !== '' && (email.length > EMAIL_MAX || email.indexOf('@') < 1)) {
    errors.email = `Email: необязателен, до ${EMAIL_MAX} символов, должен содержать «@» не первым символом`
  }

  const message = input.message.trim()
  if (message.length < MESSAGE_MIN || message.length > MESSAGE_MAX) {
    errors.message = `Сообщение: от ${MESSAGE_MIN} до ${MESSAGE_MAX} символов`
  }

  return { errors, input: { name, phone, email, message } }
}