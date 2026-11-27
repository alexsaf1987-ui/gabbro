// Клиентская валидация формы checkout (§9, §16) — зеркало серверных правил.
// Это только UX: источник истины — серверная валидация (D-004); невалидные значения
// сервер всё равно отклонит (400 VALIDATION_ERROR).
import type { DeliveryMethod } from '../../../shared/api/types'

export interface OrderFormValues {
  name: string
  phone: string
  email: string
  address: string
  comment: string
}

export const EMPTY_ORDER_FORM: OrderFormValues = {
  name: '',
  phone: '',
  email: '',
  address: '',
  comment: '',
}

const MAX_NAME = 100
const MIN_NAME = 2
const MAX_EMAIL = 254
const MIN_ADDRESS = 5
const MAX_ADDRESS = 500
const MAX_COMMENT = 2000

/** Валидация полей §9: возвращает errors по ключам полей (пусто — всё корректно).
 *  Для `pickup` адрес не требуется — его подставляет сервер адресом склада (D-030). */
export function validateOrderForm(
  values: OrderFormValues,
  method: DeliveryMethod = 'delivery',
): Record<string, string> {
  const errors: Record<string, string> = {}

  const name = values.name.trim()
  if (name.length < MIN_NAME || name.length > MAX_NAME) {
    errors.name = `Имя: от ${MIN_NAME} до ${MAX_NAME} символов`
  }

  if (!isValidPhone(values.phone)) {
    errors.phone = 'Телефон: 9…15 цифр, допускаются +, пробелы, дефисы и скобки'
  }

  const email = values.email.trim()
  if (!isValidEmail(email)) {
    errors.email = 'Email: до 254 символов, обязателен символ @'
  }

  if (method === 'delivery') {
    const address = values.address.trim()
    if (address.length < MIN_ADDRESS || address.length > MAX_ADDRESS) {
      errors.address = `Адрес: от ${MIN_ADDRESS} до ${MAX_ADDRESS} символов`
    }
  }

  if (values.comment.trim().length > MAX_COMMENT) {
    errors.comment = `Комментарий: не более ${MAX_COMMENT} символов`
  }

  return errors
}

/** 9…15 цифр; допускаются «+» (в начале), пробелы, дефисы, скобки (§9). */
export function isValidPhone(raw: string): boolean {
  for (const [index, char] of [...raw].entries()) {
    const isDigit = char >= '0' && char <= '9'
    const isSeparator = char === ' ' || char === '-' || char === '(' || char === ')'
    const isLeadingPlus = char === '+' && index === 0
    if (!isDigit && !isSeparator && !isLeadingPlus) return false
  }
  const digits = raw.replace(/\D/g, '')
  return digits.length >= 9 && digits.length <= 15
}

function isValidEmail(email: string): boolean {
  if (email.length === 0 || email.length > MAX_EMAIL) return false
  if (/\s/.test(email)) return false
  const at = email.indexOf('@')
  return at > 0 && at < email.length - 1
}