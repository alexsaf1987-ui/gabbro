import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { AppRoutes } from '../app/AppRoutes'
import { ServerErrorPage } from './ServerErrorPage'
import { AppErrorBoundary } from '../app/AppErrorBoundary'

function Bomb(): never {
  throw new Error('boom')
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
  vi.restoreAllMocks()
})

describe('Страницы ошибок (§6.8–6.9)', () => {
  it('404: несуществующий маршрут → заголовок + действия', () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ items: [] })))
    render(
      <MemoryRouter initialEntries={['/nope']}>
        <AppRoutes />
      </MemoryRouter>,
    )
    expect(screen.getByRole('heading', { level: 1, name: 'Страница не найдена' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'В каталог' })).toHaveAttribute('href', '/catalog')
    expect(screen.getByRole('link', { name: 'На главную' })).toHaveAttribute('href', '/')
    // SEO: title 404 (при монтировании).
    expect(document.title).toContain('404')
  })

  it('500: маршрут /error → страница ошибки сервера', () => {
    render(
      <MemoryRouter initialEntries={['/error']}>
        <ServerErrorPage />
      </MemoryRouter>,
    )
    expect(screen.getByRole('heading', { level: 1, name: 'Что-то пошло не так' })).toBeInTheDocument()
    expect(document.title).toContain('500')
  })

  it('ErrorBoundary: ошибка рендера → страница 500 вместо белого экрана', () => {
    const consoleError = vi.spyOn(console, 'error').mockImplementation(() => undefined)
    render(
      <MemoryRouter>
        <AppErrorBoundary>
          <Bomb />
        </AppErrorBoundary>
      </MemoryRouter>,
    )
    expect(screen.getByRole('heading', { level: 1, name: 'Что-то пошло не так' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'На главную' })).toBeInTheDocument()
    consoleError.mockRestore()
  })

  it('ErrorBoundary: без ошибки рендерит детей', () => {
    render(
      <MemoryRouter>
        <AppErrorBoundary>
          <p>контент</p>
        </AppErrorBoundary>
      </MemoryRouter>,
    )
    expect(screen.getByText('контент')).toBeInTheDocument()
  })

  it('ErrorBoundary: смена маршрута (resetKey) сбрасывает ошибку', () => {
    const consoleError = vi.spyOn(console, 'error').mockImplementation(() => undefined)
    const { rerender } = render(
      <MemoryRouter initialEntries={['/a']}>
        <AppErrorBoundary resetKey="/a">
          <Bomb />
        </AppErrorBoundary>
      </MemoryRouter>,
    )
    expect(screen.getByRole('heading', { level: 1, name: 'Что-то пошло не так' })).toBeInTheDocument()

    rerender(
      <MemoryRouter initialEntries={['/b']}>
        <AppErrorBoundary resetKey="/b">
          <p>восстановлено</p>
        </AppErrorBoundary>
      </MemoryRouter>,
    )
    expect(screen.getByText('восстановлено')).toBeInTheDocument()
    consoleError.mockRestore()
  })
})