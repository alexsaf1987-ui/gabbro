import { test, expect } from '@playwright/test'

// Мобильный layout (§29, TASK-092/100): на viewport ≤760px навигация — бургер-меню,
// при открытии меню появляются ссылки, горизонтального скролла нет.
test.use({ viewport: { width: 375, height: 667 } })

test('мобильный layout: бургер виден и открывает навигацию, нет горизонтального скролла', async ({
  page,
}) => {
  await page.goto('/')
  await page.waitForLoadState('networkidle')

  const burger = page.locator('.site-burger')
  await expect(burger).toBeVisible()
  await expect(burger).toHaveAttribute('aria-expanded', 'false')

  // нет горизонтального скролла на главной
  const hasHScroll = await page.evaluate(
    () => document.documentElement.scrollWidth > window.innerWidth + 1,
  )
  expect(hasHScroll).toBe(false)

  // открытие меню → ссылки каталога доступны и ведут на страницу
  await burger.click()
  await expect(burger).toHaveAttribute('aria-expanded', 'true')
  const catalogLink = page.getByRole('navigation', { name: 'Основная навигация' }).getByRole('link', { name: 'Каталог' })
  await expect(catalogLink).toBeVisible()
  await catalogLink.click()
  await page.waitForURL('**/catalog')
  await expect(page.locator('h1')).toBeVisible()

  // закрытие меню по Esc
  await page.keyboard.press('Escape')
  await expect(page.locator('.site-burger')).toHaveAttribute('aria-expanded', 'false')

  // на каталоге тоже нет горизонтального скролла
  const hScrollCatalog = await page.evaluate(
    () => document.documentElement.scrollWidth > window.innerWidth + 1,
  )
  expect(hScrollCatalog).toBe(false)

  // Этап 22/D-042: корзина с расчётом доставки и checkout без карты тоже без горизонтального скролла.
  const firstCard = page.locator('.product-card').first()
  await firstCard.locator('input[inputmode="decimal"]').fill('12,5')
  await firstCard.getByRole('button', { name: 'Добавить в корзину' }).click()
  await page.goto('/cart')
  await expect(page.getByRole('heading', { level: 1, name: 'Корзина' })).toBeVisible()
  await expect(page.locator('.delivery-map')).toBeVisible()
  const hScrollCart = await page.evaluate(
    () => document.documentElement.scrollWidth - window.innerWidth,
  )
  expect(hScrollCart).toBeLessThanOrEqual(1)

  await page.getByRole('radio', { name: 'Самовывоз со склада' }).check()
  await page.getByRole('button', { name: 'Оформить заказ' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Оформление заказа' })).toBeVisible()
  const hScrollCheckout = await page.evaluate(
    () => document.documentElement.scrollWidth - window.innerWidth,
  )
  expect(hScrollCheckout).toBeLessThanOrEqual(1)
})

// Этап 24/D-045: фиксированная полоса и lead в контенте не ломают мобильную вёрстку.
test('этап 24/D-045: внутренние страницы с фиксированной полосой на мобиле без горизонтального скролла', async ({ page }) => {
  for (const path of ['/catalog', '/delivery', '/reviews', '/about', '/contacts', '/cart', '/checkout']) {
    await page.goto(path)
    await expect(page.locator('.page-hero')).toBeVisible()
    await expect(page.locator('.page-lead').first()).toBeVisible()
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
    expect(overflow).toBeLessThanOrEqual(1)
  }
})