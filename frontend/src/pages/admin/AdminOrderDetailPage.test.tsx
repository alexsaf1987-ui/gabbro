import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { AdminOrder } from '../../features/admin/types'
import { AdminOrderDetailPage } from './AdminOrderDetailPage'

const ORDER: AdminOrder = {
  id: 1,
  order_number: 'GBR-20260914-7K2M4Q',
  customer: { name: 'Иван Петров', phone: '+375291234567', email: 'ivan@example.com' },
  address: 'г. Минск, ул. Примерная, 10',
  delivery: { lat: 54.123456, lon: 28.654321, distance_km: 10.42 },
  total_weight_kg: 1537.5,
  products_total_minor: 2750000,
  delivery_total_minor: 11563,
  total_minor: 2761563,
  currency: 'BYN',
  comment: 'Позвонить за час',
  status: 'new',
  delivery_method: 'delivery',
  cancelled_from: null,
  created_at: '2026-09-14T12:00:00Z',
  updated_at: '2026-09-14T12:00:00Z',
  items: [
    {
      product_id: 1,
      product_name: 'Плитка габбро-диабаз 80×80×50 мм',
      size_mm: '80x80x50',
      pcs_per_m2: 121,
      weight_per_m2: 123,
      area_m2: 12.5,
      quantity: 1513,
      unit_price_minor: 220000,
      line_total_minor: 2750000,
      weight_kg: 1537.5,
    },
  ],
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
    <MemoryRouter initialEntries={['/admin/orders/1']}>
      <Routes>
        <Route path="/admin/orders/:id" element={<AdminOrderDetailPage />} />
      </Routes>
    </MemoryRouter>,
  )
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('AdminOrderDetailPage (§6.13–6.14)', () => {
  it('полные данные заказа + кнопки только допустимых переходов', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(ORDER)))
    renderPage()

    expect(await screen.findByText('Заказ GBR-20260914-7K2M4Q')).toBeInTheDocument()
    expect(screen.getByText('Иван Петров')).toBeInTheDocument()
    expect(screen.getByText('10.42 км')).toBeInTheDocument()
    expect(screen.getByText('27 615,63 BYN')).toBeInTheDocument()
    expect(screen.getByText('1 513 шт')).toBeInTheDocument()

    expect(screen.getByRole('button', { name: '→ Подтверждён' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '→ Отменён' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '→ Выполнен' })).not.toBeInTheDocument()
  })

  it('смена статуса → PATCH и обновление карточки', async () => {
    const mock = vi.fn((_input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'PATCH') {
        return Promise.resolve(jsonResponse({ id: 1, status: 'confirmed', updated_at: '2026-09-14T13:30:00Z' }))
      }
      return Promise.resolve(jsonResponse(ORDER))
    })
    vi.stubGlobal('fetch', mock)
    renderPage()

    fireEvent.click(await screen.findByRole('button', { name: '→ Подтверждён' }))

    await waitFor(() => expect(screen.getByText('Статус: Подтверждён')).toBeInTheDocument())
    await waitFor(() => expect(screen.getByText('Статус изменён на «Подтверждён»')).toBeInTheDocument())

    const patchCall = mock.mock.calls.find((call) => (call[1] as RequestInit | undefined)?.method === 'PATCH')
    expect(patchCall?.[0]).toBe('/api/admin/orders/1/status')
    expect(JSON.parse((patchCall?.[1] as RequestInit).body as string)).toEqual({ status: 'confirmed' })
  })

  it('терминальный статус → переходы недоступны', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ ...ORDER, status: 'completed' })))
    renderPage()

    expect(await screen.findByText(/терминальный/)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /→/ })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Вернуть заказ' })).not.toBeInTheDocument()
  })

  it('cancelled в окне 30 дней → кнопка «Вернуть заказ», возврат в прежний статус', async () => {
    const cancelled: AdminOrder = {
      ...ORDER,
      status: 'cancelled',
      cancelled_from: 'confirmed',
      updated_at: new Date(Date.now() - 24 * 60 * 60 * 1000).toISOString(),
    }
    const mock = vi.fn((_input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'POST') {
        return Promise.resolve(
          jsonResponse({ id: 1, status: 'confirmed', cancelled_from: null, updated_at: '2026-09-18T13:00:00Z' }),
        )
      }
      return Promise.resolve(jsonResponse(cancelled))
    })
    vi.stubGlobal('fetch', mock)
    renderPage()

    const button = await screen.findByRole('button', { name: 'Вернуть заказ' })
    fireEvent.click(button)

    await waitFor(() => expect(screen.getByText('Статус: Подтверждён')).toBeInTheDocument())
    await waitFor(() => expect(screen.getByText('Заказ возвращён в статус «Подтверждён»')).toBeInTheDocument())
    expect(screen.queryByRole('button', { name: 'Вернуть заказ' })).not.toBeInTheDocument()

    const postCall = mock.mock.calls.find((call) => (call[1] as RequestInit | undefined)?.method === 'POST')
    expect(postCall?.[0]).toBe('/api/admin/orders/1/restore')
  })

  it('cancelled старше 30 дней → кнопки нет, подсказка об истёкшем сроке', async () => {
    const expired: AdminOrder = {
      ...ORDER,
      status: 'cancelled',
      cancelled_from: 'new',
      updated_at: new Date(Date.now() - 31 * 24 * 60 * 60 * 1000).toISOString(),
    }
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(expired)))
    renderPage()

    expect(await screen.findByText('Срок возврата (30 дней) истёк.')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Вернуть заказ' })).not.toBeInTheDocument()
  })

  it('ошибка 400 при возврате → сообщение, статус не меняется', async () => {
    const cancelled: AdminOrder = {
      ...ORDER,
      status: 'cancelled',
      cancelled_from: 'confirmed',
      updated_at: new Date(Date.now() - 24 * 60 * 60 * 1000).toISOString(),
    }
    const mock = vi.fn((_input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'POST') {
        return Promise.resolve(
          jsonResponse(
            { error: { code: 'VALIDATION_ERROR', message: 'Некорректные данные', details: { reason: 'not_cancelled' } } },
            400,
          ),
        )
      }
      return Promise.resolve(jsonResponse(cancelled))
    })
    vi.stubGlobal('fetch', mock)
    renderPage()

    fireEvent.click(await screen.findByRole('button', { name: 'Вернуть заказ' }))

    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent('not_cancelled'))
    expect(screen.getByText('Статус: Отменён')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Вернуть заказ' })).toBeInTheDocument()
  })
})