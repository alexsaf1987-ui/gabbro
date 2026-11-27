import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { AdminProduct } from '../../features/admin/types'
import { AdminProductsPage } from './AdminProductsPage'

const PRODUCT: AdminProduct = {
  id: 1,
  name: 'Плитка габбро-диабаз 80×80×50 мм',
  size_mm: '80x80x50',
  pcs_per_m2: 121,
  weight_per_m2: 123,
  price_byn_minor: 220000,
  price_byn_vat_minor: 242000,
  description: 'Описание',
  images: [],
  is_active: true,
}

const INACTIVE: AdminProduct = { ...PRODUCT, id: 2, name: 'Неактивная плитка', is_active: false }

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as unknown as Response
}

function renderPage() {
  return render(
    <MemoryRouter initialEntries={['/admin/products']}>
      <AdminProductsPage />
    </MemoryRouter>,
  )
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('AdminProductsPage (§6.5)', () => {
  it('список: активные и неактивные, цена из minor', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(jsonResponse({ items: [PRODUCT, INACTIVE], total: 2, page: 1, per_page: 20 })),
    )
    renderPage()

    expect(await screen.findByText(PRODUCT.name)).toBeInTheDocument()
    expect(screen.getByText('Неактивная плитка')).toBeInTheDocument()
    // Две колонки цен (D-039): без НДС — из DTO, с НДС — вычисленная сервером.
    expect(screen.getByRole('columnheader', { name: 'Цена без НДС' })).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'Цена с НДС' })).toBeInTheDocument()
    expect(screen.getAllByText('2 200,00 BYN').length).toBe(2)
    expect(screen.getAllByText('2 420,00 BYN').length).toBe(2)
    expect(screen.getAllByRole('link', { name: 'Изменить' }).length).toBe(2)
  })

  it('поиск → запрос с q и сбросом страницы', async () => {
    const mock = vi.fn().mockResolvedValue(jsonResponse({ items: [], total: 0, page: 1, per_page: 20 }))
    vi.stubGlobal('fetch', mock)
    renderPage()
    await screen.findByText('Товары не найдены.')

    fireEvent.change(screen.getByPlaceholderText('Название или размер'), { target: { value: '80x80' } })
    fireEvent.click(screen.getByRole('button', { name: 'Найти' }))

    await waitFor(() => {
      const urls = mock.mock.calls.map((call) => call[0] as string)
      expect(urls.some((url) => url.includes('q=80x80') && url.includes('page=1'))).toBe(true)
    })
  })

  it('404/ошибка API → alert с сообщением', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(jsonResponse({ error: { code: 'INTERNAL_ERROR', message: 'Внутренняя ошибка' } }, 500)),
    )
    renderPage()
    expect(await screen.findByRole('alert')).toHaveTextContent('Внутренняя ошибка')
  })

  it('сбой загрузки → сообщение + «Повторить» (не вечный лоадер, TASK-140)', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(jsonResponse({ error: { code: 'INTERNAL_ERROR', message: 'Внутренняя ошибка' } }, 500))
      .mockResolvedValueOnce(jsonResponse({ items: [PRODUCT], total: 1, page: 1, per_page: 20 }))
    vi.stubGlobal('fetch', fetchMock)

    renderPage()
    expect(await screen.findByRole('alert')).toHaveTextContent('Внутренняя ошибка')
    expect(screen.queryByText('Загрузка…')).toBeNull()
    expect(screen.queryByText('Товары не найдены.')).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Повторить' }))
    expect(await screen.findByText(PRODUCT.name)).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })
})