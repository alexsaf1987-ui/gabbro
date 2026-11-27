import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ContactForm } from './ContactForm'

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as unknown as Response
}

function fillForm(): void {
  fireEvent.change(screen.getByLabelText('Имя *'), { target: { value: 'Иван Петров' } })
  fireEvent.change(screen.getByLabelText('Телефон *'), { target: { value: '+375 (29) 123-45-67' } })
  fireEvent.change(screen.getByLabelText('Email'), { target: { value: 'ivan@example.by' } })
  fireEvent.change(screen.getByLabelText('Сообщение *'), { target: { value: 'Хочу заказать плитку 80×80, подскажите сроки.' } })
}

afterEach(() => {
  vi.unstubAllGlobals()
  vi.unstubAllEnvs()
})

describe('ContactForm (§5.8, §20)', () => {
  it('успешная отправка: 201 + success + сброс формы', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ id: 5 }, 201))
    vi.stubGlobal('fetch', fetchMock)

    render(<ContactForm />)
    fillForm()
    fireEvent.click(screen.getByRole('button', { name: 'Отправить' }))

    await screen.findByText(/Ваше сообщение отправлено/)
    expect(fetchMock).toHaveBeenCalledTimes(1)
    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    const body = JSON.parse(String(init.body))
    expect(body.name).toBe('Иван Петров')
    expect(body.phone).toBe('+375291234567')
    expect(body.email).toBe('ivan@example.by')
    expect(body.message).toContain('Хочу заказать плитку')
    expect((screen.getByLabelText('Имя *') as HTMLInputElement).value).toBe('')
  })

  it('пустой email отправляется как null', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ id: 6 }, 201))
    vi.stubGlobal('fetch', fetchMock)

    render(<ContactForm />)
    fillForm()
    fireEvent.change(screen.getByLabelText('Email'), { target: { value: '' } })
    fireEvent.click(screen.getByRole('button', { name: 'Отправить' }))

    await screen.findByText(/Ваше сообщение отправлено/)
    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    const body = JSON.parse(String(init.body))
    expect(body.email).toBeNull()
  })

  it('клиентская валидация §9 блокирует отправку', async () => {
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)

    render(<ContactForm />)
    fireEvent.change(screen.getByLabelText('Имя *'), { target: { value: 'А' } })
    fireEvent.change(screen.getByLabelText('Телефон *'), { target: { value: 'abc' } })
    fireEvent.change(screen.getByLabelText('Email'), { target: { value: 'без-собаки' } })
    fireEvent.change(screen.getByLabelText('Сообщение *'), { target: { value: 'короткое' } })
    fireEvent.click(screen.getByRole('button', { name: 'Отправить' }))

    await screen.findByText(/Имя: от 2 до 100/)
    expect(screen.getByText(/Телефон: 9…15 цифр/)).toBeInTheDocument()
    expect(screen.getByText(/Email: необязателен/)).toBeInTheDocument()
    expect(screen.getByText(/Сообщение: от 10 до 5000/)).toBeInTheDocument()
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('429 → сообщение «слишком много отправок» без ложного успеха', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(
          { error: { code: 'RATE_LIMITED', message: 'Слишком много запросов', details: { retry_after_sec: 42 } } },
          429,
        ),
      ),
    )

    render(<ContactForm />)
    fillForm()
    fireEvent.click(screen.getByRole('button', { name: 'Отправить' }))

    await screen.findByText(/Повторите через 42 с/)
    expect(screen.queryByText(/Ваше сообщение отправлено/)).not.toBeInTheDocument()
  })

  it('валидационная ошибка сервера (400) показывается в error-box', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(
          { error: { code: 'VALIDATION_ERROR', message: 'Некорректные данные', details: { message: 'Сообщение: от 10 до 5000 символов' } } },
          400,
        ),
      ),
    )

    render(<ContactForm />)
    fillForm()
    fireEvent.click(screen.getByRole('button', { name: 'Отправить' }))

    await screen.findByText(/Сообщение: от 10 до 5000 символов/)
  })
})

describe('демо-профиль «Москва»: подсказка телефона (D-053)', () => {
  it('без профиля плейсхолдер — BY-дефолт', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', '')
    render(<ContactForm />)

    expect(screen.getByLabelText('Телефон *')).toHaveAttribute('placeholder', '+375 (__) ___-__-__')
  })

  it('в профиле moscow плейсхолдер — +7', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')
    render(<ContactForm />)

    expect(screen.getByLabelText('Телефон *')).toHaveAttribute('placeholder', '+7 (___) ___-__-__')
  })
})