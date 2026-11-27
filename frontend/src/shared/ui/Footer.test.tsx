import { render, screen, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { Footer } from './Footer'
import { footerNavItems } from '../content/nav'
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

function renderFooter() {
  return render(
    <MemoryRouter>
      <Footer />
    </MemoryRouter>,
  )
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('Footer: контакты из настроек (TASK-141) + меню подвала (D-025)', () => {
  it('контакты приходят из GET /api/settings/public (§5.9)', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(SETTINGS))
    vi.stubGlobal('fetch', fetchMock)
    renderFooter()

    expect(await screen.findByText(SETTINGS.contact_phone)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: SETTINGS.contact_phone })).toHaveAttribute(
      'href',
      telHref(SETTINGS.contact_phone),
    )
    expect(screen.getByRole('link', { name: SETTINGS.contact_email })).toHaveAttribute(
      'href',
      `mailto:${SETTINGS.contact_email}`,
    )
    expect(screen.getByText(SETTINGS.contact_address)).toBeInTheDocument()
    expect(screen.getByText(SETTINGS.company_name)).toBeInTheDocument()
    expect(fetchMock.mock.calls[0]?.[0]).toBe('/api/settings/public')
  })

  it('недоступность API → fallback на seed-контакты (D-005), подвал не ломается', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('network down')))
    renderFooter()

    expect(screen.getByText(siteContent.companyName)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: siteContent.phone })).toHaveAttribute('href', telHref(siteContent.phone))
    expect(screen.getByRole('link', { name: siteContent.email })).toHaveAttribute('href', `mailto:${siteContent.email}`)
    expect(screen.getByText(siteContent.address)).toBeInTheDocument()
    expect(screen.getByText(siteContent.workHours)).toBeInTheDocument()
  })

  it('содержит все разделы меню, кроме «Корзины» (из nav.ts)', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(SETTINGS)))
    renderFooter()
    for (const item of footerNavItems) {
      expect(screen.getByRole('link', { name: item.label })).toHaveAttribute('href', item.to)
    }
    expect(screen.queryByRole('link', { name: 'Корзина' })).toBeNull()
  })

  it('подвал: 6 пунктов в порядке nav.ts без «Корзины» (TASK-110)', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(SETTINGS)))
    renderFooter()
    const nav = screen.getByRole('navigation', { name: 'Меню подвала' })
    const links = within(nav).getAllByRole('link')
    expect(links).toHaveLength(6)
    expect(links.map((link) => link.textContent)).toEqual(footerNavItems.map((item) => item.label))
    expect(links.map((link) => link.getAttribute('href'))).toEqual(footerNavItems.map((item) => item.to))
  })
})
