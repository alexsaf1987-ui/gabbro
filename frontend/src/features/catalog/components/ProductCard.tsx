import type { Product } from '../../../shared/api/types'
import { addItem } from '../../../shared/lib/cartStore'
import { formatBynFromMinor } from '../../../shared/lib/money'
import { parseSizeMm } from '../../../shared/lib/size'
import { productImagePlaceholder } from '../../../shared/content/productImages'
import { AreaCalculator } from './AreaCalculator'

interface ProductCardProps {
  product: Product
}

/** Карточка товара каталога (§8): название, размер, толщина, шт/м², кг/м², цена BYN, фото, описание. */
export function ProductCard({ product }: ProductCardProps) {
  const size = parseSizeMm(product.size_mm)
  const image = product.images.length > 0 ? product.images[0] : null

  return (
    <article className="product-card">
      <div className="product-card__media">
        <img
          className="product-card__image"
          src={image ? image.url : productImagePlaceholder(product.size_mm)}
          alt={image?.alt_text ?? product.name}
          loading="lazy"
          width={420}
          height={300}
        />
        <span className="product-card__badge">В наличии</span>
      </div>
      <div className="product-card__body">
        <h3 className="product-card__title">{product.name}</h3>
        <dl className="product-card__specs">
          <div>
            <dt>Размер</dt>
            <dd>{size ? size.label : product.size_mm}</dd>
          </div>
          {size && (
            <div>
              <dt>Толщина</dt>
              <dd>{size.thicknessMm} мм</dd>
            </div>
          )}
          <div>
            <dt>Количество на 1 м²</dt>
            <dd>≈{product.pcs_per_m2} шт</dd>
          </div>
          <div>
            <dt>Масса 1 м²</dt>
            <dd>{formatWeight(product.weight_per_m2)}</dd>
          </div>
          <div>
            <dt>Цена за 1 м² с НДС</dt>
            <dd className="product-card__price">{formatBynFromMinor(product.price_byn_vat_minor)}</dd>
          </div>
        </dl>
        <p className="product-card__description">{product.description}</p>
        <AreaCalculator product={product} onAdd={(areaM2) => addItem(product.id, areaM2)} />
      </div>
    </article>
  )
}

function formatWeight(weightPerM2: number): string {
  return `${new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 3 }).format(weightPerM2)} кг`
}