// Типы обратной связи (docs/API.md §5.8, §5.9, §6.24).

/** Публичные настройки сайта — GET /api/settings/public (§5.9). */
export interface PublicSettings {
  company_name: string
  contact_phone: string
  contact_email: string
  contact_address: string
  messengers: Messenger[]
  warehouse: { lat: number; lon: number; address: string }
}

export interface Messenger {
  type: string
  url: string
}

/** Поля формы обратной связи (API.md §5.8). */
export interface ContactSubmit {
  name: string
  phone: string
  email: string
  message: string
}

/** Ответ 201 POST /api/contact. */
export interface ContactCreated {
  id: number
}

/** Сообщение в админке — GET /api/admin/contact-messages (§6.24). */
export interface AdminContactMessage {
  id: number
  name: string
  phone: string
  email: string | null
  message: string
  created_at: string
}