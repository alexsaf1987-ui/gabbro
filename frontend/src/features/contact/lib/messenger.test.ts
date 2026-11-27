import { describe, expect, it } from 'vitest'
import { messengerLabel } from './messenger'

describe('messengerLabel (D-055)', () => {
  it('известные мессенджеры — человекочитаемые подписи', () => {
    expect(messengerLabel('telegram')).toBe('Telegram')
    expect(messengerLabel('whatsapp')).toBe('WhatsApp')
    expect(messengerLabel('viber')).toBe('Viber')
    expect(messengerLabel('instagram')).toBe('Instagram')
  })

  it('регистр и пробелы нормализуются', () => {
    expect(messengerLabel(' Telegram ')).toBe('Telegram')
    expect(messengerLabel('WHATSAPP')).toBe('WhatsApp')
  })

  it('неизвестный тип — первая буква заглавная, остальное как есть', () => {
    expect(messengerLabel('skype')).toBe('Skype')
    expect(messengerLabel('телеграм')).toBe('Телеграм')
  })

  it('пустой тип → пустая подпись', () => {
    expect(messengerLabel('')).toBe('')
    expect(messengerLabel('   ')).toBe('')
  })
})
