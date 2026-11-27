import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { AdminSettings } from '../../features/admin/types'
import { AdminSettingsPage } from './AdminSettingsPage'

const SETTINGS: AdminSettings = {
  company_name: 'Габбро-диабаз',
  contact_phone: '+375 (00) 000-00-00',
  contact_email: 'info@example.by',
  contact_address: 'г. Борисов, ул. Примерная, 1',
  messengers: [],
  warehouse_lat: 54.2279,
  warehouse_lon: 28.505,
  warehouse_address: 'г. Борисов (заглушка)',
  vat_rate_percent: 10,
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
    <MemoryRouter initialEntries={['/admin/settings']}>
      <AdminSettingsPage />
    </MemoryRouter>,
  )
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('AdminSettingsPage (§6.22–6.23)', () => {
  it('загрузка настроек в форму', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(SETTINGS)))
    renderPage()

    await waitFor(() => expect(screen.getByLabelText('Название компании *')).toHaveValue('Габбро-диабаз'))
    expect(screen.getByLabelText('Широта *')).toHaveValue('54.2279')
    expect(screen.getByLabelText('Долгота *')).toHaveValue('28.505')
    expect(screen.getByLabelText('Ставка НДС, % *')).toHaveValue(10)
  })

  it('сохранение → PATCH с изменённым ключом и notice', async () => {
    const mock = vi.fn((_input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'PATCH') {
        const patch = JSON.parse(init.body as string) as Partial<AdminSettings>
        return Promise.resolve(jsonResponse({ ...SETTINGS, ...patch }))
      }
      return Promise.resolve(jsonResponse(SETTINGS))
    })
    vi.stubGlobal('fetch', mock)
    renderPage()

    const companyInput = await screen.findByLabelText('Название компании *')
    fireEvent.change(companyInput, { target: { value: 'Новое имя' } })
    fireEvent.click(screen.getByRole('button', { name: 'Сохранить настройки' }))

    expect(await screen.findByText('Настройки сохранены')).toBeInTheDocument()
    const patchCall = mock.mock.calls.find((call) => (call[1] as RequestInit | undefined)?.method === 'PATCH')
    expect(patchCall?.[0]).toBe('/api/admin/settings')
    expect(JSON.parse((patchCall?.[1] as RequestInit).body as string).company_name).toBe('Новое имя')
  })

  it('клиентская валидация: пустое имя и координата вне диапазона', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(SETTINGS)))
    renderPage()

    fireEvent.change(await screen.findByLabelText('Название компании *'), { target: { value: '' } })
    fireEvent.change(screen.getByLabelText('Широта *'), { target: { value: '91' } })
    fireEvent.click(screen.getByRole('button', { name: 'Сохранить настройки' }))

    expect(await screen.findByText('Название: от 1 до 200 символов')).toBeInTheDocument()
    expect(screen.getByText('Широта: число от −90 до 90')).toBeInTheDocument()
  })

  it('ставка НДС сохраняется в PATCH и видна после ответа (D-039)', async () => {
    const mock = vi.fn((_input: RequestInfo | URL, init?: RequestInit) => {
      if (init?.method === 'PATCH') {
        const patch = JSON.parse(init.body as string) as Partial<AdminSettings>
        return Promise.resolve(jsonResponse({ ...SETTINGS, ...patch }))
      }
      return Promise.resolve(jsonResponse(SETTINGS))
    })
    vi.stubGlobal('fetch', mock)
    renderPage()

    const vatInput = await screen.findByLabelText('Ставка НДС, % *')
    expect(vatInput).toHaveValue(10)
    fireEvent.change(vatInput, { target: { value: '20' } })
    fireEvent.click(screen.getByRole('button', { name: 'Сохранить настройки' }))

    expect(await screen.findByText('Настройки сохранены')).toBeInTheDocument()
    const patchCall = mock.mock.calls.find((call) => (call[1] as RequestInit | undefined)?.method === 'PATCH')
    expect(JSON.parse((patchCall?.[1] as RequestInit).body as string).vat_rate_percent).toBe(20)
  })

  it('ставка НДС: дробное/вне диапазона/пусто → ошибка, PATCH не уходит', async () => {
    const mock = vi.fn().mockResolvedValue(jsonResponse(SETTINGS))
    vi.stubGlobal('fetch', mock)
    renderPage()

    const vatInput = await screen.findByLabelText('Ставка НДС, % *')
    for (const value of ['10,5', '-1', '101', '']) {
      fireEvent.change(vatInput, { target: { value } })
      fireEvent.click(screen.getByRole('button', { name: 'Сохранить настройки' }))
      expect(await screen.findByText('Ставка НДС: целое от 0 до 100')).toBeInTheDocument()
    }
    expect(mock.mock.calls.some((call) => (call[1] as RequestInit | undefined)?.method === 'PATCH')).toBe(false)
  })

  it('мессенджеры: добавление и удаление строк', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(SETTINGS)))
    renderPage()

    fireEvent.click(await screen.findByRole('button', { name: '+ Добавить мессенджер' }))
    expect(screen.getByLabelText('Тип')).toBeInTheDocument()
    expect(screen.getByLabelText('Ссылка')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Удалить' }))
    expect(screen.queryByLabelText('Тип')).not.toBeInTheDocument()
  })
})