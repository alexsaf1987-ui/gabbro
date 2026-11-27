// Локальный справочник населённых пунктов (TASK-153, D-033 п.4): мгновенные подсказки
// без обращений к внешним сервисам (§13.4). Данные — статический ресурс
// frontend/public/data/settlements-by.json (сгенерирован scripts/content/build-settlements.mjs,
// источник OpenStreetMap, ODbL 1.0).

/** Запись справочника: [имя, индекс района, индекс области, lat, lon]. -1 — нет данных. */
export type SettlementRecord = [string, number, number, number, number]

export interface SettlementDataset {
  source: string
  license: string
  regions: string[]
  districts: string[]
  settlements: SettlementRecord[]
}

export interface SettlementHint {
  name: string
  district: string
  region: string
  lat: number
  lon: number
  /** Значение поля после выбора подсказки (сохраняет уже введённый префикс адреса). */
  insertValue: string
}

/** URL справочника: демо-профиль «Москва» (D-050) подставляет свой файл через
 *  `VITE_SETTLEMENTS_URL`; пусто = прежний белорусский справочник. */
export const SETTLEMENTS_URL = String(import.meta.env.VITE_SETTLEMENTS_URL ?? '').trim() || '/data/settlements-by.json'
export const HINT_LIMIT = 5
export const HINT_MIN_QUERY_LENGTH = 2

let cachedDataset: Promise<SettlementDataset | null> | null = null

export type SettlementFetcher = (url: string) => Promise<{ ok: boolean; json: () => Promise<unknown> }>

/** Нормализация строки для сравнения: NFC, регистр, ё→е, дефисы и пробелы, обрезка. */
export function normalizeHintQuery(value: string): string {
  return String(value ?? '')
    .normalize('NFC')
    .toLowerCase()
    .replace(/ё/g, 'е')
    .replace(/[-\u2010-\u2015]/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
}

/** Отделяет последнее слово адреса: подсказки ищутся по нему, префикс сохраняется при выборе. */
export function splitAddressTail(value: string): { prefix: string; token: string } {
  const trimmed = String(value ?? '').replace(/\s+$/, '')
  const index = Math.max(trimmed.lastIndexOf(' '), trimmed.lastIndexOf(','))
  return { prefix: trimmed.slice(0, index + 1), token: trimmed.slice(index + 1) }
}

function isDataset(value: unknown): value is SettlementDataset {
  if (typeof value !== 'object' || value === null) return false
  const candidate = value as Partial<SettlementDataset>
  return Array.isArray(candidate.regions) && Array.isArray(candidate.districts) && Array.isArray(candidate.settlements)
}

/**
 * Ленивая загрузка справочника: один запрос статического файла, результат кэшируется в памяти.
 * Ошибка загрузки/битый JSON → null: поле продолжает работать как раньше (без подсказок).
 */
export function loadSettlements(fetcher: SettlementFetcher = fetch): Promise<SettlementDataset | null> {
  if (cachedDataset === null) {
    cachedDataset = Promise.resolve()
      .then(() => fetcher(SETTLEMENTS_URL))
      .then((response) => (response.ok ? response.json() : null))
      .then((data) => (isDataset(data) ? data : null))
      .catch(() => null)
  }
  return cachedDataset
}

/** Сбрасывает кэш справочника (тесты). */
export function resetSettlementsCache(): void {
  cachedDataset = null
}

/** Подсказки по последнему слову адреса: префиксное совпадение, до `limit` штук. */
export function findSettlementHints(
  dataset: SettlementDataset | null,
  value: string,
  limit: number = HINT_LIMIT,
): SettlementHint[] {
  if (dataset === null) return []
  const { prefix, token } = splitAddressTail(value)
  const query = normalizeHintQuery(token)
  if (query.length < HINT_MIN_QUERY_LENGTH) return []

  const matches: SettlementHint[] = []
  for (const record of dataset.settlements) {
    const [name, districtIndex, regionIndex, lat, lon] = record
    if (!normalizeHintQuery(name).startsWith(query)) continue
    matches.push({
      name,
      district: dataset.districts[districtIndex] ?? '',
      region: dataset.regions[regionIndex] ?? '',
      lat,
      lon,
      insertValue: `${prefix}${name}`,
    })
  }

  matches.sort((a, b) => a.name.length - b.name.length || (a.name < b.name ? -1 : a.name > b.name ? 1 : 0))
  return matches.slice(0, limit)
}

/** Подпись подсказки: «Смолевичи, Смолевичский район». */
export function formatSettlementHint(hint: SettlementHint): string {
  const where = hint.district || hint.region
  return where ? `${hint.name}, ${where}` : hint.name
}
