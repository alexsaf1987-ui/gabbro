import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { AdminContactsPage } from './AdminContactsPage'

const MESSAGES = {
  items: [
    {
      id: 2,
      name: 'Пётр',
      phone: '+375291111111',
      email: null,
      message: 'Второе сообщение',
      created_at: '2026-09-14T13:00:00Z',
    },
    {
      id: 1,
      name: 'Иван',
      phone: '+375291234567',
      email: 'ivan@example.by',
      message: 'Первое сообщение',
      created_at: '2026-09-14T12:00:00Z',
    },
  ],
  total: 2,
  page: 1,
  per_page: 20,
}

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

describe('AdminContactsPage (§6.24)', () => {
  it('список сообщений: телефон, email, текст, пустая ячейка для null', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(MESSAGES))
    vi.stubGlobal('fetch', fetchMock)

    render(
      <MemoryRouter initialEntries={['/admin/contacts']}>
        <AdminContactsPage />
      </MemoryRouter>,
    )

    expect(await screen.findByText('Пётр')).toBeInTheDocument()
    expect(screen.getByText('Второе сообщение')).toBeInTheDocument()
    expect(screen.getByText('ivan@example.by')).toBeInTheDocument()
    // У первого сообщения email отсутствует — ячейка «—».
    expect(screen.getAllByText('—').length).toBe(1)
    expect(fetchMock.mock.calls[0][0]).toContain('contact-messages')
  })

  it('пустой список и ошибка', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ items: [], total: 0, page: 1, per_page: 20 })))
    render(
      <MemoryRouter initialEntries={['/admin/contacts']}>
        <AdminContactsPage />
      </MemoryRouter>,
    )
    expect(await screen.findByText('Сообщений пока нет.')).toBeInTheDocument()

    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse({ error: { code: 'INTERNAL_ERROR', message: 'Внутренняя ошибка' } }, 500),
      ),
    )
    render(
      <MemoryRouter initialEntries={['/admin/contacts']}>
        <AdminContactsPage />
      </MemoryRouter>,
    )
    expect(await screen.findByRole('alert')).toHaveTextContent('Внутренняя ошибка')
  })
})