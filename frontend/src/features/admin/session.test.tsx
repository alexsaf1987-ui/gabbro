import { render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'
import { AdminGuard, AdminSessionContext, type AdminSessionValue } from '../../features/admin/session'

function renderGuard(value: Partial<AdminSessionValue>) {
  const session: AdminSessionValue = {
    admin: null,
    status: 'loading',
    login: vi.fn(),
    logout: vi.fn(),
    ...value,
  }
  render(
    <AdminSessionContext.Provider value={session}>
      <MemoryRouter initialEntries={['/admin']}>
        <Routes>
          <Route
            path="/admin"
            element={
              <AdminGuard>
                <div>secret-panel</div>
              </AdminGuard>
            }
          />
          <Route path="/admin/login" element={<div>login-page</div>} />
        </Routes>
      </MemoryRouter>
    </AdminSessionContext.Provider>,
  )
}

describe('AdminGuard (§22)', () => {
  it('loading → статус проверки сессии', () => {
    renderGuard({ status: 'loading' })
    expect(screen.getByRole('status')).toHaveTextContent('Проверка сессии')
  })

  it('unauthorized → редирект на /admin/login', async () => {
    renderGuard({ status: 'unauthorized' })
    expect(await screen.findByText('login-page')).toBeInTheDocument()
    expect(screen.queryByText('secret-panel')).not.toBeInTheDocument()
  })

  it('ready → контент админки', () => {
    renderGuard({ status: 'ready', admin: { id: 1, username: 'admin' } })
    expect(screen.getByText('secret-panel')).toBeInTheDocument()
  })
})