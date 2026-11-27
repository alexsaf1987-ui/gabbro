import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { useState, type ReactElement } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../shared/api/client'
import type { GeocodeResult } from '../../../shared/api/types'
import { geocodeAddress } from '../api'
import { resetSettlementsCache } from '../lib/addressHints'
import { AddressAutocomplete } from './AddressAutocomplete'

vi.mock('../api', () => ({ geocodeAddress: vi.fn() }))

const SETTLEMENTS_DATASET = {
  source: 'test',
  license: 'ODbL 1.0',
  regions: ['Минская область'],
  districts: ['Смолевичский район'],
  settlements: [['Смолевичи', 0, 0, 54.0299, 28.0898]],
}

const RESULTS: GeocodeResult[] = [
  { lat: 54.2279, lon: 28.505, display_name: 'Борисов, улица Ленина, 10, Беларусь' },
  { lat: 54.3, lon: 28.6, display_name: 'Борисов, улица Ленина, 12, Беларусь' },
]

const LONG_ADDRESS = 'ул. Комсомольская 39 Смолевичи'

function Harness({ onSelect = vi.fn() }: { onSelect?: (candidate: GeocodeResult) => void }): ReactElement {
  const [value, setValue] = useState('')
  return <AddressAutocomplete value={value} onValueChange={setValue} onSelect={onSelect} />
}

beforeEach(() => {
  resetSettlementsCache()
  // Справочник НП в тестах адреса по умолчанию недоступен (поле работает и без него).
  vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('offline')))
})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.unstubAllEnvs()
  vi.clearAllMocks()
})

describe('AddressAutocomplete (TASK-151: поиск по действию пользователя)', () => {
  it('ввод длинного адреса не делает ни одного запроса', async () => {
    vi.mocked(geocodeAddress).mockResolvedValue(RESULTS)
    render(<Harness />)
    const input = screen.getByRole('combobox')

    // Набор «по буквам»: раньше каждая буква уходила в /api/delivery/geocode (D-032).
    for (let i = 1; i <= LONG_ADDRESS.length; i += 1) {
      fireEvent.change(input, { target: { value: LONG_ADDRESS.slice(0, i) } })
    }
    await Promise.resolve()

    expect(geocodeAddress).not.toHaveBeenCalled()
    expect(screen.queryByRole('listbox')).toBeNull()
    expect(input).toHaveValue(LONG_ADDRESS)
  })

  it('кнопка «Найти» делает ровно один запрос и показывает список', async () => {
    vi.mocked(geocodeAddress).mockResolvedValue(RESULTS)
    render(<Harness />)
    const input = screen.getByRole('combobox')

    fireEvent.change(input, { target: { value: 'Борисов' } })
    fireEvent.click(screen.getByRole('button', { name: 'Найти' }))

    await waitFor(() => expect(geocodeAddress).toHaveBeenCalledTimes(1))
    expect(geocodeAddress).toHaveBeenCalledWith('Борисов', expect.any(AbortSignal))
    expect(screen.getByRole('listbox', { name: 'Варианты адреса' })).toBeInTheDocument()
    expect(screen.getAllByRole('option')).toHaveLength(RESULTS.length)
    expect(input).toHaveAttribute('aria-expanded', 'true')
    // Повторных запросов от «ожидания» не появляется.
    await Promise.resolve()
    expect(geocodeAddress).toHaveBeenCalledTimes(1)
  })

  it('Enter выполняет один поиск (нажатие по полю)', async () => {
    vi.mocked(geocodeAddress).mockResolvedValue(RESULTS)
    render(<Harness />)
    const input = screen.getByRole('combobox')

    fireEvent.change(input, { target: { value: 'Борисов' } })
    fireEvent.keyDown(input, { key: 'Enter' })

    await waitFor(() => expect(geocodeAddress).toHaveBeenCalledTimes(1))
    expect(screen.getByRole('listbox')).toBeInTheDocument()
  })

  it('минимум 3 символа: короткий запрос не уходит, кнопка недоступна', async () => {
    render(<Harness />)
    const input = screen.getByRole('combobox')

    fireEvent.change(input, { target: { value: 'Бо' } })
    fireEvent.keyDown(input, { key: 'Enter' })

    expect(geocodeAddress).not.toHaveBeenCalled()
    expect(screen.queryByRole('listbox')).toBeNull()
    expect(screen.getByRole('button', { name: 'Найти' })).toBeDisabled()
  })

  it('клавиатура: ↓/↑ двигают выбор, Enter выбирает, Esc закрывает', async () => {
    vi.mocked(geocodeAddress).mockResolvedValue(RESULTS)
    const onSelect = vi.fn()
    render(<Harness onSelect={onSelect} />)
    const input = screen.getByRole('combobox')

    fireEvent.change(input, { target: { value: 'Борисов' } })
    fireEvent.click(screen.getByRole('button', { name: 'Найти' }))
    await waitFor(() => expect(screen.getByRole('listbox')).toBeInTheDocument())

    fireEvent.keyDown(input, { key: 'ArrowDown' })
    expect(input).toHaveAttribute('aria-activedescendant', expect.stringContaining('-option-0'))
    fireEvent.keyDown(input, { key: 'ArrowDown' })
    expect(input).toHaveAttribute('aria-activedescendant', expect.stringContaining('-option-1'))
    fireEvent.keyDown(input, { key: 'ArrowUp' })
    expect(input).toHaveAttribute('aria-activedescendant', expect.stringContaining('-option-0'))

    fireEvent.keyDown(input, { key: 'Enter' })
    expect(onSelect).toHaveBeenCalledWith(RESULTS[0])
    expect(input).toHaveValue(RESULTS[0].display_name)
    expect(input).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryByRole('listbox')).toBeNull()
    // Выбор варианта не порождает новых запросов.
    expect(geocodeAddress).toHaveBeenCalledTimes(1)
  })

  it('Esc закрывает список, ввод остаётся в поле', async () => {
    vi.mocked(geocodeAddress).mockResolvedValue(RESULTS)
    render(<Harness />)
    const input = screen.getByRole('combobox')
    input.focus()

    fireEvent.change(input, { target: { value: 'Борисов' } })
    fireEvent.click(screen.getByRole('button', { name: 'Найти' }))
    await waitFor(() => expect(screen.getByRole('listbox')).toBeInTheDocument())

    fireEvent.keyDown(input, { key: 'Escape' })
    expect(screen.queryByRole('listbox')).toBeNull()
    expect(input).toHaveValue('Борисов')
    expect(input).toHaveFocus()
  })

  it('клик вне поля закрывает список', async () => {
    vi.mocked(geocodeAddress).mockResolvedValue(RESULTS)
    render(<Harness />)

    fireEvent.change(screen.getByRole('combobox'), { target: { value: 'Борисов' } })
    fireEvent.click(screen.getByRole('button', { name: 'Найти' }))
    await waitFor(() => expect(screen.getByRole('listbox')).toBeInTheDocument())

    fireEvent.mouseDown(document.body)
    expect(screen.queryByRole('listbox')).toBeNull()
  })

  it('клик по кандидату подставляет полный адрес и координаты', async () => {
    vi.mocked(geocodeAddress).mockResolvedValue(RESULTS)
    const onSelect = vi.fn()
    render(<Harness onSelect={onSelect} />)
    const input = screen.getByRole('combobox')

    fireEvent.change(input, { target: { value: 'Борисов' } })
    fireEvent.click(screen.getByRole('button', { name: 'Найти' }))
    await waitFor(() => expect(screen.getByRole('listbox')).toBeInTheDocument())
    fireEvent.click(screen.getByRole('option', { name: RESULTS[1].display_name }))

    expect(onSelect).toHaveBeenCalledWith(RESULTS[1])
    expect(input).toHaveValue(RESULTS[1].display_name)
    expect(screen.queryByRole('listbox')).toBeNull()
  })

  it('пустой результат → понятное сообщение «не найдено»', async () => {
    vi.mocked(geocodeAddress).mockResolvedValue([])
    render(<Harness />)

    fireEvent.change(screen.getByRole('combobox'), { target: { value: 'Смолевич' } })
    fireEvent.click(screen.getByRole('button', { name: 'Найти' }))

    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent('Адрес не найден'))
    expect(screen.queryByRole('listbox')).toBeNull()
  })

  it('502 Nominatim → понятное сообщение, кнопка снова активна', async () => {
    vi.mocked(geocodeAddress).mockRejectedValue(
      new ApiError('EXTERNAL_SERVICE_UNAVAILABLE', 502, 'Сервис недоступен', { service: 'nominatim' }),
    )
    render(<Harness />)

    fireEvent.change(screen.getByRole('combobox'), { target: { value: 'Борисов' } })
    fireEvent.click(screen.getByRole('button', { name: 'Найти' }))

    await waitFor(() =>
      expect(screen.getByRole('alert')).toHaveTextContent('Сервис расчёта маршрута временно недоступен'),
    )
    expect(screen.queryByRole('listbox')).toBeNull()
    expect(screen.getByRole('button', { name: 'Найти' })).toBeEnabled()
  })

  it('правка текста после поиска закрывает прежний список', async () => {
    vi.mocked(geocodeAddress).mockResolvedValue(RESULTS)
    render(<Harness />)
    const input = screen.getByRole('combobox')

    fireEvent.change(input, { target: { value: 'Борисов' } })
    fireEvent.click(screen.getByRole('button', { name: 'Найти' }))
    await waitFor(() => expect(screen.getByRole('listbox')).toBeInTheDocument())

    fireEvent.change(input, { target: { value: 'Борисов, Ленина' } })
    expect(screen.queryByRole('listbox')).toBeNull()
    expect(geocodeAddress).toHaveBeenCalledTimes(1)
  })

  it('подсказка по формату связана с полем, у поля есть класс для рамки (TASK-152)', () => {
    render(<Harness />)
    const input = screen.getByRole('combobox')

    expect(input).toHaveClass('delivery-search__input')
    expect(screen.getByPlaceholderText('Город, улица, дом')).toBe(input)
    const hint = screen.getByText(/Город, улица, дом — например: Смолевичи, Комсомольская 39/)
    expect(hint).toHaveClass('delivery-search__hint')
    expect(input).toHaveAttribute('aria-describedby', hint.id)
  })

  it('TASK-153: «Смолевич» предлагает «Смолевичи» без запроса к геокодингу', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({ ok: true, json: async () => SETTLEMENTS_DATASET }),
    )
    render(<Harness />)
    const input = screen.getByRole('combobox')

    fireEvent.focus(input)
    fireEvent.change(input, { target: { value: 'Смолевич' } })

    const option = await screen.findByRole('option', { name: 'Смолевичи, Смолевичский район' })
    expect(screen.getByRole('listbox', { name: 'Подсказки населённых пунктов' })).toBeInTheDocument()
    expect(geocodeAddress).not.toHaveBeenCalled()

    fireEvent.click(option)
    expect(input).toHaveValue('Смолевичи')
    expect(screen.queryByRole('listbox')).toBeNull()
    // Подсказка — локальная: к серверу не ходим.
    expect(geocodeAddress).not.toHaveBeenCalled()
  })

  it('TASK-153: ошибка загрузки справочника не ломает поле', async () => {
    render(<Harness />)
    const input = screen.getByRole('combobox')

    fireEvent.focus(input)
    fireEvent.change(input, { target: { value: 'Смолевич' } })

    await waitFor(() => expect(fetch).toHaveBeenCalledTimes(1))
    expect(screen.queryByRole('listbox')).toBeNull()
    expect(screen.getByRole('button', { name: 'Найти' })).toBeEnabled()
  })
})

describe('демо-профиль «Москва»: подсказка адреса (D-053)', () => {
  it('без профиля пример адреса — BY-дефолт', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', '')
    render(<Harness />)

    expect(screen.getByText(/например: Смолевичи, Комсомольская 39/)).toBeInTheDocument()
  })

  it('в профиле moscow пример адреса — реальный московский БЦ, без Смолевичей (D-054)', () => {
    vi.stubEnv('VITE_DEMO_PROFILE', 'moscow')
    render(<Harness />)

    expect(screen.getByText(/например: Москва, Пресненская набережная, 12/)).toBeInTheDocument()
    expect(screen.queryByText(/Тверская 1/)).toBeNull()
    expect(screen.queryByText(/Смолевичи, Комсомольская 39/)).toBeNull()
  })
})
