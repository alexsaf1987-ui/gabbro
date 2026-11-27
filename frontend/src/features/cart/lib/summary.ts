// Сводные итоги корзины (§12): общая площадь, количество плитки, вес и стоимость (превью).
// Считаются ТОЛЬКО по живым данным товаров (GET /api/products): товар, отсутствующий в списке
// (неактивен/удалён), в итоги не попадает — сервер его не закажет (D-004, §40).
import type { Product } from '../../../shared/api/types'
import { calcPreview, isValidArea } from '../../../shared/lib/calc'
import type { CartItem } from '../../../shared/lib/cartStore'

export interface CartSummary {
  /** Σ площадей доступных позиций, м². */
  totalAreaM2: number
  /** Σ quantity (ceil(площадь × шт/м²)) — штук. */
  totalQuantity: number
  /** Σ weight_kg позиций, кг. */
  totalWeightKg: number
  /** Σ line_total_minor позиций, копеек BYN (превью). */
  totalMinor: number
  /** Число позиций, попавших в итоги (по которым есть актуальный товар). */
  availableLines: number
}

export function summarizeCart(items: CartItem[], productsById: ReadonlyMap<number, Product>): CartSummary {
  let totalAreaM2 = 0
  let totalQuantity = 0
  let totalWeightKg = 0
  let totalMinor = 0
  let availableLines = 0

  for (const item of items) {
    const product = productsById.get(item.product_id)
    if (!product) continue
    if (!isValidArea(item.area_m2)) continue
    const preview = calcPreview({
      areaM2: item.area_m2,
      pcsPerM2: product.pcs_per_m2,
      weightPerM2: product.weight_per_m2,
      priceBynVatMinor: product.price_byn_vat_minor,
    })
    if (!preview) continue
    totalAreaM2 += item.area_m2
    totalQuantity += preview.quantity
    totalWeightKg += preview.weightKg
    totalMinor += preview.lineTotalMinor
    availableLines += 1
  }

  return { totalAreaM2, totalQuantity, totalWeightKg, totalMinor, availableLines }
}