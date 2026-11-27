// Тесты генератора справочника (TASK-153): фильтрация, дедупликация, детерминизм, размер.
// Генератор — scripts/content/build-settlements.mjs (Node ESM); сеть не используется.
import { describe, expect, it } from 'vitest'
// @ts-ignore — генератор вне frontend-проекта (Node ESM); контракт типизирован локально ниже.
import * as generatorModule from '../../../../../scripts/content/build-settlements.mjs'

interface RawElement {
  lat?: number
  lon?: number
  tags?: Record<string, string>
}
type SettlementRecord = [string, number, number, number, number]
interface Dataset {
  regions: string[]
  districts: string[]
  settlements: SettlementRecord[]
}
const { buildDataset, buildOverpassQuery, dedupeKey, MAX_BYTES, parseArgs, parseBbox, selectName, serializeDataset, USER_AGENT } =
  generatorModule as unknown as {
    buildDataset: (elements: RawElement[], allowedPlaces?: string[]) => Dataset
    buildOverpassQuery: (options?: { bbox?: string | number[]; places?: string[] }) => string
    dedupeKey: (value: unknown) => string
    MAX_BYTES: number
    parseArgs: (argv: string[]) => { input: string; out: string; bbox: string | number[]; ua: string; places: string[]; help: boolean }
    parseBbox: (raw: string) => number[]
    USER_AGENT: string
    selectName: (tags: Record<string, string>) => string
    serializeDataset: (dataset: Dataset) => string
  }

const RAW: RawElement[] = [
  { lat: 54.0299, lon: 28.0898, tags: { place: 'town', name: 'Смалявічы', 'name:ru': 'Смолевичи', 'addr:district': 'Смолевичский район', 'addr:region': 'Минская область' } },
  { lat: 54.0299, lon: 28.0898, tags: { place: 'town', name: 'Смолевичи', 'name:ru': 'Смолевичи', 'addr:district': 'Смолевичский район', 'addr:region': 'Минская область' } },
  { lat: 54.2279, lon: 28.505, tags: { place: 'city', name: 'Борисов', 'addr:district': 'Борисовский район', 'addr:region': 'Минская область' } },
  { lat: 53.9, lon: 27.56, tags: { place: 'hamlet', name: 'Не включаем' } },
  { lat: 0, lon: 0, tags: { place: 'village', name: '' } },
  { tags: { place: 'village', name: 'Без координат' } },
  { lat: 52.1, lon: 23.7, tags: { place: 'village', name: 'Дубликат', 'addr:district': 'Район', 'addr:region': 'Область' } },
  { lat: 52.1, lon: 23.7, tags: { place: 'village', name: 'Дубликат', 'addr:district': 'Район', 'addr:region': 'Область' } },
]

describe('build-settlements.mjs (генератор, TASK-153)', () => {
  it('выбирает русское имя, нормализует ключ дедупликации', () => {
    expect(selectName({ 'name:ru': 'Смолевичи', name: 'Смалявічы' })).toBe('Смолевичи')
    expect(selectName({ name: 'Борисов' })).toBe('Борисов')
    expect(dedupeKey('  ХАТЫ-Ёлки ')).toBe('хаты-елки')
  })

  it('фильтрует не-НП, пустые имена и координаты, убирает дубликаты', () => {
    const dataset = buildDataset(RAW)
    const names = dataset.settlements.map((record) => record[0])
    expect(names).toEqual(['Борисов', 'Дубликат', 'Смолевичи'])
    // Хамлеты, пустые имена и узлы без координат не попали.
    expect(names).not.toContain('Не включаем')
    expect(names).not.toContain('Без координат')
  })

  it('индексы районов/областей ссылаются на словари, порядок детерминирован', () => {
    const dataset = buildDataset(RAW)
    expect(dataset.regions).toEqual(['Минская область', 'Область'])
    expect(dataset.districts).toEqual(['Борисовский район', 'Район', 'Смолевичский район'])
    const смолевичи = dataset.settlements.find((record) => record[0] === 'Смолевичи')
    expect(смолевичи?.[1]).toBe(2) // Смолевичский район
    expect(смолевичи?.[2]).toBe(0) // Минская область
    expect(смолевичи?.[3]).toBe(54.0299)
  })

  it('повторный запуск даёт байт-в-байт одинаковый JSON и укладывается в лимит', () => {
    const a = serializeDataset(buildDataset(RAW))
    const b = serializeDataset(buildDataset([...RAW].reverse()))
    expect(a).toBe(b)
    expect(new TextEncoder().encode(a).length).toBeLessThan(MAX_BYTES)
  })

  it('параметры генератора (TASK-262): bbox/out/ua/places, дефолты прежние', () => {
    const defaults = parseArgs([])
    expect(defaults.out).toBe('frontend/public/data/settlements-by.json')
    expect(defaults.bbox).toBe('')
    expect(defaults.ua).toBe(USER_AGENT)
    expect(defaults.places).toEqual(['city', 'town', 'village'])
    expect(defaults.input).toBe('')
    expect(defaults.help).toBe(false)

    const custom = parseArgs([
      '--bbox=54.2,35.1,56.97,40.2',
      '--out=frontend/public/data/settlements-ru-moscow.json',
      '--ua=gabbro-demo/1.0 (+https://example.ru)',
      '--places=city,town',
    ])
    expect(custom.bbox).toEqual([54.2, 35.1, 56.97, 40.2])
    expect(custom.out).toBe('frontend/public/data/settlements-ru-moscow.json')
    expect(custom.ua).toBe('gabbro-demo/1.0 (+https://example.ru)')
    expect(custom.places).toEqual(['city', 'town'])
    expect(parseArgs(['--help']).help).toBe(true)

    expect(() => parseBbox('1,2,3')).toThrow(/4 числа/)
    expect(() => parseBbox('50,30,40,20')).toThrow(/south < north/)
    expect(() => parseBbox('100,30,110,40')).toThrow(/широты/)
    expect(() => parseArgs(['--places=hamlet'])).toThrow(/допустимы/)
  })

  it('Overpass-запрос: дефолт — area BY, с bbox — прямоугольник; places фильтруются', () => {
    const byDefault = buildOverpassQuery()
    expect(byDefault).toContain('area["ISO3166-1"="BY"][admin_level=2]')
    expect(byDefault).toContain('place~"^(city|town|village)$"')

    const withBbox = buildOverpassQuery({ bbox: [54.2, 35.1, 56.97, 40.2], places: ['city', 'town'] })
    expect(withBbox).toContain('(54.2,35.1,56.97,40.2)')
    expect(withBbox).toContain('place~"^(city|town)$"')
    expect(withBbox).not.toContain('area["ISO3166-1"]')

    // Ограничение типов НП действует и в buildDataset.
    const dataset = buildDataset(RAW, ['city', 'town'])
    expect(dataset.settlements.map((record) => record[0])).toEqual(['Борисов', 'Смолевичи'])
  })
})
