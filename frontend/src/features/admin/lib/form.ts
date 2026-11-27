// Разбор/валидация admin-форм. Деньги — целые копейки BYN на целочисленной
// арифметике (без float, §4/D-003); сервер повторно валидирует всё (§10).

import type {
  AdminOrder,
  AdminProduct,
  AdminSettings,
  Messenger,
  OrderStatus,
  ProductInput,
  TariffInput,
} from '../types'
import { ORDER_TRANSITIONS } from '../types'
import { currencyLabel } from '../../../shared/content/market'

/** Нормализует пользовательский ввод: пробелы (в т.ч. неразрывные), запятая → точка. */
function normalizeNumberInput(value: string): string {
  return value.replace(/[\s\u00a0\u202f]/g, '').replace(',', '.')
}

/** «2 200,50» → 220050 (копейки). null — если формат неверен. */
export function parseMoneyMinor(value: string): number | null {
  const normalized = normalizeNumberInput(value)
  if (!/^\d+(\.\d{1,2})?$/.test(normalized)) return null
  const [rubles, kopecks = ''] = normalized.split('.')
  const minor = Number(rubles) * 100 + Number(kopecks.padEnd(2, '0'))
  return Number.isSafeInteger(minor) ? minor : null
}

/** 220050 → «2 200,50» (для input; парсится parseMoneyMinor). */
export function formatMoneyInput(minor: number | null): string {
  if (minor === null) return ''
  const rubles = Math.floor(Math.abs(minor) / 100)
  const kopecks = String(Math.abs(minor) % 100).padStart(2, '0')
  const grouped = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 0 })
    .format(rubles)
    .replace(/[\u00a0\u202f]/g, ' ')
  return `${minor < 0 ? '−' : ''}${grouped},${kopecks}`
}

/** Десятичное число с ограничением знаков (вес/координаты). null — если формат неверен. */
export function parseDecimal(value: string, maxDecimals: number): number | null {
  const normalized = normalizeNumberInput(value)
  if (!new RegExp(`^\\d+(\\.\\d{1,${maxDecimals}})?$`).test(normalized)) return null
  const parsed = Number(normalized)
  return Number.isFinite(parsed) ? parsed : null
}

// --- Товары (§6.6/§6.8, §24) ---

export interface ProductFormValues {
  name: string
  size_mm: string
  pcs_per_m2: string
  weight_per_m2: string
  /** Цена без НДС, BYN (ввод в админке, D-039). */
  price: string
  description: string
  is_active: boolean
}

export const EMPTY_PRODUCT_FORM: ProductFormValues = {
  name: '',
  size_mm: '',
  pcs_per_m2: '',
  weight_per_m2: '',
  price: '',
  description: '',
  is_active: true,
}

export function productToForm(product: AdminProduct): ProductFormValues {
  return {
    name: product.name,
    size_mm: product.size_mm,
    pcs_per_m2: String(product.pcs_per_m2),
    weight_per_m2: String(product.weight_per_m2),
    price: formatMoneyInput(product.price_byn_minor),
    description: product.description,
    is_active: product.is_active,
  }
}

export interface ProductFormResult {
  input: ProductInput | null
  errors: Record<string, string>
}

export function productFormToInput(values: ProductFormValues): ProductFormResult {
  const errors: Record<string, string> = {}

  const name = values.name.trim()
  if (name.length === 0 || name.length > 200) errors.name = 'Название: от 1 до 200 символов'
  const size = values.size_mm.trim()
  if (size.length === 0 || size.length > 50) errors.size_mm = 'Размер: от 1 до 50 символов'

  const pcs = Number(values.pcs_per_m2)
  if (!Number.isInteger(pcs) || pcs <= 0 || pcs > 1_000_000) {
    errors.pcs_per_m2 = 'Штук на м²: целое от 1 до 1 000 000'
  }
  const weight = parseDecimal(values.weight_per_m2, 3)
  if (weight === null || weight <= 0 || weight > 100_000) {
    errors.weight_per_m2 = 'Вес на м²: положительное число (до 3 знаков)'
  }
  const price = parseMoneyMinor(values.price)
  if (price === null) errors.price = `Цена без НДС: число в ${currencyLabel()} (до 2 знаков)`
  if (values.description.length > 5000) errors.description = 'Описание: не более 5000 символов'

  if (Object.keys(errors).length > 0) return { input: null, errors }
  return {
    input: {
      name,
      size_mm: size,
      pcs_per_m2: pcs,
      weight_per_m2: weight as number,
      price_byn_minor: price as number,
      description: values.description,
      is_active: values.is_active,
    },
    errors,
  }
}

// --- Тарифы (§6.19/§6.20) ---

export interface TariffFormValues {
  name: string
  max_weight_kg: string
  base_rate: string
  per_km_rate: string
  sort_order: string
  is_active: boolean
}

export const EMPTY_TARIFF_FORM: TariffFormValues = {
  name: '',
  max_weight_kg: '',
  base_rate: '',
  per_km_rate: '',
  sort_order: '0',
  is_active: true,
}

export function tariffToForm(tariff: {
  name: string
  max_weight_kg: number
  base_rate_minor: number
  per_km_rate_minor: number
  sort_order: number
  is_active: boolean
}): TariffFormValues {
  return {
    name: tariff.name,
    max_weight_kg: String(tariff.max_weight_kg),
    base_rate: formatMoneyInput(tariff.base_rate_minor),
    per_km_rate: formatMoneyInput(tariff.per_km_rate_minor),
    sort_order: String(tariff.sort_order),
    is_active: tariff.is_active,
  }
}

export interface TariffFormResult {
  input: TariffInput | null
  errors: Record<string, string>
}

export function tariffFormToInput(values: TariffFormValues): TariffFormResult {
  const errors: Record<string, string> = {}

  const name = values.name.trim()
  if (name.length === 0 || name.length > 100) errors.name = 'Название: от 1 до 100 символов'
  const maxWeight = parseDecimal(values.max_weight_kg, 1)
  if (maxWeight === null || maxWeight <= 0) errors.max_weight_kg = 'Грузоподъёмность: число > 0 (до 1 знака)'
  const base = parseMoneyMinor(values.base_rate)
  if (base === null) errors.base_rate = `Базовая ставка: число в ${currencyLabel()} (до 2 знаков)`
  const perKm = parseMoneyMinor(values.per_km_rate)
  if (perKm === null) errors.per_km_rate = `Ставка за км: число в ${currencyLabel()} (до 2 знаков)`
  const sortOrder = Number(values.sort_order)
  if (!Number.isInteger(sortOrder) || sortOrder < 0 || sortOrder > 1_000_000) {
    errors.sort_order = 'Порядок: целое от 0 до 1 000 000'
  }

  if (Object.keys(errors).length > 0) return { input: null, errors }
  return {
    input: {
      name,
      max_weight_kg: maxWeight as number,
      base_rate_minor: base as number,
      per_km_rate_minor: perKm as number,
      is_active: values.is_active,
      sort_order: sortOrder,
    },
    errors,
  }
}

// --- Заказы (§7): кнопки только допустимых переходов ---

export function allowedTransitions(status: string): OrderStatus[] {
  return ORDER_TRANSITIONS[status as OrderStatus] ?? []
}

/** Окно снятия отмены заказа — 30 дней от updated_at (D-040, API.md §6.14.1). */
export const RESTORE_WINDOW_DAYS = 30

/** Дедлайн возврата отменённого заказа (updated_at + 30 дней); null — битая дата. */
export function restoreDeadline(updatedAt: string): Date | null {
  const timestamp = Date.parse(updatedAt)
  if (Number.isNaN(timestamp)) return null
  return new Date(timestamp + RESTORE_WINDOW_DAYS * 24 * 60 * 60 * 1000)
}

/**
 * Доступен ли возврат заказа (UX-проверка; источник истины — сервер):
 * только cancelled и только в пределах окна 30 дней от updated_at (D-040).
 */
export function canRestoreOrder(
  order: Pick<AdminOrder, 'status' | 'updated_at'>,
  now: Date = new Date(),
): boolean {
  if (order.status !== 'cancelled') return false
  const deadline = restoreDeadline(order.updated_at)
  if (deadline === null) return false
  return now.getTime() <= deadline.getTime()
}

// --- Настройки (§6.23) ---

export interface SettingsFormValues {
  company_name: string
  contact_phone: string
  contact_email: string
  contact_address: string
  warehouse_lat: string
  warehouse_lon: string
  warehouse_address: string
  messengers: Messenger[]
  /** Ставка НДС, целое 0…100 (D-039). */
  vat_rate_percent: string
}

export const EMPTY_SETTINGS_FORM: SettingsFormValues = {
  company_name: '',
  contact_phone: '',
  contact_email: '',
  contact_address: '',
  warehouse_lat: '',
  warehouse_lon: '',
  warehouse_address: '',
  messengers: [],
  vat_rate_percent: '',
}

export function settingsToForm(settings: AdminSettings): SettingsFormValues {
  return {
    company_name: settings.company_name,
    contact_phone: settings.contact_phone,
    contact_email: settings.contact_email,
    contact_address: settings.contact_address,
    warehouse_lat: String(settings.warehouse_lat),
    warehouse_lon: String(settings.warehouse_lon),
    warehouse_address: settings.warehouse_address,
    messengers: settings.messengers.map((messenger) => ({ ...messenger })),
    vat_rate_percent: String(settings.vat_rate_percent),
  }
}

export interface SettingsFormResult {
  patch: Partial<AdminSettings> | null
  errors: Record<string, string>
}

export function settingsFormToPatch(values: SettingsFormValues): SettingsFormResult {
  const errors: Record<string, string> = {}

  const company = values.company_name.trim()
  if (company.length === 0 || company.length > 200) errors.company_name = 'Название: от 1 до 200 символов'
  const phone = values.contact_phone.trim()
  if (phone.length < 5 || phone.length > 50) errors.contact_phone = 'Телефон: от 5 до 50 символов'
  const email = values.contact_email.trim()
  if (email.length > 254 || !email.includes('@') || /\s/.test(email)) {
    errors.contact_email = 'Email: до 254 символов, обязателен символ @'
  }
  const address = values.contact_address.trim()
  if (address.length < 5 || address.length > 300) errors.contact_address = 'Адрес: от 5 до 300 символов'
  const lat = parseDecimal(values.warehouse_lat, 6)
  if (lat === null || lat < -90 || lat > 90) errors.warehouse_lat = 'Широта: число от −90 до 90'
  const lon = parseDecimal(values.warehouse_lon, 6)
  if (lon === null || lon < -180 || lon > 180) errors.warehouse_lon = 'Долгота: число от −180 до 180'
  const warehouseAddress = values.warehouse_address.trim()
  if (warehouseAddress.length < 5 || warehouseAddress.length > 300) {
    errors.warehouse_address = 'Адрес склада: от 5 до 300 символов'
  }

  // Ставка НДС — только целое 0…100 (строка/дробное/вне диапазона → ошибка, PATCH не уходит).
  const vatRaw = values.vat_rate_percent.trim()
  const vatRate = Number(vatRaw)
  if (!/^\d+$/.test(vatRaw) || !Number.isInteger(vatRate) || vatRate < 0 || vatRate > 100) {
    errors.vat_rate_percent = 'Ставка НДС: целое от 0 до 100'
  }

  const messengers: Messenger[] = []
  values.messengers.forEach((messenger, index) => {
    const type = messenger.type.trim()
    const url = messenger.url.trim()
    if (type.length === 0 || type.length > 50) {
      errors[`messengers.${index}.type`] = 'Тип: от 1 до 50 символов'
    }
    if (!/^https?:\/\/\S+$/.test(url) || url.length > 300) {
      errors[`messengers.${index}.url`] = 'Ссылка: http(s)://… до 300 символов'
    }
    messengers.push({ type, url })
  })

  if (Object.keys(errors).length > 0) return { patch: null, errors }
  return {
    patch: {
      company_name: company,
      contact_phone: phone,
      contact_email: email,
      contact_address: address,
      warehouse_lat: lat as number,
      warehouse_lon: lon as number,
      warehouse_address: warehouseAddress,
      messengers,
      vat_rate_percent: vatRate,
    },
    errors,
  }
}