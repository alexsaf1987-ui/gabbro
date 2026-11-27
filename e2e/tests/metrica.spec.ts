// E2E этапа 27 (TASK-250, D-048): Яндекс.Метрика + Вебвизор.
//   счётчик грузится ТОЛЬКО на публичных страницах; SPA-переходы считаются отдельными
//   просмотрами; в админке (/admin) счётчика нет вообще — 0 запросов к mc.yandex.ru.
// Внешняя сеть не используется: tag.js отдаётся заглушкой, вызовы `ym` перехватываются
// (модуль аналитики сохраняет уже существующую функцию window.ym — см. metrica.ts).
import { expect, test } from '@playwright/test'

/** Тестовый ID: тот же, что передаёт e2e-стенду `e2e/scripts/run-e2e.sh`. */
const ID = '99999999'

type YmCall = unknown[]

declare global {
  interface Window {
    __ymCalls: YmCall[]
  }
}

/** Подменяет `ym` до старта приложения: модуль увидит готовую функцию и будет писать в неё. */
async function stubYm(page: import('@playwright/test').Page): Promise<void> {
  await page.addInitScript(() => {
    window.__ymCalls = []
    const ym = (...args: unknown[]) => {
      window.__ymCalls.push(args)
    }
    ;(window as unknown as { ym: unknown }).ym = ym
  })
}

async function ymCalls(page: import('@playwright/test').Page): Promise<YmCall[]> {
  return page.evaluate(() => window.__ymCalls)
}

test('этап 27: счётчик есть на публичных страницах, SPA-переход — отдельный просмотр', async ({ page }) => {
  const metricaRequests: string[] = []
  await stubYm(page)
  await page.route('**/mc.yandex.ru/**', (route) => {
    metricaRequests.push(route.request().url())
    return route.fulfill({ status: 200, contentType: 'application/javascript', body: '' })
  })

  await page.goto('/')
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()

  // Счётчик загружен с ID из окружения сборки.
  await expect.poll(() => metricaRequests.some((url) => url.includes(`tag.js?id=${ID}`))).toBe(true)

  // Инициализация — с включённым Вебвизором (требование D-048).
  const [init] = await ymCalls(page)
  expect(init?.[0]).toBe(ID)
  expect(init?.[1]).toBe('init')
  expect(init?.[2]).toMatchObject({ webvisor: true, clickmap: true, trackLinks: true })

  // SPA: переход по сайту — отдельный просмотр, а не «всё на одной странице».
  const nav = page.getByRole('navigation', { name: 'Основная навигация' })
  await nav.getByRole('link', { name: 'Каталог' }).click()
  await expect(page).toHaveURL(/\/catalog$/)

  await expect
    .poll(async () => (await ymCalls(page)).some((call) => call[1] === 'hit' && String(call[2]).endsWith('/catalog')))
    .toBe(true)
})

test('этап 27: в админке счётчика Метрики нет', async ({ page }) => {
  const metricaRequests: string[] = []
  await stubYm(page)
  await page.route('**/mc.yandex.ru/**', (route) => {
    metricaRequests.push(route.request().url())
    return route.fulfill({ status: 200, contentType: 'application/javascript', body: '' })
  })

  await page.goto('/admin')
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()

  // Ни загрузки tag.js, ни вызовов ym: в Вебвизор не должны попадать заказы покупателей
  // и их персональные данные (D-048).
  expect(metricaRequests).toEqual([])
  expect(await ymCalls(page)).toEqual([])
})
