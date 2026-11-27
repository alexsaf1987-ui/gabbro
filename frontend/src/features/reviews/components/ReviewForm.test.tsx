import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ReviewForm } from './ReviewForm'

function jsonResponse(body: unknown, status = 200): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    text: async () => JSON.stringify(body),
  } as unknown as Response
}

function fillForm(): void {
  fireEvent.change(screen.getByLabelText('Имя *'), { target: { value: 'Анна' } })
  fireEvent.change(screen.getByLabelText('Телефон *'), { target: { value: '+375 (29) 123-45-67' } })
  fireEvent.change(screen.getByLabelText('Текст отзыва *'), { target: { value: 'Отличная плитка, рекомендую!' } })
}

afterEach(() => {
  vi.unstubAllGlobals()
  vi.unstubAllEnvs()
})

describe('ReviewForm (§19–20)', () => {
  it('успешная отправка: pending + сброс формы + onSubmitted', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ id: 17, status: 'pending' }, 201))
    vi.stubGlobal('fetch', fetchMock)
    const onSubmitted = vi.fn()

    render(<ReviewForm onSubmitted={onSubmitted} />)
    fillForm()
    fireEvent.click(screen.getByRole('button', { name: 'Отправить отзыв' }))

    await screen.findByText(/Отзыв отправлен на модерацию/)
    expect(onSubmitted).toHaveBeenCalledTimes(1)
    expect(fetchMock).toHaveBeenCalledTimes(1)
    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(init.body).toBeInstanceOf(FormData)
    expect((init.body as FormData).get('rating')).toBe('5')
  })

  it('клиентская валидация: невалидные поля блокируют отправку', async () => {
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)

    render(<ReviewForm onSubmitted={vi.fn()} />)
    fireEvent.change(screen.getByLabelText('Имя *'), { target: { value: 'А' } })
    fireEvent.change(screen.getByLabelText('Телефон *'), { target: { value: 'abc' } })
    fireEvent.change(screen.getByLabelText('Текст отзыва *'), { target: { value: 'короткий' } })
    fireEvent.click(screen.getByRole('button', { name: 'Отправить отзыв' }))

    await screen.findByText(/Имя: от 2 до 100/)
    expect(screen.getByText(/Телефон: 9…15 цифр/)).toBeInTheDocument()
    expect(screen.getByText(/Текст отзыва: от 10 до 2000/)).toBeInTheDocument()
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('вредный файл отклоняется на клиенте (без запроса)', async () => {
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)

    render(<ReviewForm onSubmitted={vi.fn()} />)
    fillForm()
    const fileInput = screen.getByLabelText(/Фотографии/) as HTMLInputElement
    const malicious = new File(['#!/bin/sh'], 'evil.sh', { type: 'application/x-sh' })
    Object.defineProperty(fileInput, 'files', { value: [malicious] })
    fireEvent.change(fileInput)

    fireEvent.click(screen.getByRole('button', { name: 'Отправить отзыв' }))
    await screen.findByText(/не является изображением/)
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('ошибка сервера показывается в error-box', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(
          { error: { code: 'RATE_LIMITED', message: 'Слишком много запросов', details: { retry_after_sec: 42 } } },
          429,
        ),
      ),
    )

    render(<ReviewForm onSubmitted={vi.fn()} />)
    fillForm()
    fireEvent.click(screen.getByRole('button', { name: 'Отправить отзыв' }))

    await screen.findByText(/Слишком много отправок/)
  })

  it('оценка — доступная радиогруппа из 5 звёзд (дефолт 5)', () => {
    render(<ReviewForm onSubmitted={vi.fn()} />)
    expect(screen.getByRole('heading', { name: 'Оставить отзыв' })).toBeInTheDocument()
    expect(screen.getByRole('radiogroup', { name: 'Оценка *' })).toBeInTheDocument()
    expect(screen.getAllByRole('radio')).toHaveLength(5)
    expect(screen.getByRole('radio', { name: '5 из 5' })).toHaveAttribute('aria-checked', 'true')
    expect(screen.getByText(/публикуется после проверки/)).toBeInTheDocument()
  })

  it('клик по звезде фиксирует оценку и отправляет её в FormData', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ id: 18, status: 'pending' }, 201))
    vi.stubGlobal('fetch', fetchMock)

    render(<ReviewForm onSubmitted={vi.fn()} />)
    fillForm()
    fireEvent.click(screen.getByRole('radio', { name: '3 из 5' }))
    expect(screen.getByRole('radio', { name: '3 из 5' })).toHaveAttribute('aria-checked', 'true')

    fireEvent.click(screen.getByRole('button', { name: 'Отправить отзыв' }))
    await screen.findByText(/Отзыв отправлен на модерацию/)
    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect((init.body as FormData).get('rating')).toBe('3')
  })

  it('повторный клик меняет ранее выбранную оценку (не блокируется)', () => {
    render(<ReviewForm onSubmitted={vi.fn()} />)
    fireEvent.click(screen.getByRole('radio', { name: '2 из 5' }))
    fireEvent.click(screen.getByRole('radio', { name: '4 из 5' }))
    expect(screen.getByRole('radio', { name: '4 из 5' })).toHaveAttribute('aria-checked', 'true')
    expect(screen.getByRole('radio', { name: '2 из 5' })).toHaveAttribute('aria-checked', 'false')
  })

  it('hover подсвечивает звёзды слева-направо, уход возвращает выбранное', () => {
    render(<ReviewForm onSubmitted={vi.fn()} />)
    fireEvent.click(screen.getByRole('radio', { name: '2 из 5' }))
    fireEvent.mouseEnter(screen.getByRole('radio', { name: '4 из 5' }))

    expect(screen.getByRole('radio', { name: '1 из 5' })).toHaveClass('star-rating__star--filled')
    expect(screen.getByRole('radio', { name: '4 из 5' })).toHaveClass('star-rating__star--filled')
    expect(screen.getByRole('radio', { name: '5 из 5' })).not.toHaveClass('star-rating__star--filled')

    fireEvent.mouseLeave(screen.getByRole('radiogroup', { name: 'Оценка *' }))
    expect(screen.getByRole('radio', { name: '2 из 5' })).toHaveClass('star-rating__star--filled')
    expect(screen.getByRole('radio', { name: '3 из 5' })).not.toHaveClass('star-rating__star--filled')
  })

  it('клавиатура: ←/→ меняют оценку, Home/End — 1/5', () => {
    render(<ReviewForm onSubmitted={vi.fn()} />)
    const group = screen.getByRole('radiogroup', { name: 'Оценка *' })

    fireEvent.keyDown(group, { key: 'ArrowLeft' })
    expect(screen.getByRole('radio', { name: '4 из 5' })).toHaveAttribute('aria-checked', 'true')

    fireEvent.keyDown(group, { key: 'Home' })
    expect(screen.getByRole('radio', { name: '1 из 5' })).toHaveAttribute('aria-checked', 'true')

    fireEvent.keyDown(group, { key: 'End' })
    expect(screen.getByRole('radio', { name: '5 из 5' })).toHaveAttribute('aria-checked', 'true')

    fireEvent.keyDown(group, { key: 'ArrowRight' })
    expect(screen.getByRole('radio', { name: '5 из 5' })).toHaveAttribute('aria-checked', 'true')
  })

  it('успешная отправка с фото: поля и вложения сброшены, input[type=file] очищен (TASK-142)', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ id: 21, status: 'pending' }, 201))
    vi.stubGlobal('fetch', fetchMock)

    render(<ReviewForm onSubmitted={vi.fn()} />)
    fillForm()
    const fileInput = screen.getByLabelText(/Фотографии/) as HTMLInputElement
    const photo = new File([new Uint8Array([0x89, 0x50, 0x4e, 0x47])], 'photo.png', { type: 'image/png' })
    Object.defineProperty(fileInput, 'files', { value: [photo], configurable: true })
    fireEvent.change(fileInput)
    expect(screen.getByText('Выбрано файлов: 1')).toBeInTheDocument()

    // Состояние сбрасывалось и раньше; баг был в нативном input[type=file] — следим именно за ним.
    const setValue = vi.fn()
    Object.defineProperty(fileInput, 'value', { configurable: true, get: () => '', set: setValue })

    fireEvent.click(screen.getByRole('button', { name: 'Отправить отзыв' }))
    await screen.findByText(/Отзыв отправлен на модерацию/)

    expect(setValue).toHaveBeenCalledWith('')
    expect(screen.queryByText(/Выбрано файлов/)).toBeNull()
    expect(screen.getByLabelText('Имя *')).toHaveValue('')
    expect(screen.getByLabelText('Текст отзыва *')).toHaveValue('')
  })

  it('ошибка отправки: выбранные фото сохраняются (TASK-142)', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(jsonResponse({ error: { code: 'INTERNAL_ERROR', message: 'Внутренняя ошибка' } }, 500)),
    )
    render(<ReviewForm onSubmitted={vi.fn()} />)
    fillForm()
    const fileInput = screen.getByLabelText(/Фотографии/) as HTMLInputElement
    const photo = new File([new Uint8Array([0x89, 0x50, 0x4e, 0x47])], 'photo.png', { type: 'image/png' })
    Object.defineProperty(fileInput, 'files', { value: [photo], configurable: true })
    fireEvent.change(fileInput)

    fireEvent.click(screen.getByRole('button', { name: 'Отправить отзыв' }))
    await screen.findByRole('alert')

    expect(screen.getByText('Выбрано файлов: 1')).toBeInTheDocument()
    expect(screen.getByLabelText('Имя *')).toHaveValue('Анна')
  })
})

describe('демо-профиль «Москва»: подсказка телефона (D-053)', () => {
  it('без профиля плейсхолдер — BY-дефолт', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', '')
    render(<ReviewForm onSubmitted={vi.fn()} />)

    expect(screen.getByLabelText('Телефон *')).toHaveAttribute('placeholder', '+375 (__) ___-__-__')
  })

  it('в профиле moscow плейсхолдер — +7', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')
    render(<ReviewForm onSubmitted={vi.fn()} />)

    expect(screen.getByLabelText('Телефон *')).toHaveAttribute('placeholder', '+7 (___) ___-__-__')
  })
})