// E2E этапа 7 — admin-часть главного сценария §39 (D-015):
//   создать заказ (API) → открыть admin → login (§6.1) → увидеть заказ (§6.12)
//   → изменить статус (§6.14) → проверить БД → logout (§6.2).
// Внешние API — локальные заглушки (e2e/scripts/external-stubs.mjs, D-015).
import { expect, test } from '@playwright/test'
import pg from 'pg'

const DB = 'postgres://gabbro:gabbro@localhost:5433/gabbro?sslmode=disable'
const ADMIN_PASSWORD = 'e2e-password-123'

async function createOrderViaApi(request: import('@playwright/test').APIRequestContext): Promise<string> {
  const quote = await request.post('/api/delivery/quote', {
    data: {
      items: [{ product_id: 1, area_m2: 12.5 }],
      destination: { lat: 54.5, lon: 28.5 },
    },
  })
  expect(quote.ok()).toBeTruthy()
  const quoteBody = (await quote.json()) as { total_minor: number }
  expect(quoteBody.total_minor).toBe(3036563)

  const response = await request.post('/api/orders', {
    data: {
      customer: { name: 'Иван Петров', phone: '+375291234567', email: 'ivan@example.com' },
      address: 'г. Минск, ул. Примерная, 10',
      destination: { lat: 54.5, lon: 28.5 },
      comment: 'Тест админки',
      items: [{ product_id: 1, area_m2: 12.5 }],
    },
  })
  expect(response.ok()).toBeTruthy()
  const body = (await response.json()) as { order_number: string }
  return body.order_number
}

test('admin: login → увидеть заказ → сменить статус → logout (§39 admin-часть)', async ({ page, request }) => {
  const client = new pg.Client({ connectionString: DB })
  await client.connect()

  // Заказ создаётся до входа в админку (публичный flow уже покрыт main-scenario.spec.ts).
  const orderNumber = await createOrderViaApi(request)

  // Открыть admin → guard уводит на login (§22).
  await page.goto('/admin')
  await expect(page.getByRole('heading', { level: 1, name: 'Вход в админку' })).toBeVisible()

  // Login (§6.1): пароль из seed-переменной окружения, не из фронтенда (§22).
  await page.getByLabel('Логин').fill('admin')
  await page.getByLabel('Пароль').fill(ADMIN_PASSWORD)
  await page.getByRole('button', { name: 'Войти' }).click()

  // Dashboard (§6.4) — карточки статистики.
  await expect(page.getByRole('heading', { level: 1, name: 'Dashboard' })).toBeVisible()
  await expect(page.getByText('Новые заказы')).toBeVisible()

  // Список заказов (§6.12): найти наш заказ по номеру.
  await page.getByRole('navigation', { name: 'Разделы админки' }).getByRole('link', { name: 'Заказы' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Заказы' })).toBeVisible()
  await page.getByPlaceholder('Номер, имя, телефон, email').fill(orderNumber)
  await page.getByRole('button', { name: 'Найти' }).click()
  const row = page.locator('tbody tr', { hasText: orderNumber })
  await expect(row).toHaveCount(1)
  await expect(row).toContainText('Новый')

  // Карточка заказа (§6.13) и смена статуса new → confirmed (§6.14, §7).
  await row.getByRole('link', { name: orderNumber }).click()
  await expect(page.getByRole('heading', { level: 1, name: `Заказ ${orderNumber}` })).toBeVisible()
  await page.getByRole('button', { name: '→ Подтверждён' }).click()
  await expect(page.getByText('Статус: Подтверждён')).toBeVisible()

  // Статус в БД + только один заказ с этим номером.
  const result = await client.query(
    `SELECT status, updated_at > created_at AS touched FROM orders WHERE order_number = $1`,
    [orderNumber],
  )
  expect(result.rowCount).toBe(1)
  expect(result.rows[0].status).toBe('confirmed')
  expect(result.rows[0].touched).toBe(true)

  // Logout (§6.2) → снова login.
  await page.getByRole('button', { name: 'Выйти' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Вход в админку' })).toBeVisible()

  await client.end()
})

// TASK-140: регресс «вечного Загрузка…» на products/new + создание товара (§6.6).
test('admin: создание товара из админки → список + публичный каталог', async ({ page, request }) => {
  await page.goto('/admin/products')
  await expect(page.getByRole('heading', { level: 1, name: 'Вход в админку' })).toBeVisible()
  await page.getByLabel('Логин').fill('admin')
  await page.getByLabel('Пароль').fill(ADMIN_PASSWORD)
  await page.getByRole('button', { name: 'Войти' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Dashboard' })).toBeVisible()

  await page.getByRole('navigation', { name: 'Разделы админки' }).getByRole('link', { name: 'Товары' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Товары' })).toBeVisible()

  // products/new без :id должен открыть форму создания, а не «Загрузка…» навсегда.
  await page.getByRole('link', { name: 'Создать товар' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Новый товар' })).toBeVisible()
  await expect(page.getByText('Загрузка…')).toHaveCount(0)

  const name = `E2E товар ${Date.now()}`
  await page.getByLabel('Название *').fill(name)
  await page.getByLabel('Размер (size_mm) *').fill('50x50x50')
  await page.getByLabel('Штук на м² *').fill('400')
  await page.getByLabel('Вес на м², кг *').fill('50')
  await page.getByLabel('Цена за м² без НДС, BYN *').fill('99,90')
  // D-039: живой расчёт цены с НДС по ставке из настроек (seed 10 %): 99,90 → 109,89.
  await expect(page.getByLabel('Цена с НДС (10 %)')).toHaveValue('109,89 BYN')
  await page.getByRole('button', { name: 'Создать' }).click()

  // Создание → карточка нового товара.
  const heading = page.getByRole('heading', { level: 1, name: /^Товар #\d+$/ })
  await expect(heading).toBeVisible()
  const productId = Number((await heading.innerText()).replace(/\D/g, ''))

  // Товар виден в списке админки (§6.5) и в публичном каталоге (§5.1).
  await page.getByRole('link', { name: '← К списку' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Товары' })).toBeVisible()
  await expect(page.locator('tbody tr', { hasText: name })).toHaveCount(1)

  const catalog = await request.get('/api/products')
  expect(catalog.ok()).toBeTruthy()
  const catalogBody = (await catalog.json()) as {
    items: Array<{ id: number; name: string; price_byn_minor: number; price_byn_vat_minor: number }>
  }
  const created = catalogBody.items.find((item) => item.id === productId && item.name === name)
  expect(created).toBeTruthy()
  // Цена покупателя — вычисленная с НДС (99,90 + 10 % = 109,89), не вводимая в админке.
  expect(created?.price_byn_minor).toBe(9990)
  expect(created?.price_byn_vat_minor).toBe(10989)

  // Уборка: удаляем тестовый товар через UI (в заказах он не участвует) и проверяем список.
  page.on('dialog', (dialog) => void dialog.accept())
  await page.getByRole('link', { name } ).click()
  await expect(page.getByRole('heading', { level: 1, name: `Товар #${productId}` })).toBeVisible()
  await page.getByRole('button', { name: 'Удалить товар' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Товары' })).toBeVisible()
  await page.getByPlaceholder('Название или размер').fill(name)
  await page.getByRole('button', { name: 'Найти' }).click()
  await expect(page.getByText('Товары не найдены.')).toBeVisible()
})
// TASK-181/D-040: отмена заказа → возврат на прежнюю стадию (§6.14.1); completed вернуть нельзя.
test('admin: отмена заказа → «Вернуть заказ» → прежняя стадия (D-040)', async ({ page, request }) => {
  const client = new pg.Client({ connectionString: DB })
  await client.connect()

  const orderNumber = await createOrderViaApi(request)

  await page.goto('/admin/orders')
  await expect(page.getByRole('heading', { level: 1, name: 'Вход в админку' })).toBeVisible()
  await page.getByLabel('Логин').fill('admin')
  await page.getByLabel('Пароль').fill(ADMIN_PASSWORD)
  await page.getByRole('button', { name: 'Войти' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Dashboard' })).toBeVisible()
  await page.getByRole('navigation', { name: 'Разделы админки' }).getByRole('link', { name: 'Заказы' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Заказы' })).toBeVisible()

  await page.getByPlaceholder('Номер, имя, телефон, email').fill(orderNumber)
  await page.getByRole('button', { name: 'Найти' }).click()
  const row = page.locator('tbody tr', { hasText: orderNumber })
  await expect(row).toHaveCount(1)
  await row.getByRole('link', { name: orderNumber }).click()

  // new → cancelled: прежняя стадия запоминается в БД (cancelled_from='new').
  await page.getByRole('button', { name: '→ Отменён' }).click()
  await expect(page.getByText('Статус: Отменён')).toBeVisible()
  const cancelled = await client.query(
    `SELECT status, cancelled_from FROM orders WHERE order_number = $1`,
    [orderNumber],
  )
  expect(cancelled.rows[0].status).toBe('cancelled')
  expect(cancelled.rows[0].cancelled_from).toBe('new')

  // Кнопка возврата в пределах окна 30 дней → new, cancelled_from очищен.
  await page.getByRole('button', { name: 'Вернуть заказ' }).click()
  await expect(page.getByText('Статус: Новый')).toBeVisible()
  await expect(page.getByText('Заказ возвращён в статус «Новый»')).toBeVisible()
  const restored = await client.query(
    `SELECT status, cancelled_from FROM orders WHERE order_number = $1`,
    [orderNumber],
  )
  expect(restored.rows[0].status).toBe('new')
  expect(restored.rows[0].cancelled_from).toBeNull()

  await client.end()
})

// TASK-181/D-040: completed терминален — кнопки «Вернуть заказ» нет.
test('admin: completed вернуть нельзя (кнопки нет)', async ({ page, request }) => {
  const orderNumber = await createOrderViaApi(request)

  await page.goto('/admin/orders')
  await expect(page.getByRole('heading', { level: 1, name: 'Вход в админку' })).toBeVisible()
  await page.getByLabel('Логин').fill('admin')
  await page.getByLabel('Пароль').fill(ADMIN_PASSWORD)
  await page.getByRole('button', { name: 'Войти' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Dashboard' })).toBeVisible()
  await page.getByRole('navigation', { name: 'Разделы админки' }).getByRole('link', { name: 'Заказы' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Заказы' })).toBeVisible()

  await page.getByPlaceholder('Номер, имя, телефон, email').fill(orderNumber)
  await page.getByRole('button', { name: 'Найти' }).click()
  const row = page.locator('tbody tr', { hasText: orderNumber })
  await expect(row).toHaveCount(1)
  await row.getByRole('link', { name: orderNumber }).click()

  await page.getByRole('button', { name: '→ Подтверждён' }).click()
  await expect(page.getByText('Статус: Подтверждён')).toBeVisible()
  await page.getByRole('button', { name: '→ В работе' }).click()
  await expect(page.getByText('Статус: В работе')).toBeVisible()
  await page.getByRole('button', { name: '→ Выполнен' }).click()
  await expect(page.getByText('Статус: Выполнен')).toBeVisible()

  await expect(page.getByRole('button', { name: 'Вернуть заказ' })).toHaveCount(0)
})
