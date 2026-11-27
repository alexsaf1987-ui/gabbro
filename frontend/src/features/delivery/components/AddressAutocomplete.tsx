import { useCallback, useEffect, useId, useRef, useState, type FormEvent, type KeyboardEvent } from 'react'
import type { GeocodeResult } from '../../../shared/api/types'
import { marketValue } from '../../../shared/content/market'
import { geocodeAddress } from '../api'
import {
  findSettlementHints,
  formatSettlementHint,
  loadSettlements,
  type SettlementDataset,
  type SettlementHint,
} from '../lib/addressHints'
import { describeDeliveryError } from '../lib/errors'

/** Минимум символов для запроса (контракт §5.10: q 3…200). */
export const AUTOCOMPLETE_MIN_QUERY_LENGTH = 3

export interface AddressAutocompleteProps {
  /** Текущее значение поля (контролируемое). */
  value: string
  onValueChange: (value: string) => void
  /** Кандидат выбран: полный адрес уже подставлен в `value`, координаты — в аргументе. */
  onSelect: (candidate: GeocodeResult) => void
  label?: string
  placeholder?: string
}

type SearchStatus = 'idle' | 'loading'

type Option =
  | { kind: 'candidate'; key: string; label: string; candidate: GeocodeResult }
  | { kind: 'hint'; key: string; label: string; hint: SettlementHint }

const LISTBOX_LABEL: Record<Option['kind'], string> = {
  candidate: 'Варианты адреса',
  hint: 'Подсказки населённых пунктов',
}

/**
 * Поле «Адрес доставки» с двумя видами подсказок (D-033):
 *  • локальные подсказки населённых пунктов (TASK-153) — мгновенно, без внешних запросов;
 *  • результаты серверного геокодинга `GET /api/delivery/geocode` (§5.10, TASK-151) — только
 *    по кнопке «Найти» или Enter (политика Nominatim запрещает автодополнение, лимит §8).
 * Комбобокс (`role=listbox/option`) с клавиатурой ↑/↓/Enter/Esc и закрытием по клику вне поля.
 * К внешним API фронтенд не ходит (§13.4).
 */
export function AddressAutocomplete({
  value,
  onValueChange,
  onSelect,
  label = 'Адрес доставки',
  placeholder = 'Город, улица, дом',
}: AddressAutocompleteProps) {
  const generatedId = useId()
  const inputId = `address-autocomplete-${generatedId}`
  const listboxId = `${inputId}-listbox`
  const hintId = `${inputId}-hint`

  const [options, setOptions] = useState<Option[]>([])
  const [open, setOpen] = useState(false)
  const [activeIndex, setActiveIndex] = useState(-1)
  const [status, setStatus] = useState<SearchStatus>('idle')
  const [message, setMessage] = useState('')

  const rootRef = useRef<HTMLDivElement | null>(null)
  const controllerRef = useRef<AbortController | null>(null)
  const requestIdRef = useRef(0)
  const datasetRef = useRef<SettlementDataset | null>(null)
  const loadStartedRef = useRef(false)
  const searchPerformedRef = useRef(false)
  const valueRef = useRef(value)

  const query = value.trim()

  /** Локальные подсказки по текущему вводу (без сети). */
  const showLocalHints = useCallback((next: string) => {
    const hints = findSettlementHints(datasetRef.current, next)
    setOptions(
      hints.map((hint, index) => ({
        kind: 'hint' as const,
        key: `hint-${hint.name}-${index}`,
        label: formatSettlementHint(hint),
        hint,
      })),
    )
    setOpen(hints.length > 0)
    setActiveIndex(-1)
  }, [])

  /** Ленивая загрузка справочника при первом обращении к полю (TASK-153). */
  const ensureSettlementsLoaded = useCallback(() => {
    if (loadStartedRef.current) return
    loadStartedRef.current = true
    void loadSettlements().then((dataset) => {
      datasetRef.current = dataset
      // Если пользователь уже что-то ввёл, пока грузился справочник, — показываем подсказки
      // (но не перекрываем уже полученные результаты геокодинга).
      if (dataset !== null && !searchPerformedRef.current && valueRef.current.trim() !== '') {
        showLocalHints(valueRef.current)
      }
    })
  }, [showLocalHints])

  const runSearch = useCallback(async (rawQuery: string) => {
    const q = rawQuery.trim()
    if (q.length < AUTOCOMPLETE_MIN_QUERY_LENGTH) return
    searchPerformedRef.current = true
    controllerRef.current?.abort()
    const controller = new AbortController()
    controllerRef.current = controller
    const requestId = requestIdRef.current + 1
    requestIdRef.current = requestId

    setStatus('loading')
    setMessage('')
    try {
      const found = await geocodeAddress(q, controller.signal)
      if (requestId !== requestIdRef.current) return
      setOptions(
        found.map((candidate, index) => ({
          kind: 'candidate' as const,
          key: `candidate-${candidate.lat},${candidate.lon},${index}`,
          label: candidate.display_name,
          candidate,
        })),
      )
      setActiveIndex(-1)
      setOpen(found.length > 0)
      setStatus('idle')
      if (found.length === 0) {
        setMessage('Адрес не найден. Уточните запрос или укажите точку на карте.')
      }
    } catch (error) {
      if (requestId !== requestIdRef.current) return
      if (error instanceof DOMException && error.name === 'AbortError') return
      setOptions([])
      setOpen(false)
      setActiveIndex(-1)
      setStatus('idle')
      setMessage(describeDeliveryError(error))
    }
  }, [])

  // Клик вне поля закрывает список.
  useEffect(() => {
    if (!open) return
    function handlePointerDown(event: MouseEvent): void {
      if (rootRef.current !== null && !rootRef.current.contains(event.target as Node)) {
        setOpen(false)
        setActiveIndex(-1)
      }
    }
    document.addEventListener('mousedown', handlePointerDown)
    return () => document.removeEventListener('mousedown', handlePointerDown)
  }, [open])

  // Размонтирование отменяет незавершённый запрос.
  useEffect(() => () => controllerRef.current?.abort(), [])

  function selectOption(option: Option): void {
    if (option.kind === 'candidate') {
      valueRef.current = option.candidate.display_name
      onValueChange(option.candidate.display_name)
      onSelect(option.candidate)
    } else {
      // Выбор локальной подсказки только дополняет текст — запрос не отправляем (TASK-153).
      valueRef.current = option.hint.insertValue
      onValueChange(option.hint.insertValue)
    }
    setOptions([])
    setOpen(false)
    setActiveIndex(-1)
    setMessage('')
    controllerRef.current?.abort()
    requestIdRef.current += 1
  }

  function handleSubmit(event: FormEvent): void {
    event.preventDefault()
    void runSearch(query)
  }

  function handleChange(next: string): void {
    // Ввод текста не запускает поиск адреса (TASK-151): только локальные подсказки.
    controllerRef.current?.abort()
    requestIdRef.current += 1
    searchPerformedRef.current = false
    valueRef.current = next
    onValueChange(next)
    setStatus('idle')
    setMessage('')
    showLocalHints(next)
  }

  function handleKeyDown(event: KeyboardEvent<HTMLInputElement>): void {
    if (event.key === 'ArrowDown') {
      if (options.length === 0) return
      event.preventDefault()
      setOpen(true)
      setActiveIndex((index) => (index + 1 >= options.length ? 0 : index + 1))
      return
    }
    if (event.key === 'ArrowUp') {
      if (options.length === 0) return
      event.preventDefault()
      setOpen(true)
      setActiveIndex((index) => (index - 1 < 0 ? options.length - 1 : index - 1))
      return
    }
    if (event.key === 'Enter') {
      // Активный вариант подтверждается; иначе Enter запускает поиск (как кнопка «Найти»).
      if (open && activeIndex >= 0 && activeIndex < options.length) {
        event.preventDefault()
        selectOption(options[activeIndex])
        return
      }
      event.preventDefault()
      void runSearch(query)
      return
    }
    if (event.key === 'Escape' && open) {
      event.preventDefault()
      setOpen(false)
      setActiveIndex(-1)
    }
  }

  const optionsLabel = options.length > 0 ? LISTBOX_LABEL[options[0].kind] : LISTBOX_LABEL.candidate

  return (
    <form className="delivery-search" onSubmit={handleSubmit} noValidate>
      <label htmlFor={inputId}>{label}</label>
      <p className="delivery-search__hint" id={hintId}>
        {marketValue(
          'Город, улица, дом — например: Смолевичи, Комсомольская 39. Затем нажмите «Найти».',
          'Город, улица, дом — например: Москва, Пресненская набережная, 12. Затем нажмите «Найти».',
        )}
      </p>
      <div className="delivery-search__row">
        <div className="address-autocomplete" ref={rootRef}>
          <input
            id={inputId}
            className="delivery-search__input"
            type="text"
            role="combobox"
            aria-expanded={open}
            aria-controls={listboxId}
            aria-autocomplete="list"
            aria-describedby={hintId}
            aria-activedescendant={open && activeIndex >= 0 ? `${inputId}-option-${activeIndex}` : undefined}
            autoComplete="off"
            value={value}
            placeholder={placeholder}
            onFocus={ensureSettlementsLoaded}
            onChange={(event) => handleChange(event.target.value)}
            onKeyDown={handleKeyDown}
          />
          {open && (
            <ul className="address-autocomplete__list" id={listboxId} role="listbox" aria-label={optionsLabel}>
              {options.map((option, index) => (
                <li
                  key={option.key}
                  id={`${inputId}-option-${index}`}
                  role="option"
                  aria-selected={index === activeIndex}
                  className="address-autocomplete__option"
                  onMouseDown={(event) => event.preventDefault()}
                  onClick={() => selectOption(option)}
                >
                  {option.label}
                </li>
              ))}
            </ul>
          )}
        </div>
        <button
          type="submit"
          className="button button--secondary"
          disabled={status === 'loading' || query.length < AUTOCOMPLETE_MIN_QUERY_LENGTH}
        >
          {status === 'loading' ? 'Поиск…' : 'Найти'}
        </button>
      </div>
      {message && (
        <p className="delivery__message" role="alert">
          {message}
        </p>
      )}
    </form>
  )
}
