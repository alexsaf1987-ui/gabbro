import { fireEvent, render, screen, within } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { Header } from './Header'
import { addItem, clearCart } from '../lib/cartStore'
import { navItems } from '../content/nav'
import { siteContent, telHref } from '../content/site'
import type { PublicSettings } from '../../features/contact/types'

const SETTINGS: PublicSettings = {
  company_name: 'Ктан Мах',
  contact_phone: '+375 (29) 120-17-12',
  contact_email: 'info@promo.by',
  contact_address: 'г. Борисов, ул. Нравица, 1',
  messengers: [],
  warehouse: { lat: 52.2279, lon: 28.505, address: 'г. Борисов' },
}

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as unknown as Response
}

interface MatchMediaMock {
  matches: boolean
  addEventListener: ReturnType<typeof vi.fn>
  removeEventListener: ReturnType<typeof vi.fn>
}

function stubMatchMedia(matches: boolean): void {
  const mock: MatchMediaMock = {
    matches,
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
  }
  vi.stubGlobal('matchMedia', vi.fn().mockReturnValue(mock))
}

afterEach(() => {
  clearCart()
  vi.unstubAllGlobals()
})

describe('Header: мобильное меню (§29/§31)', () => {
  it('на desktop бургер недоступен, навигация видна', () => {
    stubMatchMedia(false)
    render(
      <MemoryRouter initialEntries={['/']}>
        <Header />
      </MemoryRouter>,
    )
    expect(screen.getByRole('navigation', { name: 'Основная навигация' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'О нас' })).toBeInTheDocument()
    // Бургер всегда в DOM, но на desktop скрыт CSS (display: none).
    const burger = screen.getByRole('button', { name: 'Открыть меню' })
    expect(burger).toBeInTheDocument()
  })

  it('на mobile: меню скрыто, бургер открывает/закрывает с aria-expanded', () => {
    stubMatchMedia(true)
    render(
      <MemoryRouter initialEntries={['/']}>
        <Header />
      </MemoryRouter>,
    )
    const nav = screen.getByRole('navigation', { name: 'Основная навигация' })
    expect(nav.className).not.toContain('site-nav--open')

    const burger = screen.getByRole('button', { name: 'Открыть меню' })
    expect(burger).toHaveAttribute('aria-controls', 'site-navigation')
    expect(burger).toHaveAttribute('aria-expanded', 'false')

    fireEvent.click(burger)
    expect(screen.getByRole('button', { name: 'Закрыть меню' })).toHaveAttribute('aria-expanded', 'true')
    expect(nav.className).toContain('site-nav--open')

    fireEvent.keyDown(document, { key: 'Escape' })
    expect(nav.className).not.toContain('site-nav--open')
  })

  it('выбор ссылки закрывает меню (смена маршрута)', () => {
    stubMatchMedia(true)
    render(
      <MemoryRouter initialEntries={['/']}>
        <Routes>
          <Route element={<Header />}>
            <Route index element={<p>home</p>} />
            <Route path="catalog" element={<p>catalog</p>} />
          </Route>
        </Routes>
      </MemoryRouter>,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Открыть меню' }))
    expect(screen.getByRole('navigation', { name: 'Основная навигация' }).className).toContain('site-nav--open')

    fireEvent.click(screen.getByRole('link', { name: 'Каталог' }))
    expect(screen.getByRole('navigation', { name: 'Основная навигация' }).className).not.toContain('site-nav--open')
  })

  it('бейдж корзины показывает количество позиций', () => {
    stubMatchMedia(false)
    addItem(1, 12.5)
    render(
      <MemoryRouter initialEntries={['/']}>
        <Header />
      </MemoryRouter>,
    )
    expect(screen.getByLabelText('позиций: 1')).toBeInTheDocument()
  })

  it('меню шапки: все пункты nav.ts в заданном порядке; бейдж — внутри ссылки «Корзина»', () => {
    stubMatchMedia(false)
    addItem(1, 12.5)
    addItem(2, 4)
    render(
      <MemoryRouter initialEntries={['/']}>
        <Header />
      </MemoryRouter>,
    )
    const nav = screen.getByRole('navigation', { name: 'Основная навигация' })
    const links = within(nav).getAllByRole('link')
    expect(links).toHaveLength(navItems.length)
    expect(links.map((link) => link.getAttribute('href'))).toEqual(navItems.map((item) => item.to))
    // Бейдж вложен в пункт «Корзина» (TASK-110/111): состав меню не меняется при любом состоянии корзины.
    const cartLink = within(nav).getByRole('link', { name: /Корзина/ })
    expect(within(cartLink).getByLabelText('позиций: 2')).toBeInTheDocument()
  })

  it('пустая корзина: бейджа нет, состав меню тот же', () => {
    stubMatchMedia(false)
    render(
      <MemoryRouter initialEntries={['/']}>
        <Header />
      </MemoryRouter>,
    )
    const nav = screen.getByRole('navigation', { name: 'Основная навигация' })
    expect(within(nav).getAllByRole('link')).toHaveLength(navItems.length)
    expect(screen.queryByLabelText(/^позиций:/)).toBeNull()
  })

  it('бейдж читается с двузначным количеством (лимит корзины — 50)', () => {
    stubMatchMedia(false)
    for (let id = 1; id <= 50; id += 1) addItem(id, 1)
    render(
      <MemoryRouter initialEntries={['/']}>
        <Header />
      </MemoryRouter>,
    )
    const badge = screen.getByLabelText('позиций: 50')
    expect(badge).toHaveTextContent('50')
    expect(badge.className).toBe('site-nav__badge')
  })
})

describe('Header: название и телефон из настроек (TASK-143)', () => {
  it('показывает company_name и contact_phone из GET /api/settings/public (§5.9)', async () => {
    stubMatchMedia(false)
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(SETTINGS)))
    render(
      <MemoryRouter initialEntries={['/']}>
        <Header />
      </MemoryRouter>,
    )

    expect(await screen.findByRole('link', { name: SETTINGS.company_name })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: SETTINGS.contact_phone })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: siteContent.phone })).toBeNull()
  })

  it('недоступность API → seed-значения (fallback D-005)', async () => {
    stubMatchMedia(false)
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('network down')))
    render(
      <MemoryRouter initialEntries={['/']}>
        <Header />
      </MemoryRouter>,
    )

    expect(screen.getByRole('link', { name: siteContent.companyName })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: siteContent.phone })).toBeInTheDocument()
  })

  it('на десктопе копируется номер из настроек (TASK-143)', async () => {
    stubMatchMedia(false)
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(SETTINGS)))
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    render(
      <MemoryRouter initialEntries={['/']}>
        <Header />
      </MemoryRouter>,
    )

    fireEvent.click(await screen.findByRole('button', { name: SETTINGS.contact_phone }))
    expect(await screen.findByRole('status')).toHaveTextContent('Номер скопирован')
    expect(writeText).toHaveBeenCalledWith(SETTINGS.contact_phone)
  })

  it('на мобиле телефон из настроек — tel:-ссылка (TASK-143)', async () => {
    stubMatchMedia(true)
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(SETTINGS)))
    render(
      <MemoryRouter initialEntries={['/']}>
        <Header />
      </MemoryRouter>,
    )

    expect(await screen.findByRole('link', { name: SETTINGS.contact_phone })).toHaveAttribute(
      'href',
      telHref(SETTINGS.contact_phone),
    )
  })
})

describe('Header: телефон (D-025)', () => {
  it('на мобиле телефон — tel:-ссылка (набор номера)', () => {
    stubMatchMedia(true)
    render(
      <MemoryRouter initialEntries={['/']}>
        <Header />
      </MemoryRouter>,
    )
    expect(screen.getByRole('link', { name: siteContent.phone })).toHaveAttribute('href', telHref(siteContent.phone))
    expect(screen.queryByRole('button', { name: siteContent.phone })).toBeNull()
  })

  it('на десктопе телефон — кнопка: копирует номер и показывает тост', async () => {
    stubMatchMedia(false)
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    render(
      <MemoryRouter initialEntries={['/']}>
        <Header />
      </MemoryRouter>,
    )

    fireEvent.click(screen.getByRole('button', { name: siteContent.phone }))
    expect(await screen.findByRole('status')).toHaveTextContent('Номер скопирован')
    expect(writeText).toHaveBeenCalledWith(siteContent.phone)
  })
})