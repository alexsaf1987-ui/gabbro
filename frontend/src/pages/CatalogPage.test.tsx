import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Product } from '../shared/api/types'
import { clearCart, getCartItems } from '../shared/lib/cartStore'
import { pageHeroContent } from '../shared/content/pageHero'
import { CatalogPage } from './CatalogPage'

const PRODUCT: Product = {
  id: 1,
  name: 'Плитка габбро-диабаз 80×80×50 мм',
  size_mm: '80x80x50',
  pcs_per_m2: 121,
  weight_per_m2: 123,
  price_byn_minor: 220000,
  price_byn_vat_minor: 242000,
  description: 'Плитка из габбро-диабаза, размер 80x80x50. Цена указана за 1 м².',
  images: [],
}

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as unknown as Response
}

function renderCatalog() {
  return render(
    <MemoryRouter>
      <CatalogPage />
    </MemoryRouter>,
  )
}

afterEach(() => {
  clearCart()
  vi.unstubAllGlobals()
})

describe('CatalogPage — GET /api/products', () => {
  it('loading → готовые товары из API', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ items: [PRODUCT] })))
    const { container } = renderCatalog()
    expect(container.querySelector('.page-hero')).not.toBeNull()
    // D-045: в полосе только чип и заголовок; lead — первым абзацем контента.
    expect(container.querySelector('.page-hero__lead')).toBeNull()
    expect(container.querySelector('.catalog')?.firstElementChild).toHaveClass('page-lead')
    expect(screen.getByText(pageHeroContent.catalog.lead)).toHaveClass('page-lead')
    expect(screen.getByRole('status')).toHaveTextContent('Загрузка каталога')
    await screen.findByText('Плитка габбро-диабаз 80×80×50 мм')
    expect(screen.getByText('В наличии')).toBeInTheDocument()
    expect(screen.getByText('≈121 шт')).toBeInTheDocument()
    expect(screen.getByText('Цена за 1 м² с НДС')).toBeInTheDocument()
    expect(screen.getByText(/2\s*420,00 BYN/)).toBeInTheDocument()
    // Цена без НДС на публичной странице не показывается (D-039).
    expect(screen.queryByText(/2\s*200,00 BYN/)).not.toBeInTheDocument()
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })

  it('пустой каталог → сообщение о товарах', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ items: [] })))
    renderCatalog()
    await screen.findByText('Товары пока не добавлены.')
  })

  it('транспортный сбой → понятная ошибка', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    renderCatalog()
    expect(await screen.findByRole('alert')).toHaveTextContent('Не удалось связаться с сервером')
  })

  it('ошибка API формата §26 → message из тела', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(jsonResponse({ error: { code: 'INTERNAL_ERROR', message: 'Внутренняя ошибка' } }, 500)),
    )
    renderCatalog()
    expect(await screen.findByRole('alert')).toHaveTextContent('Внутренняя ошибка')
  })
})

describe('Каталог — калькулятор площади (превью §10, тесты §39–40)', () => {
  it('ввод площади → количество/вес/стоимость по формулам §4 (цена с НДС)', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ items: [PRODUCT] })))
    renderCatalog()
    await screen.findByText('Плитка габбро-диабаз 80×80×50 мм')

    fireEvent.change(screen.getByLabelText('Площадь, м²'), { target: { value: '12,5' } })

    await waitFor(() => {
      expect(screen.getByText(/513 шт/)).toBeInTheDocument()
      expect(screen.getByText(/537,5 кг/)).toBeInTheDocument()
      expect(screen.getByText('Стоимость с НДС')).toBeInTheDocument()
      expect(screen.getByText(/30[\u00A0 ]?250,00 BYN/)).toBeInTheDocument()
    })
  })

  it('невалидный ввод (0, отрицательная, мусор) → ошибка без значений', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ items: [PRODUCT] })))
    renderCatalog()
    await screen.findByText('Плитка габбро-диабаз 80×80×50 мм')

    const input = screen.getByLabelText('Площадь, м²')
    fireEvent.change(input, { target: { value: '0' } })
    expect(await screen.findByRole('alert')).toHaveTextContent('Введите площадь')

    fireEvent.change(input, { target: { value: '-5' } })
    expect(screen.getByRole('alert')).toHaveTextContent('Введите площадь')

    fireEvent.change(input, { target: { value: 'abc' } })
    expect(screen.getByRole('alert')).toHaveTextContent('Введите площадь')

    expect(screen.queryByText(/513 шт/)).not.toBeInTheDocument()
  })
})

describe('Каталог — добавление в корзину (§12)', () => {
  it('валидная площадь → в store попадают только product_id + area_m2 (§40: цены не хранятся)', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ items: [PRODUCT] })))
    renderCatalog()
    await screen.findByText('Плитка габбро-диабаз 80×80×50 мм')

    expect(screen.queryByRole('button', { name: 'Добавить в корзину' })).not.toBeInTheDocument()

    fireEvent.change(screen.getByLabelText('Площадь, м²'), { target: { value: '12,5' } })
    fireEvent.click(screen.getByRole('button', { name: 'Добавить в корзину' }))

    expect(getCartItems()).toEqual([{ product_id: 1, area_m2: 12.5 }])
    expect(screen.getByText('✓ Добавлено')).toBeInTheDocument()
  })
})