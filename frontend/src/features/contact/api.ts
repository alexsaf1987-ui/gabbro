// Публичный API обратной связи (docs/API.md §5.8): JSON-форма, единый парсер ошибок §26.
// Контакты каталога — GET /api/settings/public (§5.9) с fallback на site-content (D-005).

import { apiGet, apiPost } from '../../shared/api/client'
import type { ContactCreated, ContactSubmit, PublicSettings } from './types'

export interface ContactListParams {
  page?: number
  per_page?: number
}

export function fetchPublicSettings(signal?: AbortSignal): Promise<PublicSettings> {
  return apiGet<PublicSettings>('/api/settings/public', signal)
}

/** POST /api/contact: JSON {name, phone, email, message} → 201 {id}. */
export function submitContact(input: ContactSubmit, signal?: AbortSignal): Promise<ContactCreated> {
  return apiPost<ContactCreated>(
    '/api/contact',
    {
      name: input.name,
      phone: input.phone,
      email: input.email === '' ? null : input.email,
      message: input.message,
    },
    signal,
  )
}

/** Админка §6.24: список сообщений (использует cookie-сессию админки). */
export function fetchAdminContactMessages(params: ContactListParams, signal?: AbortSignal) {
  const search = new URLSearchParams()
  if (params.page !== undefined) search.set('page', String(params.page))
  if (params.per_page !== undefined) search.set('per_page', String(params.per_page))
  const query = search.toString()
  return apiGet<{ items: import('./types').AdminContactMessage[]; total: number; page: number; per_page: number }>(
    `/api/admin/contact-messages${query === '' ? '' : `?${query}`}`,
    signal,
  )
}