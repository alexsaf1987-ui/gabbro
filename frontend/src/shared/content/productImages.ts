// Фото-заглушки каталога (§44, D-047): реальные снимки габбро-диабаза по типоразмеру
// товара. Это seed-иллюстрации — загруженное в админке фото товара (D-018) всегда
// приоритетнее фолбэка; чтобы заменить картинку, достаточно поменять ассет или запись здесь.
// Демо-профиль «Москва» (D-053, Этап 30): все карточки каталога показывают единый снимок
// владельца (`gabbro-demo.jpg`); вне профиля поведение прежнее (D-047).

import { isMoscowDemo } from './market'

/** Последний фолбэк, если для типоразмера нет фото (новый/неизвестный размер). */
export const fallbackProductImage = '/images/texture.svg'

/** Единое фото карточек каталога в демо-профиле «Москва» (D-053). */
export const demoCatalogImage = '/images/gabbro-demo.jpg'

/** Фото-заглушка по `size_mm` товара (например, `80x80x50`). */
const placeholderBySize: Record<string, string> = {
  '80x80x50': '/images/gabbro-tiles.jpg',
  '80x80x80': '/images/gabbro-setts.jpg',
  '100x100x50': '/images/gabbro-paving.jpg',
  '100x100x100': '/images/gabbro-setts.jpg',
}

/**
 * Возвращает путь фото-заглушки для карточки товара: в демо-профиле «Москва» — единый
 * снимок для любого размера, иначе — фото по типоразмеру или общий фолбэк.
 */
export function productImagePlaceholder(sizeMm: string | null | undefined): string {
  if (isMoscowDemo()) return demoCatalogImage
  if (!sizeMm) return fallbackProductImage
  return placeholderBySize[sizeMm] ?? fallbackProductImage
}
