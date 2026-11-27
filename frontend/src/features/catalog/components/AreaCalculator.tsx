import { useState } from 'react'
import type { Product } from '../../../shared/api/types'
import { calcPreview, parseAreaInput } from '../../../shared/lib/calc'
import { formatBynFromMinor, formatQuantity, formatWeightKg } from '../../../shared/lib/money'

interface AreaCalculatorProps {
  product: Product
  /** Добавление позиции в корзину (§12); площадь передаётся как есть — ввод валидирован. */
  onAdd?: (areaM2: number) => void
}

/** Калькулятор площади: превью количества/веса/стоимости (§10). Итог считает сервер (D-004). */
export function AreaCalculator({ product, onAdd }: AreaCalculatorProps) {
  const [raw, setRaw] = useState('')
  const [added, setAdded] = useState(false)
  const inputId = `area-${product.id}`

  const areaM2 = parseAreaInput(raw)
  const preview =
    areaM2 === null
      ? null
      : calcPreview({
          areaM2,
          pcsPerM2: product.pcs_per_m2,
          weightPerM2: product.weight_per_m2,
          priceBynVatMinor: product.price_byn_vat_minor,
        })
  const isInvalid = raw.trim() !== '' && preview === null

  function handleChange(value: string): void {
    setRaw(value)
    setAdded(false)
  }

  function handleAdd(): void {
    if (areaM2 === null || !onAdd) return
    onAdd(areaM2)
    setAdded(true)
  }

  return (
    <form className="calculator" onSubmit={(event) => event.preventDefault()}>
      <label className="calculator__label" htmlFor={inputId}>
        Площадь, м²
      </label>
      <input
        id={inputId}
        className="calculator__input"
        type="text"
        inputMode="decimal"
        autoComplete="off"
        placeholder="Например, 12,5"
        value={raw}
        aria-invalid={isInvalid}
        onChange={(event) => handleChange(event.target.value)}
      />
      {isInvalid && (
        <p className="calculator__error" role="alert">
          Введите площадь больше 0 и не более 100000 м² (до 3 знаков после запятой).
        </p>
      )}
      {preview && (
        <dl className="calculator__result">
          <div>
            <dt>Количество</dt>
            <dd>≈{formatQuantity(preview.quantity)}</dd>
          </div>
          <div>
            <dt>Вес</dt>
            <dd>{formatWeightKg(preview.weightKg)}</dd>
          </div>
          <div>
            <dt>Стоимость с НДС</dt>
            <dd>{formatBynFromMinor(preview.lineTotalMinor)}</dd>
          </div>
        </dl>
      )}
      {preview && onAdd && (
        <div className="calculator__actions">
          <button type="button" className="button button--primary" onClick={handleAdd}>
            Добавить в корзину
          </button>
          {added && (
            <span className="calculator__added" role="status">
              ✓ Добавлено
            </span>
          )}
        </div>
      )}
      <p className="calculator__note">Предварительный расчёт — итог сервер пересчитает при оформлении.</p>
    </form>
  )
}