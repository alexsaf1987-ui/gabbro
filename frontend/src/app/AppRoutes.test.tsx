import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { addItem, clearCart } from '../shared/lib/cartStore'
import { AppRoutes } from './AppRoutes'

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as unknown as Response
}

function renderAt(initialEntry: string) {
  return render(
    <MemoryRouter initialEntries={[initialEntry]}>
      <AppRoutes />
    </MemoryRouter>,
  )
}

// Публичные настройки §5.9 для /delivery (страница-контент подтягивает контакты).
const PUBLIC_SETTINGS = {
  company_name: 'Габбро-диабаз',
  contact_phone: '+375 (29) 123-45-67',
  contact_email: 'info@example.by',
  contact_address: 'г. Борисов, ул. Примерная, 1',
  messengers: [],
  warehouse: { lat: 54.2279, lon: 28.505, address: 'г. Борисов, ул. Примерная, 1' },
}

afterEach(() => {
  clearCart()
  vi.unstubAllGlobals()
  vi.unstubAllEnvs()
})

describe('Роутинг (TASK-030)', () => {
  it('«/» — главная', () => {
    renderAt('/')
    expect(screen.getByRole('heading', { level: 1, name: 'Плитка из габбро-диабаза' })).toBeInTheDocument()
  })

  it('«/catalog» — каталог (данные из API)', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ items: [] })))
    renderAt('/catalog')
    expect(screen.getByRole('heading', { level: 1, name: 'Каталог плитки' })).toBeInTheDocument()
    expect(await screen.findByText('Товары пока не добавлены.')).toBeInTheDocument()
  })

  it('неизвестный путь → 404', () => {
    renderAt('/no-such-page')
    expect(screen.getByRole('heading', { level: 1, name: 'Страница не найдена' })).toBeInTheDocument()
  })

  it('«/cart» — корзина (пустая)', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ items: [] })))
    renderAt('/cart')
    expect(screen.getByRole('heading', { level: 1, name: 'Корзина' })).toBeInTheDocument()
    expect(await screen.findByText('Корзина пуста.')).toBeInTheDocument()
  })

  it('«/checkout» — оформление заказа (пустая корзина)', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ items: [] })))
    renderAt('/checkout')
    expect(screen.getByRole('heading', { level: 1, name: 'Оформление заказа' })).toBeInTheDocument()
    expect(await screen.findByText('Корзина пуста — сначала добавьте товары.')).toBeInTheDocument()
  })

  it('«/delivery» — информационная страница «Доставка» (D-041)', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(PUBLIC_SETTINGS)))
    renderAt('/delivery')
    expect(screen.getByRole('heading', { level: 1, name: 'Доставка' })).toBeInTheDocument()
    expect(screen.getByText(/доставка собственным транспортом/)).toBeInTheDocument()
    // Телефон из настроек отображается в шапке/подвале и на странице — проверяем наличие.
    expect((await screen.findAllByText('+375 (29) 123-45-67')).length).toBeGreaterThan(0)
  })

  it('«/reviews» — отзывы (список из API + форма)', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(jsonResponse({ items: [], total: 0, page: 1, per_page: 50 })),
    )
    renderAt('/reviews')
    expect(screen.getByRole('heading', { level: 1, name: 'Отзывы' })).toBeInTheDocument()
    expect(await screen.findByText('Отзывов пока нет. Будьте первым!')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Оставить отзыв' })).toBeInTheDocument()
  })

  it('Header/Footer присутствуют на каждой странице', () => {
    renderAt('/')
    expect(screen.getAllByRole('link', { name: 'Каталог' }).length).toBeGreaterThan(0)
    expect(screen.getAllByRole('link', { name: 'Доставка' }).length).toBeGreaterThan(0)
    expect(screen.getAllByText(/г\. Борисов/).length).toBeGreaterThan(0)
  })

  it('бейдж корзины в шапке показывает число позиций (§12)', () => {
    addItem(1, 5)
    addItem(2, 10)
    renderAt('/')
    expect(screen.getByRole('link', { name: /Корзина/ })).toHaveTextContent('Корзина2')
  })

  it('демо-профиль «Москва»: баннер «тестовый сайт» на публичной странице (D-050)', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')
    renderAt('/')
    expect(screen.getByRole('note')).toHaveTextContent('Тестовый демонстрационный сайт')
  })

  it('демо-профиль «Москва»: в админке баннера нет (D-050)', async () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ error: { code: 'UNAUTHORIZED' } }, 401)))
    renderAt('/admin/login')
    expect(await screen.findByRole('heading', { level: 1, name: 'Вход в админку' })).toBeInTheDocument()
    expect(screen.queryByRole('note')).toBeNull()
  })
})