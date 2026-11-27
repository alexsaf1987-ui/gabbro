// E2E этапа 8 — отзывы (§19–20): публичная отправка → pending (на сайте НЕ виден,
// только approved) → admin approve → отзыв появляется на сайте; вредный файл
// отклоняется сервером (415, §20/§32).
import { expect, test } from '@playwright/test'
import pg from 'pg'

const DB = 'postgres://gabbro:gabbro@localhost:5433/gabbro?sslmode=disable'
const ADMIN_PASSWORD = 'e2e-password-123'

// Минимальная валидная PNG-сигнатура (для DetectContentType в filestore).
const PNG_HEADER = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52])

const REVIEW_TEXT = 'Отличная плитка габбро-диабаз, доставили быстро, укладка лёгкая!'
const REVIEW_NAME = 'Елена Мартынова'
const REVIEW_PHONE = '+375291112233'

test.describe('Отзывы: премодерация и защита загрузок (этап 8)', () => {
  test('отправить → pending не публикуется → approve → виден на сайте → статус в БД', async ({ page, request }) => {
    const client = new pg.Client({ connectionString: DB })
    await client.connect()
    // Чистое состояние: отзыв с этим именем не должен существовать в БД до теста
    // (E2E-прогоны идемпотентны для любого порядка/повторов).
    await client.query('DELETE FROM reviews WHERE name = $1', [REVIEW_NAME])

    // 1. Публичная форма: отзыв с фото.
    await page.goto('/reviews')
    await expect(page.getByRole('heading', { level: 1, name: 'Отзывы' })).toBeVisible()

    await page.getByLabel('Имя *').fill(REVIEW_NAME)
    await page.getByLabel('Телефон *').fill(REVIEW_PHONE)
    await page.getByLabel('Текст отзыва *').fill(REVIEW_TEXT)
    await page.setInputFiles('#review-photos', { name: 'photo.png', mimeType: 'image/png', buffer: PNG_HEADER })
    await page.getByRole('button', { name: 'Отправить отзыв' }).click()

    await expect(page.getByText(/Отзыв отправлен на модерацию/)).toBeVisible()

    // TASK-142: после успеха форма полностью чистая, включая вложения (нативный input[type=file]).
    await expect(page.getByLabel('Имя *')).toHaveValue('')
    await expect(page.getByLabel('Текст отзыва *')).toHaveValue('')
    await expect(page.locator('#review-photos')).toHaveJSProperty('value', '')
    await expect(page.getByText(/Выбрано файлов/)).toHaveCount(0)

    // 2. Пока pending — на сайте отзыва нет (GET /api/reviews отдаёт только approved).
    const before = await request.get('/api/reviews')
    expect(before.ok()).toBeTruthy()
    const approvedBefore = (await before.json()) as { items: Array<{ name: string }> }
    expect(approvedBefore.items.some((item) => item.name === REVIEW_NAME)).toBe(false)

    // 3. Публичный API не даёт посмотреть НЕ approved даже по id (404-формата нет — id не публикуется,
    // поэтому проверяем только факт отсутствия в списке).

    // 4. Admin: одобрить отзыв.
    await page.goto('/admin')
    await page.getByLabel('Логин').fill('admin')
    await page.getByLabel('Пароль').fill(ADMIN_PASSWORD)
    await page.getByRole('button', { name: 'Войти' }).click()
    await expect(page.getByRole('heading', { level: 1, name: 'Dashboard' })).toBeVisible()

    await page.getByRole('navigation', { name: 'Разделы админки' }).getByRole('link', { name: 'Отзывы' }).click()
    await expect(page.getByRole('heading', { level: 1, name: 'Отзывы' })).toBeVisible()
    const row = page.locator('tbody tr', { hasText: REVIEW_NAME })
    await expect(row).toHaveCount(1)
    await expect(row).toContainText('На модерации')
    await row.getByRole('button', { name: 'Одобрить' }).click()
    await expect(row).toHaveCount(0) // pending-выборка обновилась

    // 5. Статус в БД.
    const result = await client.query(
      `SELECT status, moderated_at IS NOT NULL AS moderated FROM reviews WHERE name = $1 AND phone = $2`,
      [REVIEW_NAME, REVIEW_PHONE],
    )
    expect(result.rowCount).toBe(1)
    expect(result.rows[0].status).toBe('approved')
    expect(result.rows[0].moderated).toBe(true)

    // 6. На сайте отзыв теперь виден (approved публикуется, §19).
    await page.getByRole('link', { name: 'На сайт' }).click()
    await page.getByRole('navigation', { name: 'Основная навигация' }).getByRole('link', { name: 'Отзывы' }).click()
    await expect(page.getByText(REVIEW_TEXT)).toBeVisible()
    await expect(page.getByText('Елена Мартынова')).toBeVisible()

    await client.end()
  })

  test('вредный файл отклоняется сервером: 415 и отзыв не создаётся (§20, §32)', async ({ request }) => {
    const client = new pg.Client({ connectionString: DB })
    await client.connect()

    const before = await client.query(`SELECT count(*)::int AS n FROM reviews`)
    const countBefore = before.rows[0].n

    const response = await request.post('/api/reviews', {
      multipart: {
        name: 'Злоумышленник',
        phone: '+375293334455',
        rating: '1',
        text: 'Проверка вредного файла',
        'photos[]': { name: 'evil.sh', mimeType: 'application/x-sh', buffer: Buffer.from('#!/bin/sh\nrm -rf /') },
      },
    })
    expect(response.status()).toBe(415)

    const after = await client.query(`SELECT count(*)::int AS n FROM reviews`)
    expect(after.rows[0].n).toBe(countBefore)

    // И большой файл (>5 MiB) тоже отклоняется: 413.
    const big = Buffer.alloc(5 * 1024 * 1024 + 1, 0)
    PNG_HEADER.copy(big, 0)
    const tooBig = await request.post('/api/reviews', {
      multipart: {
        name: 'Злоумышленник',
        phone: '+375293334455',
        rating: '1',
        text: 'Проверка размера файла',
        'photos[]': { name: 'huge.png', mimeType: 'image/png', buffer: big },
      },
    })
    expect(tooBig.status()).toBe(413)

    await client.end()
  })

  test('отклонённый отзыв на сайте не публикуется', async ({ page, request }) => {
    const client = new pg.Client({ connectionString: DB })
    await client.connect()

    const name = 'Отклонённый Пользователь'
    const sent = await request.post('/api/reviews', {
      multipart: {
        name,
        phone: '+375295556677',
        rating: '2',
        text: 'Отзыв, который отклонит администратор',
      },
    })
    expect(sent.ok()).toBeTruthy()

    // Admin отклоняет.
    await page.goto('/admin')
    await page.getByLabel('Логин').fill('admin')
    await page.getByLabel('Пароль').fill(ADMIN_PASSWORD)
    await page.getByRole('button', { name: 'Войти' }).click()
    await page.getByRole('navigation', { name: 'Разделы админки' }).getByRole('link', { name: 'Отзывы' }).click()
    const row = page.locator('tbody tr', { hasText: name })
    await expect(row).toHaveCount(1)
    await row.getByRole('button', { name: 'Отклонить' }).click()
    await expect(row).toHaveCount(0)

    // Публичный список не содержит отклонённого.
    const list = await request.get('/api/reviews')
    const body = (await list.json()) as { items: Array<{ name: string }> }
    expect(body.items.some((item) => item.name === name)).toBe(false)

    await client.end()
  })
})