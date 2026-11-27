import { fireEvent, render, screen, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { Product } from '../../../shared/api/types'
import { CartLine } from './CartLine'

const PRODUCT: Product = {
  id: 1,
  name: 'Плитка 80×80×50',
  size_mm: '80x80x50',
  pcs_per_m2: 121,
  weight_per_m2: 123,
  price_byn_minor: 220000,
  price_byn_vat_minor: 242000,
  description: 'Описание',
  images: [],
}

const ITEM = { product_id: 1, area_m2: 12.5 }

function renderLine(item = ITEM) {
  const onAreaChange = vi.fn()
  const onRemove = vi.fn()
  render(<CartLine item={item} product={PRODUCT} onAreaChange={onAreaChange} onRemove={onRemove} />)
  return { onAreaChange, onRemove }
}

function qtyBlock(): HTMLElement {
  const block = screen.getByText('Количество (справочно)').closest('.cart-line__qty')
  if (!block) throw new Error('блок справочного количества не найден')
  return block as HTMLElement
}

describe('CartLine — м² — единица продажи, штуки справочно (D-046, D-009/D-013)', () => {
  it('цена покупателя — с НДС (D-039): 2 420,00 BYN за м², превью 30 250,00 BYN', () => {
    renderLine()

    expect(screen.getByText(/2\s*420,00 BYN за м² с НДС/)).toBeInTheDocument()
    expect(screen.getByText(/30\s*250,00 BYN/)).toBeInTheDocument()
    // Цена без НДС (2 200,00) на публичной странице не показывается.
    expect(screen.queryByText(/2\s*200,00 BYN/)).not.toBeInTheDocument()
  })

  it('характеристика ≈121 шт/м² и справочное ≈1 513 шт (ceil от площади 12,5 м²)', () => {
    renderLine()

    expect(screen.getByText(/≈121 шт\/м²/)).toBeInTheDocument()
    expect(within(qtyBlock()).getByText(/≈1\s*513\s*шт/)).toBeInTheDocument()
  })

  it('степпера штук нет — количество напрямую не редактируется (D-046)', () => {
    renderLine()

    expect(screen.queryByRole('button', { name: 'Увеличить количество' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Уменьшить количество' })).not.toBeInTheDocument()
    expect(screen.queryByRole('group', { name: `Количество: ${PRODUCT.name}` })).not.toBeInTheDocument()
    // Единственное поле ввода — площадь (плюс кнопка удаления).
    expect(screen.getAllByRole('textbox')).toHaveLength(1)
  })

  it('ручной ввод площади синхронизирует справочное количество (ceil) и store', () => {
    const { onAreaChange } = renderLine()

    fireEvent.change(screen.getByLabelText('Площадь, м²'), { target: { value: '10' } })

    expect(onAreaChange).toHaveBeenCalledWith(1, 10)
    expect(within(qtyBlock()).getByText(/≈1\s*210\s*шт/)).toBeInTheDocument()
  })

  it('«Удалить» у позиции удаляет только её (onRemove с product_id)', () => {
    const { onRemove } = renderLine()

    fireEvent.click(screen.getByRole('button', { name: 'Удалить' }))

    expect(onRemove).toHaveBeenCalledWith(1)
  })
})
