import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { AdminDashboardPage } from './AdminDashboardPage'

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as unknown as Response
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('AdminDashboardPage (§6.4)', () => {
  it('счётчики и последние заказы', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse({
          new_orders: 3,
          pending_reviews: 2,
          active_products: 4,
          total_orders: 12,
          recent_orders: [
            {
              id: 12,
              order_number: 'GBR-20260914-7K2M4Q',
              customer_name: 'Иван',
              total_minor: 2761563,
              status: 'new',
              created_at: '2026-09-14T12:00:00Z',
            },
          ],
        }),
      ),
    )
    render(
      <MemoryRouter>
        <AdminDashboardPage />
      </MemoryRouter>,
    )

    expect(await screen.findByText('Dashboard')).toBeInTheDocument()
    expect(screen.getByText('Новые заказы')).toBeInTheDocument()
    expect(screen.getByText('3')).toBeInTheDocument()
    expect(screen.getByText('Отзывы на модерации')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'GBR-20260914-7K2M4Q' })).toHaveAttribute('href', '/admin/orders/12')
    expect(screen.getByText('27 615,63 BYN')).toBeInTheDocument()
    expect(screen.getByText('Новый')).toBeInTheDocument()
  })

  it('ошибка загрузки → alert', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    render(
      <MemoryRouter>
        <AdminDashboardPage />
      </MemoryRouter>,
    )
    expect(await screen.findByRole('alert')).toHaveTextContent('Не удалось связаться с сервером')
  })
})