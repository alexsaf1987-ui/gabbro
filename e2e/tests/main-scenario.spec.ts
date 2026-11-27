// Главный сценарий §39 (публичная часть, D-015; D-042 — расчёт доставки в корзине):
//   каталог → товар → площадь → корзина (кол-во/вес) → способ получения + адрес → маршрут
//   → стоимость → оформить заказ (checkout без карты) → номер заказа → заказ и позиции в БД.
// Второй тест: внешний API с ошибкой не даёт «ложную» цену и заказ не создаётся (§40).
import { expect, test } from '@playwright/test'
import pg from 'pg'

const DB = 'postgres://gabbro:gabbro@localhost:5433/gabbro?sslmode=disable'

const AREA = '12,5'

async function countOrders(client: pg.Client): Promise<number> {
  const { rows } = await client.query('SELECT count(*)::int AS n FROM orders')
  return rows[0].n
}

async function addFirstProductToCart(page: import('@playwright/test').Page): Promise<void> {
  await page.goto('/')
  await page
    .getByRole('navigation', { name: 'Основная навигация' })
    .getByRole('link', { name: 'Каталог', exact: true })
    .click()
  await expect(page.getByRole('heading', { level: 1, name: 'Каталог плитки' })).toBeVisible()

  const firstCard = page.locator('.product-card').first()
  // D-039: цена покупателя — с НДС, с пометкой; цена без НДС не выводится.
  await expect(firstCard.getByText('Цена за 1 м² с НДС')).toBeVisible()
  await expect(firstCard).toContainText('2 420,00 BYN')
  await firstCard.locator('input[inputmode="decimal"]').fill(AREA)
  // D-046: штуки — справочно (≈), м² — единица продажи.
  await expect(firstCard).toContainText('≈121 шт')
  await expect(firstCard).toContainText('1 513 шт')
  await expect(firstCard).toContainText('1 537,5 кг')
  await firstCard.getByRole('button', { name: 'Добавить в корзину' }).click()
  await expect(firstCard.getByRole('status')).toContainText('Добавлено')
}

async function openCart(page: import('@playwright/test').Page): Promise<void> {
  await page
    .getByRole('navigation', { name: 'Основная навигация' })
    .getByRole('link', { name: /Корзина/ })
    .click()
  await expect(page.getByRole('heading', { level: 1, name: 'Корзина' })).toBeVisible()
  // D-046: степпера штук нет, количество — справочно от площади.
  await expect(page.getByRole('button', { name: 'Увеличить количество' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Уменьшить количество' })).toHaveCount(0)
  await expect(page.locator('.cart-line')).toContainText('≈121 шт/м²')
  await expect(page.locator('.cart-line')).toContainText('1 513 шт')
  await expect(page.locator('.cart-line')).toContainText('1 537,5 кг')
}

/** D-042: расчёт доставки — в корзине. Возвращает выбранный адрес (для проверок переноса в checkout). */
async function openCartWithDestination(
  page: import('@playwright/test').Page,
  query: string,
  candidate: RegExp,
): Promise<string> {
  await openCart(page)
  await expect(page.locator('.delivery-map')).toBeVisible()

  // TASK-151: ввод адреса не шлёт запросов, «Найти» — ровно один.
  let geocodeRequests = 0
  page.on('request', (request) => {
    if (request.url().includes('/api/delivery/geocode')) geocodeRequests += 1
  })
  const addressInput = page.getByLabel(/^Адрес доставки$/)
  await addressInput.pressSequentially(query, { delay: 15 })
  await expect.poll(() => geocodeRequests, { timeout: 2000 }).toBe(0)
  await page.getByRole('button', { name: 'Найти' }).click()
  await expect.poll(() => geocodeRequests).toBe(1)

  const option = page.getByRole('option', { name: candidate })
  const selectedAddress = (await option.innerText()).trim()
  await option.click()
  await expect(page.getByText(/54\.22790, 28\.50500|51\.27630, 30\.22190/)).toBeVisible()
  return selectedAddress
}

test.describe('Главный сценарий §39 (этап 6, публичная часть; расчёт в корзине — D-042)', () => {
  test('каталог → корзина (расчёт) → checkout без карты → заказ с номером → запись в БД', async ({ page }) => {
    const client = new pg.Client({ connectionString: DB })
    await client.connect()

    await addFirstProductToCart(page)
    const selectedAddress = await openCartWithDestination(page, 'Борисов', /г\. Борисов/)

    // Серверная стоимость доставки (§13.4: суммы только с сервера, D-004) — в корзине.
    await page.getByRole('button', { name: 'Рассчитать доставку' }).click()
    await expect(page.getByText('До 5 т').first()).toBeVisible()
    await expect(page.getByText('10,42 км').first()).toBeVisible()
    await expect(page.getByText('30 365,63 BYN').first()).toBeVisible()

    // После расчёта оформление разблокировано → checkout.
    const checkoutButton = page.getByRole('button', { name: 'Оформить заказ' })
    await expect(checkoutButton).toBeEnabled()
    await checkoutButton.click()
    await expect(page.getByRole('heading', { level: 1, name: 'Оформление заказа' })).toBeVisible()

    // D-042: на checkout карты и кнопки расчёта нет; сводка и адрес перенесены из корзины.
    await expect(page.locator('.delivery-map')).toHaveCount(0)
    await expect(page.getByRole('button', { name: 'Рассчитать доставку' })).toHaveCount(0)
    await expect(page.locator('.checkout-delivery')).toContainText(selectedAddress)
    await expect(page.getByLabel('Адрес доставки *')).toHaveValue(selectedAddress)

    // Контактные данные → POST /api/orders → номер заказа (§16, §18).
    await page.getByLabel(/^Имя/).fill('Иван Петров')
    await page.getByLabel(/^Телефон/).fill('+375 (29) 123-45-67')
    await page.getByLabel(/^Email/).fill('ivan@example.com')
    await page.getByLabel(/^Комментарий/).fill('Позвонить за час')
    await page.getByRole('button', { name: 'Оформить заказ' }).click()

    await expect(page.getByRole('heading', { level: 2, name: 'Заказ оформлен' })).toBeVisible()
    const numberText = await page.locator('.checkout-success__number').innerText()
    const orderNumber = numberText.match(/GBR-\d{8}-[A-Z0-9]{6}/)?.[0]
    expect(orderNumber).toBeTruthy()

    // Заказ и позиции в БД: статус new, суммы, снапшот (кол-во/вес §39).
    const order = await client.query(
      `SELECT order_number, status, address, products_total_minor::int AS products_total_minor,
              delivery_total_minor::int AS delivery_total_minor, total_minor::int AS total_minor,
              distance_km::float8 AS distance_km, total_weight_kg::float8 AS total_weight_kg
       FROM orders WHERE order_number = $1`,
      [orderNumber],
    )
    expect(order.rowCount).toBe(1)
    expect(order.rows[0].status).toBe('new')
    expect(order.rows[0].address).toBe(selectedAddress)
    expect(order.rows[0].products_total_minor).toBe(3025000)
    expect(order.rows[0].delivery_total_minor).toBe(11563)
    expect(order.rows[0].total_minor).toBe(3036563)
    expect(order.rows[0].distance_km).toBe(10.42)
    expect(order.rows[0].total_weight_kg).toBe(1537.5)

    const items = await client.query(
      `SELECT oi.area_m2::float8 AS area_m2, oi.quantity::int AS quantity, oi.weight_kg::float8 AS weight_kg,
              oi.unit_price_minor::int AS unit_price_minor, oi.line_total_minor::int AS line_total_minor
       FROM order_items oi JOIN orders o ON o.id = oi.order_id
       WHERE o.order_number = $1`,
      [orderNumber],
    )
    expect(items.rowCount).toBe(1)
    expect(items.rows[0].quantity).toBe(1513)
    expect(items.rows[0].weight_kg).toBe(1537.5)
    expect(items.rows[0].unit_price_minor).toBe(242000)
    expect(items.rows[0].line_total_minor).toBe(3025000)

    // Корзина очищена после успешного заказа (§18): бейдж в шапке исчез.
    await expect(page.locator('.site-nav__badge')).toHaveCount(0)

    await client.end()
  })

  test('TASK-160/161: клик по карте в корзине → адрес, расчёт → линия маршрута на карте', async ({ page }) => {
    await addFirstProductToCart(page)
    await openCart(page)

    const map = page.locator('.delivery-map')
    await map.waitFor({ timeout: 15000 })
    await map.click({ position: { x: 220, y: 120 } })

    // Адрес подставляется обратным геокодингом (заглушка отдаёт адрес точки клика).
    await expect(page.getByLabel(/^Адрес доставки$/)).toHaveValue(/Тестовая точка/, { timeout: 15000 })
    await expect(page.locator('.delivery-destination')).toContainText(/\d+\.\d+, \d+\.\d+/)

    // TASK-161 (D-035): расчёт → геометрия в ответе §5.4 → линия склад → точка Б на карте.
    // До расчёта линии нет.
    await expect(page.locator('.delivery-map__route')).toHaveCount(0)
    await page.getByRole('button', { name: 'Рассчитать доставку' }).click()
    await expect(page.getByText('10,42 км').first()).toBeVisible()

    const route = page.locator('.delivery-map__route')
    await expect(route).toHaveCount(1)
    const path = await route.getAttribute('d')
    // Кривая маршрута: минимум одна команда рисования линии — значит это не точка.
    expect(path).toMatch(/L/)
  })

  test('ошибка внешнего API: сообщение без цены, заказ не создаётся (§40)', async ({ page }) => {
    const client = new pg.Client({ connectionString: DB })
    await client.connect()
    const ordersBefore = await countOrders(client)

    await addFirstProductToCart(page)
    // Точка вне зоны «успеха» заглушки OSRM (lat < 53) → 500 → backend 502 без цены (§15).
    await openCartWithDestination(page, 'Чернобыль', /Чернобыль/)
    await page.getByRole('button', { name: 'Рассчитать доставку' }).click()

    const alert = page.locator('.delivery__error, .delivery__message').first()
    await expect(alert).toContainText('временно недоступен')
    await expect(alert).not.toContainText('BYN')
    await expect(page.getByText('30 365,63 BYN')).toHaveCount(0)
    // Без расчёта checkout недоступен — заказ создать нельзя.
    await expect(page.getByRole('button', { name: 'Оформить заказ' })).toBeDisabled()

    const ordersAfter = await countOrders(client)
    expect(ordersAfter).toBe(ordersBefore)
    await client.end()
  })

  test('самовывоз (D-030/D-042): выбор в корзине → checkout без расчёта → delivery_method=pickup', async ({ page }) => {
    const client = new pg.Client({ connectionString: DB })
    await client.connect()

    await addFirstProductToCart(page)
    await openCart(page)

    // Способ получения — в корзине; карта/расчёт не требуются: показывается адрес склада (D-030).
    await page.getByRole('radio', { name: 'Самовывоз со склада' }).check()
    await expect(page.getByRole('heading', { name: 'Забрать со склада' })).toBeVisible()
    await expect(page.getByText('Адрес склада:')).toBeVisible()
    await expect(page.getByRole('button', { name: 'Рассчитать доставку' })).toHaveCount(0)
    await expect(page.getByRole('button', { name: 'Оформить заказ' })).toBeEnabled()
    await page.getByRole('button', { name: 'Оформить заказ' }).click()

    await expect(page.getByRole('heading', { level: 1, name: 'Оформление заказа' })).toBeVisible()
    await expect(page.locator('.delivery-map')).toHaveCount(0)
    await expect(page.getByRole('button', { name: 'Рассчитать доставку' })).toHaveCount(0)
    await expect(page.getByRole('heading', { name: 'Забрать со склада' })).toBeVisible()

    await page.getByLabel(/^Имя/).fill('Пётр Самовывозов')
    await page.getByLabel(/^Телефон/).fill('+375 (29) 111-22-33')
    await page.getByLabel(/^Email/).fill('pickup@example.com')
    await page.getByRole('button', { name: 'Оформить заказ' }).click()

    await expect(page.getByRole('heading', { level: 2, name: 'Заказ оформлен' })).toBeVisible()
    await expect(page.getByText(/самовывоз со склада/)).toBeVisible()
    const numberText = await page.locator('.checkout-success__number').innerText()
    const orderNumber = numberText.match(/GBR-\d{8}-[A-Z0-9]{6}/)?.[0]
    expect(orderNumber).toBeTruthy()

    const order = await client.query(
      `SELECT delivery_method, delivery_total_minor::int AS delivery_total_minor,
              distance_km::float8 AS distance_km, address,
              products_total_minor::int AS products_total_minor, total_minor::int AS total_minor
       FROM orders WHERE order_number = $1`,
      [orderNumber],
    )
    expect(order.rowCount).toBe(1)
    expect(order.rows[0].delivery_method).toBe('pickup')
    expect(order.rows[0].delivery_total_minor).toBe(0)
    expect(order.rows[0].distance_km).toBe(0)
    expect(order.rows[0].address).toMatch(/^Самовывоз: /)
    expect(order.rows[0].total_minor).toBe(order.rows[0].products_total_minor)

    await client.end()
  })
})
