// Единый api-клиент: типизированные GET-запросы и единственный парсер ошибок §26.
import type { ApiErrorBody, ApiErrorCode } from './types'

const API_ERROR_CODES: ReadonlySet<string> = new Set([
  'VALIDATION_ERROR',
  'UNAUTHORIZED',
  'FORBIDDEN',
  'NOT_FOUND',
  'CONFLICT',
  'PAYLOAD_TOO_LARGE',
  'UNSUPPORTED_MEDIA_TYPE',
  'OVERWEIGHT',
  'RATE_LIMITED',
  'EXTERNAL_SERVICE_UNAVAILABLE',
  'INTERNAL_ERROR',
])

export class ApiError extends Error {
  readonly code: ApiErrorCode
  readonly status: number
  readonly details: Record<string, unknown>

  constructor(code: ApiErrorCode, status: number, message: string, details: Record<string, unknown>) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
    this.details = details
  }
}

function isApiErrorBody(value: unknown): value is ApiErrorBody {
  if (typeof value !== 'object' || value === null) return false
  const error = (value as { error?: unknown }).error
  if (typeof error !== 'object' || error === null) return false
  const { code, message } = error as { code?: unknown; message?: unknown }
  return typeof code === 'string' && API_ERROR_CODES.has(code) && typeof message === 'string'
}

function toApiError(status: number, body: unknown): ApiError {
  if (isApiErrorBody(body)) {
    const { code, message, details } = body.error
    return new ApiError(code, status, message, details ?? {})
  }
  return new ApiError('INTERNAL_ERROR', status, 'Неизвестная ошибка сервера', {})
}

async function parseResponse<T>(response: Response): Promise<T> {
  const text = await response.text()
  let body: unknown = null
  if (text.length > 0) {
    try {
      body = JSON.parse(text)
    } catch {
      body = null
    }
  }
  if (!response.ok) {
    throw toApiError(response.status, body)
  }
  if (body === null) {
    throw new ApiError('INTERNAL_ERROR', response.status, 'Пустой ответ сервера', {})
  }
  return body as T
}

export async function apiGet<T>(path: string, signal?: AbortSignal): Promise<T> {
  let response: Response
  try {
    response = await fetch(path, { headers: { Accept: 'application/json' }, signal })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    throw new ApiError('NETWORK_ERROR', 0, 'Не удалось связаться с сервером', {})
  }
  return parseResponse<T>(response)
}

/** POST с JSON-телом (API.md §5.4 и др.). Ошибки — единый формат §26. */
export async function apiPost<T>(path: string, body: unknown, signal?: AbortSignal): Promise<T> {
  return requestJSON<T>('POST', path, body, signal)
}

/** PATCH с JSON-телом (admin-мутации, API.md §6). */
export async function apiPatch<T>(path: string, body: unknown, signal?: AbortSignal): Promise<T> {
  return requestJSON<T>('PATCH', path, body, signal)
}

async function requestJSON<T>(
  method: 'POST' | 'PATCH',
  path: string,
  body: unknown,
  signal?: AbortSignal,
): Promise<T> {
  let response: Response
  try {
    response = await fetch(path, {
      method,
      headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
      signal,
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    throw new ApiError('NETWORK_ERROR', 0, 'Не удалось связаться с сервером', {})
  }
  return parseResponse<T>(response)
}

/** POST без тела запроса и без тела ответа (например, logout → 204, API.md §6.2). */
export async function apiPostNoContent(path: string, signal?: AbortSignal): Promise<void> {
  let response: Response
  try {
    response = await fetch(path, { method: 'POST', headers: { Accept: 'application/json' }, signal })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    throw new ApiError('NETWORK_ERROR', 0, 'Не удалось связаться с сервером', {})
  }
  const text = await response.text()
  if (!response.ok) {
    let body: unknown = null
    try {
      body = text.length > 0 ? JSON.parse(text) : null
    } catch {
      body = null
    }
    throw toApiError(response.status, body)
  }
}

/** DELETE (admin-мутации): 204 без тела; ошибки — единый формат §26. */
export async function apiDelete(path: string, signal?: AbortSignal): Promise<void> {
  let response: Response
  try {
    response = await fetch(path, { method: 'DELETE', headers: { Accept: 'application/json' }, signal })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    throw new ApiError('NETWORK_ERROR', 0, 'Не удалось связаться с сервером', {})
  }
  const text = await response.text()
  if (!response.ok) {
    let body: unknown = null
    try {
      body = text.length > 0 ? JSON.parse(text) : null
    } catch {
      body = null
    }
    throw toApiError(response.status, body)
  }
}

/** Multipart-загрузка (изображения товаров/отзывов, API.md §6.10/§5.7). */
export async function apiUpload<T>(
  path: string,
  file: File,
  fields?: Record<string, string>,
  signal?: AbortSignal,
): Promise<T> {
  const form = new FormData()
  form.append('file', file)
  for (const [key, value] of Object.entries(fields ?? {})) {
    form.append(key, value)
  }

  let response: Response
  try {
    response = await fetch(path, { method: 'POST', body: form, headers: { Accept: 'application/json' }, signal })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    throw new ApiError('NETWORK_ERROR', 0, 'Не удалось связаться с сервером', {})
  }
  return parseResponse<T>(response)
}

/**
 * Multipart-загрузка нескольких файлов в одно поле (photos[] у отзывов, API.md §5.7):
 * поля + N файлов, единый парсер ошибок §26.
 */
export async function apiUploadFiles<T>(
  path: string,
  fieldName: string,
  files: File[],
  fields?: Record<string, string>,
  signal?: AbortSignal,
): Promise<T> {
  const form = new FormData()
  for (const [key, value] of Object.entries(fields ?? {})) {
    form.append(key, value)
  }
  for (const file of files) {
    form.append(fieldName, file)
  }

  let response: Response
  try {
    response = await fetch(path, { method: 'POST', body: form, headers: { Accept: 'application/json' }, signal })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    throw new ApiError('NETWORK_ERROR', 0, 'Не удалось связаться с сервером', {})
  }
  return parseResponse<T>(response)
}
