// E2E этапа 9 — публичные страницы + SEO + форма обратной связи (TASK-090…093):
//   /about и /contacts доступны из навигации §31; форма → запись в contact_messages (БД);
//   404 на неизвестном маршруте; SEO-базис: robots.txt/sitemap.xml отдаются, title
//   страниц уникален; контакты страницы приходят из /api/settings/public.
// Внешние API — локальные заглушки (e2e/scripts/external-stubs.mjs, D-015).
import { expect, test } from '@playwright/test'
import pg from 'pg'

const DB = 'postgres://gabbro:gabbro@localhost:5433/gabbro?sslmode=disable'

test('этап 9: навигация §31 → /about и /contacts, форма → запись в БД', async ({ page }) => {
  const client = new pg.Client({ connectionString: DB })
  await client.connect()
  await client.query('TRUNCATE contact_messages RESTART IDENTITY CASCADE')

  await page.goto('/')

  // Навигация §31: ссылки «О нас» и «Контакты» доступны из шапки.
  const nav = page.getByRole('navigation', { name: 'Основная навигация' })

  await nav.getByRole('link', { name: 'О нас' }).click()
  await expect(page).toHaveURL(/\/about$/)
  await expect(page.getByRole('heading', { level: 1, name: 'О нас' })).toBeVisible()
  await expect(page.getByText(/Водопоглощение/)).toBeVisible()

  // Контакты: телефон из /api/settings/public (§5.9) или seed-заглушка.
  await nav.getByRole('link', { name: 'Контакты' }).click()
  await expect(page).toHaveURL(/\/contacts$/)
  await expect(page.getByRole('heading', { level: 1, name: 'Контакты' })).toBeVisible()
  await expect(page.getByText(/\+375/).first()).toBeVisible()

  // Форма обратной связи (§5.8): валидные поля → успех.
  await page.getByLabel('Имя *').fill('Покупатель E2E')
  await page.getByLabel('Телефон *').fill('+375 29 777-66-55')
  await page.getByLabel('Email').fill('e2e@example.by')
  await page.getByLabel('Сообщение *').fill('Хочу узнать сроки доставки плитки 80×80. Спасибо!')
  await page.getByRole('button', { name: 'Отправить' }).click()
  await expect(page.getByText(/Ваше сообщение отправлено/)).toBeVisible()

  // Запись в БД (DATABASE.md §2.11), телефон нормализован (§9).
  const { rows } = await client.query(
    `SELECT name, phone, email, message FROM contact_messages WHERE name = 'Покупатель E2E'`,
  )
  expect(rows).toHaveLength(1)
  expect(rows[0].phone).toBe('+375297776655')
  expect(rows[0].email).toBe('e2e@example.by')
  expect(rows[0].message).toContain('80×80')

  await client.end()
})

test('этап 15/TASK-141+143: настройки админки → шапка, подвал и /contacts показывают одни значения', async ({ page, request }) => {
  const before = await request.get('/api/settings/public')
  expect(before.ok()).toBeTruthy()
  const original = (await before.json()) as {
    company_name: string
    contact_phone: string
    contact_email: string
    contact_address: string
    messengers: Array<{ type: string; url: string }>
  }

  // Логин в админку (cookie admin_session) → PATCH настроек (§6.23).
  await page.goto('/admin/login')
  await page.getByLabel('Логин').fill('admin')
  await page.getByLabel('Пароль').fill('e2e-password-123')
  await page.getByRole('button', { name: 'Войти' }).click()
  await expect(page.getByRole('heading', { level: 1, name: 'Dashboard' })).toBeVisible()

  const suffix = Date.now().toString().slice(-5)
  const company = `E2E Мастер ${suffix}`
  const phone = `+375 (29) 777-${suffix}`
  const origin = { Origin: 'http://localhost:5173' }
  const patch = await page.request.patch('/api/admin/settings', {
    data: {
      company_name: company,
      contact_phone: phone,
      messengers: [
        { type: 'telegram', url: 'https://t.me/e2e-check' },
        { type: 'whatsapp', url: 'https://wa.me/375297776655' },
      ],
    },
    headers: origin,
  })
  expect(patch.ok()).toBeTruthy()

  try {
    // Подвал на главной: название компании и телефон — из настроек, а не seed-заглушки.
    await page.goto('/')
    const footer = page.locator('.site-footer')
    await expect(footer.getByText(company)).toBeVisible()
    await expect(footer.getByRole('link', { name: phone })).toBeVisible()

    // TASK-143: шапка — те же значения (название компании + телефон).
    const header = page.locator('.site-header')
    await expect(header.getByRole('link', { name: company })).toBeVisible()
    await expect(header.getByRole('button', { name: phone })).toBeVisible()

    // Симметрия (TASK-141): три равные колонки, верх совпадает.
    const boxes = await footer
      .locator('.site-footer__brand, .site-footer__contacts, .site-footer__nav')
      .evaluateAll((els) =>
        els.map((el) => {
          const rect = el.getBoundingClientRect()
          return { top: Math.round(rect.top), width: Math.round(rect.width) }
        }),
      )
    expect(boxes).toHaveLength(3)
    expect(new Set(boxes.map((box) => box.top)).size).toBe(1)
    const widths = boxes.map((box) => box.width)
    expect(Math.max(...widths) - Math.min(...widths)).toBeLessThanOrEqual(2)

    // /contacts показывает те же значения (§5.9).
    await page.goto('/contacts')
    await expect(page.getByRole('heading', { level: 1, name: 'Контакты' })).toBeVisible()
    await expect(
      page.getByRole('region', { name: 'Контактная информация' }).getByRole('link', { name: phone }),
    ).toBeVisible()

    // D-055: мессенджеры — контрактная форма {type,url}: подпись из type + рабочая ссылка без пустой строки.
    const info = page.getByRole('region', { name: 'Контактная информация' })
    await expect(info.getByText(/Telegram:/)).toBeVisible()
    await expect(info.getByRole('link', { name: 'https://t.me/e2e-check' })).toHaveAttribute(
      'href',
      'https://t.me/e2e-check',
    )
    await expect(info.getByText(/WhatsApp:/)).toBeVisible()
    await expect(info.getByRole('link', { name: 'https://wa.me/375297776655' })).toHaveAttribute(
      'href',
      'https://wa.me/375297776655',
    )
  } finally {
    const restore = await page.request.patch('/api/admin/settings', {
      data: {
        company_name: original.company_name,
        contact_phone: original.contact_phone,
        messengers: original.messengers,
      },
      headers: origin,
    })
    expect(restore.ok()).toBeTruthy()
  }
})

test('этап 20/D-041, D-042: /delivery — информационная страница, CTA ведёт в корзину', async ({ page }) => {
  await page.goto('/')
  const nav = page.getByRole('navigation', { name: 'Основная навигация' })
  await nav.getByRole('link', { name: 'Доставка' }).click()
  await expect(page).toHaveURL(/\/delivery$/)
  await expect(page.getByRole('heading', { level: 1, name: 'Доставка' })).toBeVisible()

  // Информационные блоки: собственный транспорт, классы §14, зависимость стоимости, самовывоз D-030.
  await expect(page.getByText(/доставка собственным транспортом/)).toBeVisible()
  await expect(page.getByRole('heading', { name: 'От чего зависит стоимость' })).toBeVisible()
  await expect(page.getByText(/объёма и веса заказа/)).toBeVisible()
  await expect(page.getByText('До 1,5 т', { exact: true })).toBeVisible()
  await expect(page.getByText('До 5 т', { exact: true })).toBeVisible()
  await expect(page.getByText('До 20 т', { exact: true })).toBeVisible()
  await expect(page.getByText(/при оформлении заказа/)).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Самовывоз со склада' })).toBeVisible()

  // Контакты и адрес склада — из GET /api/settings/public (§5.9).
  const response = await page.request.get('/api/settings/public')
  expect(response.ok()).toBeTruthy()
  const settings = (await response.json()) as {
    contact_phone: string
    contact_address: string
    warehouse: { address: string }
  }
  const contacts = page.getByRole('region', { name: 'Контакты' })
  await expect(contacts.getByRole('link', { name: settings.contact_phone })).toBeVisible()
  await expect(contacts.getByText(settings.contact_address).first()).toBeVisible()
  await expect(contacts.getByText(settings.warehouse.address).first()).toBeVisible()

  // Ни карты, ни калькулятора, ни блока «Состав заказа».
  await expect(page.locator('.delivery-map')).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Рассчитать доставку' })).toHaveCount(0)
  await expect(page.getByRole('heading', { name: 'Состав заказа' })).toHaveCount(0)

  // CTA: каталог и оформление заказа (ведёт в корзину — там расчёт, D-042).
  await expect(page.getByRole('link', { name: 'Перейти в каталог' })).toHaveAttribute('href', '/catalog')
  await expect(page.getByRole('link', { name: 'Оформить заказ' })).toHaveAttribute('href', '/cart')

  // Адаптив §29: на мобильной ширине нет горизонтального скролла.
  await page.setViewportSize({ width: 390, height: 844 })
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
  expect(overflow).toBeLessThanOrEqual(1)
})

test('этап 24/D-045: полоса фиксированной высоты на 7 страницах, lead — первым абзацем контента', async ({ page }) => {
  const pages: Array<[string, string]> = [
    ['/catalog', 'Каталог плитки'],
    ['/delivery', 'Доставка'],
    ['/reviews', 'Отзывы'],
    ['/about', 'О нас'],
    ['/contacts', 'Контакты'],
    ['/cart', 'Корзина'],
    ['/checkout', 'Оформление заказа'],
  ]

  for (const viewport of [
    { width: 1280, height: 900 },
    { width: 390, height: 844 },
  ]) {
    await page.setViewportSize(viewport)
    const heights: number[] = []

    for (const [path, title] of pages) {
      await page.goto(path)
      const hero = page.locator('.page-hero')
      const heading = hero.getByRole('heading', { level: 1, name: title })
      await expect(hero).toBeVisible()
      await expect(heading).toBeVisible()

      // D-045: в полосе только чип и заголовок (одной строкой) — lead отсутствует.
      await expect(hero.locator('.page-hero__lead')).toHaveCount(0)
      await expect(hero.locator('h1')).toHaveCount(1)

      const heroBox = await hero.boundingBox()
      const titleBox = await heading.boundingBox()
      expect(heroBox).not.toBeNull()
      expect(titleBox).not.toBeNull()
      // Заголовок — одна строка (высота строки заметно меньше высоты полосы).
      expect(titleBox!.height).toBeLessThan(heroBox!.height / 2)
      // Полоса фиксированной высоты ~120px (коридор 116–124).
      expect(heroBox!.height).toBeGreaterThanOrEqual(116)
      expect(heroBox!.height).toBeLessThanOrEqual(124)
      heights.push(heroBox!.height)

      // Lead — первым абзацем контента, ниже полосы.
      const lead = page.locator('.page-lead').first()
      await expect(lead).toBeVisible()
      const leadBox = await lead.boundingBox()
      expect(leadBox).not.toBeNull()
      expect(leadBox!.y).toBeGreaterThanOrEqual(heroBox!.y + heroBox!.height - 1)
    }

    // Полоса не «скачет»: одинаковая высота на всех 7 страницах (расхождение ≤1px).
    expect(Math.max(...heights) - Math.min(...heights)).toBeLessThanOrEqual(1)
  }

  // Главная не менялась: остаётся большой каменный hero без класса .page-hero.
  await page.goto('/')
  await expect(page.locator('.hero')).toBeVisible()
  await expect(page.locator('.page-hero')).toHaveCount(0)
})

test('этап 9: 404 на неизвестном маршруте (§6.8) + SEO-базис (§28)', async ({ page }) => {
  // 404-страница: заголовок и действия.
  await page.goto('/nope-404')
  await expect(page.getByRole('heading', { level: 1, name: 'Страница не найдена' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'В каталог' })).toBeVisible()

  // SEO: уникальный title у страницы каталога (§28).
  await page.goto('/catalog')
  await expect(page).toHaveTitle(/Каталог плитки/)

  // robots.txt и sitemap.xml доступны через Vite (скопированы из public/).
  const robots = await page.request.get('/robots.txt')
  expect(robots.ok()).toBeTruthy()
  expect(await robots.text()).toContain('User-agent: *')
  const sitemap = await page.request.get('/sitemap.xml')
  expect(sitemap.ok()).toBeTruthy()
  expect(await sitemap.text()).toContain('<loc>')
})
test('TASK-240/D-047: реальные фото вместо SVG-заглушек (главная + каталог)', async ({ page, request }) => {
  // Главная: блок «Фактура и применение» — 3 реальных JPEG, SVG-заглушек нет.
  await page.goto('/')
  const gallery = page.locator('.gallery__item img')
  await expect(gallery).toHaveCount(3)
  const gallerySrcs = await gallery.evaluateAll((els) =>
    els.map((el) => (el as HTMLImageElement).getAttribute('src')),
  )
  for (const src of gallerySrcs) {
    expect(src).toMatch(/^\/images\/gabbro-.+\.jpg$/)
    const res = await request.get(src!)
    expect(res.ok()).toBeTruthy()
    expect(res.headers()['content-type']).toContain('image/jpeg')
  }
  await expect(page.locator('.gallery img[src$=".svg"]')).toHaveCount(0)

  // Каталог: карточки показывают фото-заглушку по типоразмеру, а не общий SVG.
  await page.goto('/catalog')
  const cards = page.locator('.product-card__image')
  await expect(cards).toHaveCount(4)
  const cardSrcs = await cards.evaluateAll((els) =>
    els.map((el) => (el as HTMLImageElement).getAttribute('src')),
  )
  for (const src of cardSrcs) {
    expect(src).toMatch(/^\/images\/gabbro-.+\.jpg$/)
    const res = await request.get(src!)
    expect(res.ok()).toBeTruthy()
  }
})
