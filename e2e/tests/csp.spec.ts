// E2E этапа 34 (TASK-295, D-056 решение 5): Content-Security-Policy не ломает страницы.
//   На ключевых публичных страницах (аналитика D-048 включена, карта Leaflet, каталог)
//   и в админке не возникает нарушений CSP (событие securitypolicyviolation);
//   Метрика по-прежнему загружается на публичных страницах и не грузится в /admin.
// Внешняя сеть не используется: tag.js и запросы Метрики перехватываются заглушкой.
import { expect, test } from '@playwright/test'

/** Тестовый ID: тот же, что передаёт e2e-стенду `e2e/scripts/run-e2e.sh`. */
const ID = '99999999'

declare global {
  interface Window {
    __cspViolations: string[]
    __ymCalls: unknown[][]
  }
}

/** Записывает нарушения CSP и подменяет `ym` (аналитика не уходит наружу). */
async function instrument(page: import('@playwright/test').Page): Promise<void> {
  await page.addInitScript(() => {
    window.__cspViolations = []
    window.__ymCalls = []
    document.addEventListener('securitypolicyviolation', (e) => {
      window.__cspViolations.push(`${e.violatedDirective} ${e.blockedURI}`)
    })
    ;(window as unknown as { ym: unknown }).ym = (...args: unknown[]) => {
      window.__ymCalls.push(args)
    }
  })
}

async function violations(page: import('@playwright/test').Page): Promise<string[]> {
  return page.evaluate(() => window.__cspViolations)
}

test('этап 34: публичные страницы и карта — без нарушений CSP, Метрика загружается', async ({ page }) => {
  await instrument(page)
  const metricaRequests: string[] = []
  await page.route('**/mc.yandex.ru/**', (route) => {
    metricaRequests.push(route.request().url())
    return route.fulfill({ status: 200, contentType: 'application/javascript', body: '' })
  })

  // Главная → каталог (товар в корзину) → корзина (карта Leaflet, D-042) → контакты:
  // SPA-переходы тоже проверяются.
  await page.goto('/')
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  await expect.poll(() => metricaRequests.some((url) => url.includes(`tag.js?id=${ID}`))).toBe(true)

  const nav = page.getByRole('navigation', { name: 'Основная навигация' })
  await nav.getByRole('link', { name: 'Каталог', exact: true }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Каталог плитки' })).toBeVisible()
  const firstCard = page.locator('.product-card').first()
  await firstCard.locator('input[inputmode="decimal"]').fill('12,5')
  await firstCard.getByRole('button', { name: 'Добавить в корзину' }).click()
  await expect(firstCard.getByRole('status')).toContainText('Добавлено')

  await nav.getByRole('link', { name: /Корзина/ }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Корзина' })).toBeVisible()
  await expect(page.locator('.delivery-map')).toBeVisible({ timeout: 15000 })
  await expect(page.locator('.leaflet-container')).toBeVisible()

  await nav.getByRole('link', { name: 'Контакты' }).click()
  await expect(page).toHaveURL(/\/contacts$/)
  await expect(page.getByRole('heading', { level: 1, name: 'Контакты' })).toBeVisible()

  expect(await violations(page)).toEqual([])
})

test('этап 34: админка открывается без нарушений CSP и вне счётчика Метрики', async ({ page }) => {
  await instrument(page)
  const metricaRequests: string[] = []
  await page.route('**/mc.yandex.ru/**', (route) => {
    metricaRequests.push(route.request().url())
    return route.fulfill({ status: 200, contentType: 'application/javascript', body: '' })
  })

  await page.goto('/admin/login')
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()

  expect(await violations(page)).toEqual([])
  expect(metricaRequests).toEqual([])
})

test('этап 34: CSP действительно применяется (контроль: инлайн-скрипт блокируется)', async ({ page }) => {
  // Без этого контроля «0 нарушений» мог бы значить, что заголовок не применяется вовсе.
  await instrument(page)
  await page.route('**/mc.yandex.ru/**', (route) => route.fulfill({ status: 200, body: '' }))

  await page.goto('/about')
  await expect(page.getByRole('heading', { level: 1, name: 'О нас' })).toBeVisible()
  await page.evaluate(() => {
    const s = document.createElement('script')
    s.textContent = 'window.__inlineRan = true'
    document.head.appendChild(s)
  })
  await expect.poll(() => violations(page)).toEqual(expect.arrayContaining([expect.stringMatching(/^script-src/)]))
  expect(await page.evaluate(() => (window as unknown as { __inlineRan?: boolean }).__inlineRan)).toBeUndefined()
})
