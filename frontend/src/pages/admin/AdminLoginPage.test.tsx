import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../shared/api/client'
import { AdminLoginPage } from './AdminLoginPage'
import { AdminSessionContext, type AdminSessionValue } from '../../features/admin/session'

function renderLogin(overrides: Partial<AdminSessionValue> = {}) {
  const session: AdminSessionValue = {
    admin: null,
    status: 'unauthorized',
    login: vi.fn().mockResolvedValue(undefined),
    logout: vi.fn().mockResolvedValue(undefined),
    ...overrides,
  }
  render(
    <AdminSessionContext.Provider value={session}>
      <MemoryRouter initialEntries={['/admin/login']}>
        <Routes>
          <Route path="/admin/login" element={<AdminLoginPage />} />
          <Route path="/admin" element={<div>dashboard-ok</div>} />
        </Routes>
      </MemoryRouter>
    </AdminSessionContext.Provider>,
  )
  return session
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('AdminLoginPage (§6.1)', () => {
  it('отправка формы → login с логином и паролем', async () => {
    const session = renderLogin()
    fireEvent.change(screen.getByLabelText('Логин'), { target: { value: 'admin' } })
    fireEvent.change(screen.getByLabelText('Пароль'), { target: { value: 'correct horse battery' } })
    fireEvent.click(screen.getByRole('button', { name: 'Войти' }))

    await waitFor(() => expect(session.login).toHaveBeenCalledWith('admin', 'correct horse battery'))
  })

  it('401 → понятное сообщение без раскрытия причины', async () => {
    const login = vi.fn().mockRejectedValue(new ApiError('UNAUTHORIZED', 401, 'Неверный логин или пароль', {}))
    renderLogin({ login })
    fireEvent.change(screen.getByLabelText('Пароль'), { target: { value: 'wrong-password-1' } })
    fireEvent.click(screen.getByRole('button', { name: 'Войти' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('Неверный логин или пароль')
  })

  it('уже авторизован → редирект в /admin', async () => {
    renderLogin({ status: 'ready', admin: { id: 1, username: 'admin' } })
    expect(await screen.findByText('dashboard-ok')).toBeInTheDocument()
  })
})