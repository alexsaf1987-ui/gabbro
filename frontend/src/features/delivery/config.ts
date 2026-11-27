// Конфигурация доставки на фронтенде (§13.1–13.2): точка А (склад) и тайлы OSM —
// в конфигурации, а не «разбросаны по UI-коду». Значения склада — заглушка до
// GET /api/settings/public (§5.9, D-005); переопределяются через VITE_* в .env.
// Демо-профиль «Москва» (D-050): метка склада — московская (координаты придут из настроек).

import { marketValue } from '../../shared/content/market'

function envNumber(key: string, fallback: number): number {
  const raw = import.meta.env[key]
  const value = raw === undefined ? Number.NaN : Number(raw)
  return Number.isFinite(value) ? value : fallback
}

export interface WarehouseConfig {
  lat: number
  lon: number
  label: string
}

export const WAREHOUSE: WarehouseConfig = {
  lat: envNumber('VITE_WAREHOUSE_LAT', 54.2279),
  lon: envNumber('VITE_WAREHOUSE_LON', 28.505),
  label: marketValue('Склад (г. Борисов)', 'Склад (г. Москва)'),
}

/**
 * Координаты склада из настроек §5.9 (D-005/D-052): источник тот же, что у backend.
 * Невалидные/отсутствующие значения → build-time `WAREHOUSE` (fallback D-005) —
 * карта не ломается без API. Метка остаётся из рыночного профиля (D-050).
 */
export function warehouseFromSettings(settings: { lat: number; lon: number }): WarehouseConfig {
  if (!Number.isFinite(settings.lat) || !Number.isFinite(settings.lon)) return WAREHOUSE
  return { ...WAREHOUSE, lat: settings.lat, lon: settings.lon }
}

/** Тайлы OpenStreetMap (§13.1): без коммерческих ключей Google/Yandex. */
export const OSM_TILE_URL = 'https://tile.openstreetmap.org/{z}/{x}/{y}.png'

export const OSM_ATTRIBUTION =
  '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>'