// Контактные данные сайта. Seed/config-значения (§44, D-005): заменяются на реальные
// перед production или подтягиваются из GET /api/settings/public (§5.9) на этапе контента.
// Демо-профиль «Москва» (D-050): fallback-контакты тоже московские; реальные значения
// приходят из настроек демо-БД (TASK-261/263), UI-код контактов не меняется.

import { marketText, marketValue } from './market'

export interface SiteContent {
  companyName: string
  tagline: string
  phone: string
  email: string
  address: string
  workHours: string
}

export const siteContent: SiteContent = {
  companyName: 'Габбро-диабаз',
  tagline: marketText('Плитка из габбро-диабаза по всей Беларуси'),
  phone: marketValue('+375 (00) 000-00-00', '+7 (495) 000-00-00'),
  email: marketValue('info@example.by', 'info@example.ru'),
  address: marketText('г. Борисов, ул. Примерная, 1'),
  workHours: 'Пн–Сб, 9:00–18:00',
}

/** tel:-ссылка без пробелов и скобок (шапка, подвал, страницы). */
export function telHref(phone: string): string {
  return `tel:${phone.replace(/[^\d+]/g, '')}`
}

/**
 * Копирование номера в буфер обмена (desktop-поведение, D-025):
 * Clipboard API, при недоступности — fallback через временный textarea + execCommand.
 */
export async function copyPhoneToClipboard(phone: string): Promise<boolean> {
  try {
    if (typeof navigator !== 'undefined' && navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(phone)
      return true
    }
  } catch {
    // Браузер отклонил Clipboard API (нет разрешения/не HTTPS) — пробуем fallback.
  }
  try {
    const textarea = document.createElement('textarea')
    textarea.value = phone
    textarea.setAttribute('readonly', '')
    textarea.style.position = 'fixed'
    textarea.style.opacity = '0'
    document.body.appendChild(textarea)
    textarea.select()
    const copied = document.execCommand('copy')
    document.body.removeChild(textarea)
    return copied
  } catch {
    return false
  }
}
