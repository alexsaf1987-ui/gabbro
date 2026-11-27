import { fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { HomePage } from './HomePage'
import { homeContent } from '../shared/content/home'
import { siteContent } from '../shared/content/site'
import type { PublicSettings } from '../features/contact/types'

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

function renderHome() {
  return render(
    <MemoryRouter>
      <HomePage />
    </MemoryRouter>,
  )
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('HomePage — контент из данных, не из JSX (§7)', () => {
  it('презентационный блок из hero-данных', () => {
    renderHome()
    expect(screen.getByRole('heading', { level: 1, name: homeContent.hero.title })).toBeInTheDocument()
    expect(screen.getByText(homeContent.hero.eyebrow)).toBeInTheDocument()
    expect(screen.getByText(homeContent.hero.subtitle)).toBeInTheDocument()
  })

  it('рендерит все преимущества из данных', () => {
    renderHome()
    expect(screen.getAllByRole('listitem')).toHaveLength(homeContent.advantages.length)
    for (const advantage of homeContent.advantages) {
      expect(screen.getByRole('heading', { level: 3, name: advantage.title })).toBeInTheDocument()
      expect(screen.getByText(advantage.description)).toBeInTheDocument()
    }
  })

  it('физико-механические свойства из данных', () => {
    renderHome()
    expect(screen.getByRole('heading', { level: 2, name: homeContent.propertiesTitle })).toBeInTheDocument()
    for (const property of homeContent.properties) {
      expect(screen.getAllByText(property.value).length).toBeGreaterThan(0)
    }
  })

  it('галерея из данных', () => {
    renderHome()
    for (const item of homeContent.gallery) {
      expect(screen.getByAltText(item.alt)).toBeInTheDocument()
    }
  })

  it('CTA «Перейти в каталог» ведёт на /catalog', () => {
    renderHome()
    const catalogCta = screen.getByRole('link', { name: 'Перейти в каталог' })
    expect(catalogCta).toHaveAttribute('href', '/catalog')
  })

  it('контакты из данных (seed-значения, §44) при недоступности API (fallback D-005)', () => {
    renderHome()
    expect(screen.getByText(`Склад — ${siteContent.address}`)).toBeInTheDocument()
    expect(screen.getByText(siteContent.tagline + '.')).toBeInTheDocument()
    expect(screen.getByText(siteContent.workHours)).toBeInTheDocument()
  })

  it('контактный блок — из настроек админки (§5.9, TASK-143)', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(SETTINGS)))
    renderHome()

    expect(await screen.findByRole('heading', { level: 2, name: SETTINGS.company_name })).toBeInTheDocument()
    expect(screen.getByText(`Склад — ${SETTINGS.contact_address}`)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: SETTINGS.contact_phone })).toBeInTheDocument()
    expect(screen.queryByText(`Склад — ${siteContent.address}`)).toBeNull()
  })

  it('копирование телефона на главной берёт номер из настроек (TASK-143)', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(SETTINGS)))
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    renderHome()

    fireEvent.click(await screen.findByRole('button', { name: SETTINGS.contact_phone }))
    expect(await screen.findByRole('status')).toHaveTextContent('Номер скопирован')
    expect(writeText).toHaveBeenCalledWith(SETTINGS.contact_phone)
  })

  it('чипы секций без декоративных «//» (D-025)', () => {
    renderHome()
    for (const label of ['Преимущества', 'Паспорт камня', 'Фактура и объекты', 'Контакты']) {
      expect(screen.getByText(label, { selector: '.section-chip' })).toBeInTheDocument()
    }
    expect(screen.queryByText(/\/\//)).toBeNull()
  })

  it('телефон на главной: на десктопе копируется в буфер с тостом (D-025)', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    renderHome()

    fireEvent.click(screen.getByRole('button', { name: siteContent.phone }))
    expect(await screen.findByRole('status')).toHaveTextContent('Номер скопирован')
    expect(writeText).toHaveBeenCalledWith(siteContent.phone)
  })
})