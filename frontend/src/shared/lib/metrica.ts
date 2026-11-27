// Аналитика: Яндекс.Метрика + Вебвизор (D-048).
//
// Правила (зафиксированы решением D-048):
//  - счётчик работает ТОЛЬКО на публичных страницах: админка (`/admin*`) полностью вне
//    аналитики — иначе в записи Вебвизора попадали бы заказы покупателей, их телефоны
//    и адреса (персональные данные) и действия сотрудника;
//  - ID счётчика приходит из ОКРУЖЕНИЯ СБОРКИ (`VITE_YM_COUNTER_ID`, build-arg — TASK-251);
//    пустое значение = аналитика выключена, внешний скрипт не загружается;
//  - в тестах (`MODE === 'test'`) модуль не делает ничего;
//  - сайт — SPA (`BrowserRouter`), поэтому на смену маршрута отправляется `hit`:
//    без него все внутренние страницы схлопываются в один просмотр «/».
//
// Загрузчик повторяет официальный сниппет Метрики: до загрузки `tag.js` вызовы `ym`
// складываются в очередь, затем скрипт её разбирает.

/** Опции инициализации — как в сниппете, выданном владельцу (webvisor обязателен). */
const INIT_OPTIONS = {
  ssr: true,
  webvisor: true,
  clickmap: true,
  ecommerce: 'dataLayer',
  accurateTrackBounce: true,
  trackLinks: true,
} as const

interface YmFunction {
  (...args: unknown[]): void
  a?: unknown[]
  l?: number
}

declare global {
  interface Window {
    ym?: YmFunction
  }
}

/** Последний отправленный URL: `init` уже считает первый просмотр, а StrictMode
 *  дважды вызывает эффекты — без дедупликации был бы двойной счёт. */
let lastSentUrl: string | null = null

function counterId(): string {
  return String(import.meta.env.VITE_YM_COUNTER_ID ?? '').trim()
}

/** Админка — зона без аналитики (включая вложенные маршруты `/admin/...`). */
export function isAdminPath(path: string): boolean {
  return path === '/admin' || path.startsWith('/admin/')
}

/** Счётчик активен: есть ID, не тестовый режим и путь не админский. */
export function isMetricaEnabled(path: string = window.location.pathname): boolean {
  if (counterId() === '') return false
  if (import.meta.env.MODE === 'test') return false
  return !isAdminPath(path)
}

/** Загружает `tag.js` и инициализирует счётчик (вызывается один раз при старте приложения). */
export function initMetrica(path: string = window.location.pathname): void {
  if (!isMetricaEnabled(path)) return

  const id = counterId()
  const src = `https://mc.yandex.ru/metrika/tag.js?id=${id}`
  if (!document.querySelector(`script[src="${src}"]`)) {
    const script = document.createElement('script')
    script.async = true
    script.src = src
    document.head.appendChild(script)
  }

  if (!window.ym) {
    const queue: YmFunction = (...args: unknown[]) => {
      ;(queue.a ??= []).push(args)
    }
    queue.l = Date.now()
    window.ym = queue
  }

  window.ym(id, 'init', {
    ...INIT_OPTIONS,
    referrer: document.referrer,
    url: window.location.href,
  })
  lastSentUrl = window.location.href
}

/** Отправляет просмотр страницы при смене маршрута (SPA). Дубликаты не отправляются. */
export function trackPageView(path?: string): void {
  if (!isMetricaEnabled(path ?? window.location.pathname)) return

  const url = path ? new URL(path, window.location.origin).href : window.location.href
  if (url === lastSentUrl) return
  lastSentUrl = url
  window.ym?.(counterId(), 'hit', url, { title: document.title })
}
