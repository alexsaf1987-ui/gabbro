import { render, screen, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { PublicSettings } from '../features/contact/types'
import { deliveryContent } from '../shared/content/delivery'
import { SEOTexts } from '../shared/content/seo'
import { siteContent } from '../shared/content/site'
import { DeliveryPage } from './DeliveryPage'

// Публичные настройки §5.9: контактные данные отличаются от seed-заглушки,
// адрес склада — отдельный, чтобы проверки не путали поля.
const SETTINGS: PublicSettings = {
  company_name: 'ООО «Тестовый камень»',
  contact_phone: '+375 (29) 777-66-55',
  contact_email: 'delivery@example.by',
  contact_address: 'г. Минск, ул. Тестовая, 2',
  messengers: [],
  warehouse: { lat: 54.2279, lon: 28.505, address: 'г. Борисов, склад № 7' },
}

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as unknown as Response
}

function renderPage() {
  return render(
    <MemoryRouter initialEntries={['/delivery']}>
      <DeliveryPage />
    </MemoryRouter>,
  )
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('DeliveryPage — информационный контент (D-041, Этап 20)', () => {
  it('блоки: собственный транспорт, стоимость, расчёт, самовывоз; без карты/калькулятора/состава заказа', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(SETTINGS)))
    const { container } = renderPage()
    expect(container.querySelector('.page-hero')).not.toBeNull()
    // D-045: в полосе только чип и заголовок; lead — первым абзацем контента.
    expect(container.querySelector('.page-hero__lead')).toBeNull()
    expect(container.querySelector('.delivery-page')?.firstElementChild).toHaveClass('page-lead')
    expect(screen.getByText(deliveryContent.lead)).toHaveClass('page-lead')

    expect(screen.getByRole('heading', { level: 1, name: 'Доставка' })).toBeInTheDocument()
    expect(screen.getByText(/доставка собственным транспортом/)).toBeInTheDocument()

    // Зависимость стоимости от объёма/веса и расстояния (§14).
    expect(screen.getByRole('heading', { name: 'От чего зависит стоимость' })).toBeInTheDocument()
    expect(screen.getByText(/объёма и веса заказа/)).toBeInTheDocument()
    expect(screen.getByText(/расстояния от склада/)).toBeInTheDocument()

    // Классы транспорта §14 и формула «база + км × ставка».
    expect(screen.getByText('До 1,5 т')).toBeInTheDocument()
    expect(screen.getByText('До 5 т')).toBeInTheDocument()
    expect(screen.getByText('До 20 т')).toBeInTheDocument()
    expect(screen.getByText(/база \+ километры × ставка/)).toBeInTheDocument()

    // Расчёт — при оформлении заказа; самовывоз (D-030).
    expect(screen.getByRole('heading', { name: 'Как рассчитывается доставка' })).toBeInTheDocument()
    expect(screen.getByText(/при оформлении заказа/)).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Самовывоз со склада' })).toBeInTheDocument()
    expect(screen.getAllByText(/склада в Борисове/).length).toBeGreaterThan(0)

    // Контакты подтянулись из настроек.
    expect(await screen.findByText(SETTINGS.contact_phone)).toBeInTheDocument()

    // Ни карты, ни калькулятора, ни блока «Состав заказа» (§D-041).
    expect(document.querySelector('.delivery-map')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Рассчитать доставку' })).not.toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: 'Состав заказа' })).not.toBeInTheDocument()
  })

  it('контакты и адрес склада — из GET /api/settings/public (§5.9)', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(SETTINGS)))
    renderPage()

    const contacts = screen.getByRole('region', { name: 'Контакты' })
    expect(await within(contacts).findByText(SETTINGS.contact_phone)).toBeInTheDocument()
    expect(within(contacts).getByText(SETTINGS.contact_email)).toBeInTheDocument()
    expect(within(contacts).getByText(SETTINGS.contact_address)).toBeInTheDocument()
    expect(within(contacts).getByText(SETTINGS.warehouse.address)).toBeInTheDocument()
  })

  it('fallback на seed-контент, если настройки недоступны (D-005)', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    renderPage()

    const contacts = screen.getByRole('region', { name: 'Контакты' })
    expect(within(contacts).getByText(siteContent.phone)).toBeInTheDocument()
    expect(within(contacts).getByText(siteContent.email)).toBeInTheDocument()
    // Адрес и адрес склада в seed совпадают — ищем все вхождения.
    expect(within(contacts).getAllByText(siteContent.address).length).toBeGreaterThan(0)
  })

  it('CTA: каталог и оформление заказа (ведёт в корзину — расчёт там, D-042); title страницы — SEO (§28)', () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(SETTINGS)))
    renderPage()

    expect(screen.getByRole('link', { name: 'Перейти в каталог' })).toHaveAttribute('href', '/catalog')
    expect(screen.getByRole('link', { name: 'Оформить заказ' })).toHaveAttribute('href', '/cart')
    expect(document.title).toBe(SEOTexts.delivery.title)
  })

  it('тексты вынесены в данные shared/content/delivery (§7)', () => {
    expect(deliveryContent.title).toBe('Доставка')
    expect(deliveryContent.transports.map((transport) => transport.label)).toEqual(['До 1,5 т', 'До 5 т', 'До 20 т'])
    expect(deliveryContent.checkoutCta).toBe('Оформить заказ')
  })
})
