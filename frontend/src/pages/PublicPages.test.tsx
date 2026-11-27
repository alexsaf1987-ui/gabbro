import { render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { MemoryRouter } from 'react-router-dom'
import { aboutContent } from '../shared/content/about'
import { pageHeroContent } from '../shared/content/pageHero'
import { AboutPage } from './AboutPage'
import { ContactsPage } from './ContactsPage'

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as unknown as Response
}

const PUBLIC_SETTINGS = {
  company_name: 'Габбро-диабаз',
  contact_phone: '+375 (29) 111-22-33',
  contact_email: 'sales@example.by',
  contact_address: 'г. Борисов, ул. Заводская, 5',
  messengers: [
    { type: 'telegram', url: 'https://t.me/gabbro' },
    { type: 'whatsapp', url: 'https://wa.me/375291234567' },
  ],
  warehouse: { lat: 54.2279, lon: 28.505, address: 'г. Борисов (заглушка)' },
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('AboutPage (§6.4)', () => {
  it('контент из модуля данных: секции, факты, CTA в каталог', () => {
    const { container } = render(
      <MemoryRouter>
        <AboutPage />
      </MemoryRouter>,
    )
    expect(container.querySelector('.page-hero')).not.toBeNull()
    // D-045: в полосе только чип и заголовок; lead (intro) — первым абзацем контента.
    expect(container.querySelector('.page-hero__lead')).toBeNull()
    expect(container.querySelector('.about-page')?.firstElementChild).toHaveClass('page-lead')
    expect(screen.getByText(aboutContent.intro)).toHaveClass('page-lead')
    expect(screen.getByRole('heading', { level: 1, name: 'О нас' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 2, name: 'Натуральный камень' })).toBeInTheDocument()
    expect(screen.getByText(/Водопоглощение/)).toBeInTheDocument()
    expect(screen.getByText(/более 300 лет/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Перейти в каталог' })).toHaveAttribute('href', '/catalog')
  })
})

describe('ContactsPage (§6.5, §5.9)', () => {
  it('контакты из /api/settings/public с fallback при недоступности', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(jsonResponse(PUBLIC_SETTINGS))
      .mockResolvedValueOnce(jsonResponse({ id: 1 }, 201))
    vi.stubGlobal('fetch', fetchMock)

    const { container } = render(
      <MemoryRouter>
        <ContactsPage />
      </MemoryRouter>,
    )
    expect(container.querySelector('.page-hero')).not.toBeNull()
    // D-045: в полосе только чип и заголовок; lead — первым абзацем контента.
    expect(container.querySelector('.page-hero__lead')).toBeNull()
    expect(container.querySelector('.contacts-page')?.firstElementChild).toHaveClass('page-lead')
    expect(screen.getByText(pageHeroContent.contacts.lead)).toHaveClass('page-lead')

    // Пока settings грузятся — seed-контакты из site-content; после ответа — серверные.
    expect(await screen.findByText('+375 (29) 111-22-33')).toBeInTheDocument()
    expect(screen.getByText('sales@example.by')).toBeInTheDocument()
    expect(screen.getByText('г. Борисов, ул. Заводская, 5')).toBeInTheDocument()
    expect(screen.getByText(/Telegram:/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'https://t.me/gabbro' })).toHaveAttribute('href', 'https://t.me/gabbro')
    expect(screen.getByText(/WhatsApp:/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'https://wa.me/375291234567' })).toHaveAttribute('href', 'https://wa.me/375291234567')
    expect(screen.getByText('г. Борисов (заглушка)')).toBeInTheDocument()
    expect(fetchMock.mock.calls[0][0]).toBe('/api/settings/public')
  })

  it('fallback на site-content, если settings недоступны', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValueOnce(jsonResponse({ error: { code: 'INTERNAL_ERROR', message: 'Внутренняя ошибка' } }, 500)),
    )

    render(
      <MemoryRouter>
        <ContactsPage />
      </MemoryRouter>,
    )

    await waitFor(() => {
      expect(screen.getByText('+375 (00) 000-00-00')).toBeInTheDocument()
    })
    expect(screen.getByText('info@example.by')).toBeInTheDocument()
  })

  it('форма обратной связи на странице', () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(PUBLIC_SETTINGS)))
    render(
      <MemoryRouter>
        <ContactsPage />
      </MemoryRouter>,
    )
    expect(screen.getByRole('heading', { level: 2, name: 'Напишите нам' })).toBeInTheDocument()
    expect(screen.getByLabelText('Имя *')).toBeInTheDocument()
    expect(screen.getByLabelText('Сообщение *')).toBeInTheDocument()
  })
})