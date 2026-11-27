import { describe, expect, it } from 'vitest'
import type { AdminProduct } from '../types'
import {
  allowedTransitions,
  canRestoreOrder,
  EMPTY_PRODUCT_FORM,
  EMPTY_SETTINGS_FORM,
  EMPTY_TARIFF_FORM,
  formatMoneyInput,
  parseDecimal,
  parseMoneyMinor,
  productFormToInput,
  productToForm,
  restoreDeadline,
  RESTORE_WINDOW_DAYS,
  settingsFormToPatch,
  tariffFormToInput,
  tariffToForm,
} from './form'

describe('parseMoneyMinor', () => {
  it('«2 200,50» → 220050', () => {
    expect(parseMoneyMinor('2 200,50')).toBe(220050)
    expect(parseMoneyMinor('2\u00a0200,5')).toBe(220050)
    expect(parseMoneyMinor('2200.50')).toBe(220050)
    expect(parseMoneyMinor('0')).toBe(0)
  })

  it('отклоняет неверный формат', () => {
    expect(parseMoneyMinor('')).toBeNull()
    expect(parseMoneyMinor('12,345')).toBeNull()
    expect(parseMoneyMinor('-5')).toBeNull()
    expect(parseMoneyMinor('12a')).toBeNull()
    expect(parseMoneyMinor('1.2.3')).toBeNull()
  })
})

describe('formatMoneyInput', () => {
  it('220050 → «2 200,50» и парсится обратно', () => {
    const formatted = formatMoneyInput(220050)
    expect(formatted).toBe('2 200,50')
    expect(parseMoneyMinor(formatted)).toBe(220050)
  })

  it('null → пустая строка', () => {
    expect(formatMoneyInput(null)).toBe('')
  })
})

describe('parseDecimal', () => {
  it('вес с 3 знаками', () => {
    expect(parseDecimal('123,456', 3)).toBe(123.456)
    expect(parseDecimal('1.5', 3)).toBe(1.5)
    expect(parseDecimal('1,2345', 3)).toBeNull()
    expect(parseDecimal('', 3)).toBeNull()
  })
})

describe('productFormToInput', () => {
  const validForm = {
    ...EMPTY_PRODUCT_FORM,
    name: 'Плитка',
    size_mm: '80x80x50',
    pcs_per_m2: '121',
    weight_per_m2: '123',
    price: '2 200,00',
  }

  it('валидная форма → ProductInput (копейки, только цена без НДС)', () => {
    const { input, errors } = productFormToInput(validForm)
    expect(errors).toEqual({})
    expect(input).toEqual({
      name: 'Плитка',
      size_mm: '80x80x50',
      pcs_per_m2: 121,
      weight_per_m2: 123,
      price_byn_minor: 220000,
      description: '',
      is_active: true,
    })
    expect(input).not.toHaveProperty('price_byn_vat_minor')
  })

  it('невалидные поля → ошибки, input = null', () => {
    const { input, errors } = productFormToInput({
      ...validForm,
      name: '',
      pcs_per_m2: '-1',
      weight_per_m2: '1,2345',
      price: 'abc',
    })
    expect(input).toBeNull()
    expect(errors.name).toBeTruthy()
    expect(errors.pcs_per_m2).toBeTruthy()
    expect(errors.weight_per_m2).toBeTruthy()
    expect(errors.price).toBeTruthy()
  })
})

describe('productToForm', () => {
  it('товар → форма (BYN из minor)', () => {
    const product: AdminProduct = {
      id: 1,
      name: 'Плитка',
      size_mm: '80x80x50',
      pcs_per_m2: 121,
      weight_per_m2: 123,
      price_byn_minor: 220000,
      price_byn_vat_minor: 242000,
      description: 'Описание',
      images: [],
      is_active: false,
    }
    const form = productToForm(product)
    expect(form.price).toBe('2 200,00')
    expect(form).not.toHaveProperty('vat')
    expect(form.is_active).toBe(false)
    expect(productFormToInput(form).input?.price_byn_minor).toBe(220000)
  })
})

describe('tariffFormToInput', () => {
  it('валидная форма → TariffInput', () => {
    const { input, errors } = tariffFormToInput({
      ...EMPTY_TARIFF_FORM,
      name: 'До 5 т',
      max_weight_kg: '5000,0',
      base_rate: '100,00',
      per_km_rate: '1,50',
      sort_order: '20',
    })
    expect(errors).toEqual({})
    expect(input).toEqual({
      name: 'До 5 т',
      max_weight_kg: 5000,
      base_rate_minor: 10000,
      per_km_rate_minor: 150,
      is_active: true,
      sort_order: 20,
    })
  })

  it('вес с 2 знаками → ошибка', () => {
    const { input, errors } = tariffFormToInput({ ...EMPTY_TARIFF_FORM, name: 'x', max_weight_kg: '1,55' })
    expect(input).toBeNull()
    expect(errors.max_weight_kg).toBeTruthy()
  })

  it('tariffToForm → tariffFormToInput round-trip', () => {
    const form = tariffToForm({
      name: 'До 20 т',
      max_weight_kg: 20000,
      base_rate_minor: 20000,
      per_km_rate_minor: 250,
      sort_order: 30,
      is_active: false,
    })
    const { input } = tariffFormToInput(form)
    expect(input?.base_rate_minor).toBe(20000)
    expect(input?.is_active).toBe(false)
  })
})

describe('allowedTransitions (§7)', () => {
  it('переходы соответствуют API.md', () => {
    expect(allowedTransitions('new')).toEqual(['confirmed', 'cancelled'])
    expect(allowedTransitions('confirmed')).toEqual(['in_progress', 'cancelled'])
    expect(allowedTransitions('in_progress')).toEqual(['completed', 'cancelled'])
    expect(allowedTransitions('completed')).toEqual([])
    expect(allowedTransitions('cancelled')).toEqual([])
    expect(allowedTransitions('unknown')).toEqual([])
  })
})

describe('canRestoreOrder / restoreDeadline (§6.14.1, D-040)', () => {
  const now = new Date('2026-09-18T12:00:00Z')
  const daysAgo = (days: number): string => new Date(now.getTime() - days * 24 * 60 * 60 * 1000).toISOString()

  it('cancelled в окне 30 дней → доступно', () => {
    expect(canRestoreOrder({ status: 'cancelled', updated_at: daysAgo(1) }, now)).toBe(true)
    expect(canRestoreOrder({ status: 'cancelled', updated_at: daysAgo(RESTORE_WINDOW_DAYS) }, now)).toBe(true)
  })

  it('cancelled старше 30 дней → недоступно', () => {
    expect(canRestoreOrder({ status: 'cancelled', updated_at: daysAgo(31) }, now)).toBe(false)
    expect(canRestoreOrder({ status: 'cancelled', updated_at: daysAgo(30.001) }, now)).toBe(false)
  })

  it('не cancelled → недоступно', () => {
    for (const status of ['new', 'confirmed', 'in_progress', 'completed']) {
      expect(canRestoreOrder({ status, updated_at: daysAgo(1) }, now)).toBe(false)
    }
  })

  it('битый updated_at → недоступно', () => {
    expect(canRestoreOrder({ status: 'cancelled', updated_at: 'не дата' }, now)).toBe(false)
    expect(canRestoreOrder({ status: 'cancelled', updated_at: '' }, now)).toBe(false)
  })

  it('restoreDeadline = updated_at + 30 дней; битая дата → null', () => {
    expect(restoreDeadline('2026-09-01T00:00:00Z')?.toISOString()).toBe('2026-10-01T00:00:00.000Z')
    expect(restoreDeadline('не дата')).toBeNull()
  })
})

describe('settingsFormToPatch', () => {
  const validForm = {
    ...EMPTY_SETTINGS_FORM,
    company_name: 'Габбро-диабаз',
    contact_phone: '+375 (00) 000-00-00',
    contact_email: 'info@example.by',
    contact_address: 'г. Борисов, ул. Примерная, 1',
    warehouse_lat: '54.2279',
    warehouse_lon: '28.5050',
    warehouse_address: 'г. Борисов (заглушка)',
    messengers: [{ type: 'telegram', url: 'https://t.me/gabbro' }],
    vat_rate_percent: '10',
  }

  it('валидная форма → patch (включая vat_rate_percent)', () => {
    const { patch, errors } = settingsFormToPatch(validForm)
    expect(errors).toEqual({})
    expect(patch?.company_name).toBe('Габбро-диабаз')
    expect(patch?.warehouse_lat).toBe(54.2279)
    expect(patch?.messengers).toEqual([{ type: 'telegram', url: 'https://t.me/gabbro' }])
    expect(patch?.vat_rate_percent).toBe(10)
  })

  it('ставка НДС: пусто/дробное/вне диапазона/не число → ошибка, patch = null', () => {
    for (const value of ['', '10,5', '10.5', '-1', '101', 'abc']) {
      const { patch, errors } = settingsFormToPatch({ ...validForm, vat_rate_percent: value })
      expect(patch).toBeNull()
      expect(errors.vat_rate_percent).toBeTruthy()
    }
  })

  it('границы ставки: 0 и 100 — валидны', () => {
    expect(settingsFormToPatch({ ...validForm, vat_rate_percent: '0' }).patch?.vat_rate_percent).toBe(0)
    expect(settingsFormToPatch({ ...validForm, vat_rate_percent: '100' }).patch?.vat_rate_percent).toBe(100)
  })

  it('невалидные координаты/ссылка → ошибки', () => {
    const { patch, errors } = settingsFormToPatch({
      ...validForm,
      warehouse_lat: '91',
      messengers: [{ type: '', url: 'javascript:alert(1)' }],
    })
    expect(patch).toBeNull()
    expect(errors.warehouse_lat).toBeTruthy()
    expect(errors['messengers.0.type']).toBeTruthy()
    expect(errors['messengers.0.url']).toBeTruthy()
  })
})