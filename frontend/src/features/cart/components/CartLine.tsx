import { useState } from 'react'
import type { Product } from '../../../shared/api/types'
import { calcPreview, calcQuantity, parseAreaInput } from '../../../shared/lib/calc'
import type { CartItem } from '../../../shared/lib/cartStore'
import { formatBynFromMinor, formatQuantity, formatWeightKg } from '../../../shared/lib/money'
import { parseSizeMm } from '../../../shared/lib/size'

interface CartLineProps {
  item: CartItem
  product: Product
  onAreaChange: (productId: number, areaM2: number) => void
  onRemove: (productId: number) => void
}

function formatAreaForInput(areaM2: number): string {
  return String(areaM2).replace('.', ',')
}

/** Строка корзины (D-046): площадь (единственное редактируемое поле), справочное
 *  количество штук от метража, превью веса/стоимости §4, удаление позиции (§12). */
export function CartLine({ item, product, onAreaChange, onRemove }: CartLineProps) {
  const [raw, setRaw] = useState(formatAreaForInput(item.area_m2))

  const areaM2 = parseAreaInput(raw)
  const isInvalid = raw.trim() !== '' && areaM2 === null
  const preview =
    areaM2 === null
      ? null
      : calcPreview({
          areaM2,
          pcsPerM2: product.pcs_per_m2,
          weightPerM2: product.weight_per_m2,
          priceBynVatMinor: product.price_byn_vat_minor,
        })
  const size = parseSizeMm(product.size_mm)

  // Количество — производное от площади (D-009/D-013) и справочная величина (D-046):
  // м² — единица продажи, штуки напрямую не редактируются.
  const quantity = preview?.quantity ?? calcQuantity(item.area_m2, product.pcs_per_m2)

  function handleChange(value: string): void {
    setRaw(value)
    const parsed = parseAreaInput(value)
    if (parsed !== null && parsed !== item.area_m2) {
      onAreaChange(item.product_id, parsed)
    }
  }

  function handleBlur(): void {
    if (parseAreaInput(raw) === null) setRaw(formatAreaForInput(item.area_m2))
  }

  return (
    <div className="cart-line">
      <div className="cart-line__info">
        <h3 className="cart-line__title">{product.name}</h3>
        <p className="cart-line__meta">
          {size ? size.label : product.size_mm} · ≈{product.pcs_per_m2} шт/м² · {formatWeightKg(product.weight_per_m2)}{' '}
          за м² · {formatBynFromMinor(product.price_byn_vat_minor)} за м² с НДС
        </p>
      </div>
      <div className="cart-line__area">
        <label className="cart-line__label" htmlFor={`cart-area-${item.product_id}`}>
          Площадь, м²
        </label>
        <input
          id={`cart-area-${item.product_id}`}
          className="cart-line__input"
          type="text"
          inputMode="decimal"
          autoComplete="off"
          value={raw}
          aria-invalid={isInvalid}
          onChange={(event) => handleChange(event.target.value)}
          onBlur={handleBlur}
        />
        {isInvalid && (
          <p className="cart-line__error" role="alert">
            Площадь: больше 0, не более 100000 м², до 3 знаков.
          </p>
        )}
        <div className="cart-line__qty">
          <span className="cart-line__qty-label">Количество (справочно)</span>
          <output className="cart-line__qty-value" aria-live="polite">
            ≈{formatQuantity(quantity)}
          </output>
        </div>
      </div>
      <div className="cart-line__values">
        {preview && (
          <>
            <span>{formatWeightKg(preview.weightKg)}</span>
            <span className="cart-line__total">{formatBynFromMinor(preview.lineTotalMinor)}</span>
          </>
        )}
      </div>
      <button
        type="button"
        className="button button--secondary cart-line__remove"
        onClick={() => onRemove(item.product_id)}
      >
        Удалить
      </button>
    </div>
  )
}