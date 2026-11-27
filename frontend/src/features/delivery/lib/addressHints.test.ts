import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  findSettlementHints,
  formatSettlementHint,
  loadSettlements,
  normalizeHintQuery,
  resetSettlementsCache,
  splitAddressTail,
  type SettlementDataset,
} from './addressHints'

const DATASET: SettlementDataset = {
  source: 'test',
  license: 'ODbL 1.0',
  regions: ['Минская область'],
  districts: ['Смолевичский район'],
  settlements: [
    ['Смолевичи', 0, 0, 54.0299, 28.0898],
    ['Смолевич', -1, 0, 54.1, 28.1],
    ['Борисов', 0, 0, 54.2279, 28.505],
    ['Солигорск', -1, 0, 52.79, 27.54],
  ],
}

const MOSCOW_DATASET_MODULES = import.meta.glob<{ default: SettlementDataset }>(
  '../../../../public/data/settlements-ru-moscow.json',
  { eager: true },
)

beforeEach(() => {
  resetSettlementsCache()
})

afterEach(() => {
  vi.unstubAllEnvs()
})

describe('addressHints (TASK-153: локальный справочник)', () => {
  it('реальный датасет Москвы/МО (TASK-262): схема валидна, подсказки работают', () => {
    // Реальный файл из public/ импортируется через Vite (без Node-типов в tsconfig.app).
    const dataset = Object.values(MOSCOW_DATASET_MODULES)[0]?.default
    expect(dataset).toBeDefined()
    if (!dataset) return

    expect(new TextEncoder().encode(JSON.stringify(dataset)).length).toBeLessThanOrEqual(400 * 1024)
    expect(dataset.regions).toContain('Московская область')
    expect(dataset.settlements.length).toBeGreaterThan(1000)
    expect(dataset.districts.length).toBeGreaterThan(0)
    for (const record of dataset.settlements) {
      expect(record[1]).toBeGreaterThanOrEqual(-1)
      expect(record[1]).toBeLessThan(dataset.districts.length)
      expect(record[2]).toBeGreaterThanOrEqual(-1)
      expect(record[2]).toBeLessThan(dataset.regions.length)
    }

    expect(findSettlementHints(dataset, 'Мыти').map((hint) => hint.name)).toContain('Мытищи')
    expect(findSettlementHints(dataset, 'Химк').map((hint) => hint.name)).toContain('Химки')
    expect(findSettlementHints(dataset, 'Балаших').map((hint) => hint.name)).toContain('Балашиха')
    expect(findSettlementHints(dataset, 'Москв').map((hint) => hint.name)).toContain('Москва')
  })

  it('URL справочника — из VITE_SETTLEMENTS_URL; дефолт — BY-файл (D-050)', async () => {
    vi.stubEnv('VITE_SETTLEMENTS_URL', '')
    vi.resetModules()
    const byDefault = await import('./addressHints')
    expect(byDefault.SETTLEMENTS_URL).toBe('/data/settlements-by.json')

    vi.stubEnv('VITE_SETTLEMENTS_URL', '/data/settlements-ru-moscow.json')
    vi.resetModules()
    const moscow = await import('./addressHints')
    expect(moscow.SETTLEMENTS_URL).toBe('/data/settlements-ru-moscow.json')
  })

  it('нормализация строки: регистр, ё/е, пробелы и дефисы', () => {
    expect(normalizeHintQuery('  СмОлЕвичи ')).toBe('смолевичи')
    expect(normalizeHintQuery('Хаты-Ёлки')).toBe('хаты елки')
    expect(normalizeHintQuery('Берёза   Ёльня')).toBe('береза ельня')
    expect(normalizeHintQuery('')).toBe('')
  })

  it('splitAddressTail: последнее слово подсказки, префикс сохраняется', () => {
    expect(splitAddressTail('Смолевич')).toEqual({ prefix: '', token: 'Смолевич' })
    expect(splitAddressTail('ул. Комсомольская 39 Смолевич')).toEqual({
      prefix: 'ул. Комсомольская 39 ',
      token: 'Смолевич',
    })
    expect(splitAddressTail('Смолевичи, Комс')).toEqual({ prefix: 'Смолевичи, ', token: 'Комс' })
  })

  it('префиксный поиск: «Смолевич» предлагает «Смолевичи» (и «Смолевич»)', () => {
    const hints = findSettlementHints(DATASET, 'Смолевич')
    expect(hints.map((hint) => hint.name)).toEqual(['Смолевич', 'Смолевичи'])
    expect(formatSettlementHint(hints[1])).toBe('Смолевичи, Смолевичский район')
  })

  it('выбор подсказки сохраняет введённый префикс адреса', () => {
    const hint = findSettlementHints(DATASET, 'ул. Комсомольская 39 Смолевич').find(
      (candidate) => candidate.name === 'Смолевичи',
    )
    expect(hint).toBeDefined()
    expect(hint?.insertValue).toBe('ул. Комсомольская 39 Смолевичи')
    expect(hint?.lat).toBe(54.0299)
  })

  it('лимит подсказок и пустой/короткий запрос', () => {
    const many: SettlementDataset = {
      ...DATASET,
      settlements: Array.from({ length: 9 }, (_, i) => [`Тест${i}`, -1, -1, 54, 28]),
    }
    expect(findSettlementHints(many, 'Тест')).toHaveLength(5)
    expect(findSettlementHints(DATASET, 'С')).toEqual([])
    expect(findSettlementHints(DATASET, '')).toEqual([])
    expect(findSettlementHints(null, 'Смолевич')).toEqual([])
  })

  it('загрузка справочника ленивая: один запрос, дальше кэш', async () => {
    const fetcher = vi.fn().mockResolvedValue({ ok: true, json: async () => DATASET })
    const first = await loadSettlements(fetcher)
    const second = await loadSettlements(fetcher)
    expect(first?.settlements).toHaveLength(4)
    expect(second).toBe(first)
    expect(fetcher).toHaveBeenCalledTimes(1)
  })

  it('ошибка загрузки/битый формат → null, без исключения', async () => {
    const failing = vi.fn().mockRejectedValue(new Error('offline'))
    expect(await loadSettlements(failing)).toBeNull()

    resetSettlementsCache()
    const badBody = vi.fn().mockResolvedValue({ ok: true, json: async () => ({ nope: true }) })
    expect(await loadSettlements(badBody)).toBeNull()

    resetSettlementsCache()
    const http500 = vi.fn().mockResolvedValue({ ok: false, json: async () => ({}) })
    expect(await loadSettlements(http500)).toBeNull()
  })
})
