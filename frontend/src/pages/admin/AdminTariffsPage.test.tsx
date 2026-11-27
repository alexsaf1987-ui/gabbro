import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { AdminTariffsPage } from './AdminTariffsPage'

const TARIFF = {
  id: 1,
  name: 'До 5 т',
  max_weight_kg: 5000,
  base_rate_minor: 10000,
  per_km_rate_minor: 150,
  is_active: true,
  sort_order: 20,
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
    <MemoryRouter initialEntries={['/admin/tariffs']}>
      <AdminTariffsPage />
    </MemoryRouter>,
  )
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('AdminTariffsPage (§6.18–6.21)', () => {
  it('список тарифов с суммами из minor', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ items: [TARIFF] })))
    renderPage()

    expect(await screen.findByText('До 5 т')).toBeInTheDocument()
    expect(screen.getByText('100,00 BYN')).toBeInTheDocument()
    expect(screen.getByText('1,50 BYN')).toBeInTheDocument()
  })

  it('создание тарифа → POST с копейками', async () => {
    const mock = vi.fn((_input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'POST') return Promise.resolve(jsonResponse(TARIFF, 201))
      return Promise.resolve(jsonResponse({ items: [] }))
    })
    vi.stubGlobal('fetch', mock)
    renderPage()

    fireEvent.change(await screen.findByLabelText('Название *'), { target: { value: 'До 5 т' } })
    fireEvent.change(screen.getByLabelText('Грузоподъёмность, кг *'), { target: { value: '5000,0' } })
    fireEvent.change(screen.getByLabelText('Базовая ставка, BYN *'), { target: { value: '100,00' } })
    fireEvent.change(screen.getByLabelText('Ставка за км, BYN *'), { target: { value: '1,50' } })
    fireEvent.click(screen.getByRole('button', { name: 'Создать тариф' }))

    await waitFor(() => expect(screen.getByText('Тариф создан')).toBeInTheDocument())
    const postCall = mock.mock.calls.find((call) => (call[1] as RequestInit | undefined)?.method === 'POST')
    const body = JSON.parse((postCall?.[1] as RequestInit).body as string)
    expect(body.base_rate_minor).toBe(10000)
    expect(body.per_km_rate_minor).toBe(150)
    expect(body.max_weight_kg).toBe(5000)
  })

  it('невалидная форма → ошибки без запроса', async () => {
    const mock = vi.fn().mockResolvedValue(jsonResponse({ items: [] }))
    vi.stubGlobal('fetch', mock)
    renderPage()
    await screen.findByText(/Стоимость = базовая ставка/)

    fireEvent.click(screen.getByRole('button', { name: 'Создать тариф' }))

    expect(await screen.findByText('Название: от 1 до 100 символов')).toBeInTheDocument()
    const postCalls = mock.mock.calls.filter((call) => (call[1] as RequestInit | undefined)?.method === 'POST')
    expect(postCalls.length).toBe(0)
  })
})