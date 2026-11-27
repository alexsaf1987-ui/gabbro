#!/usr/bin/env node
// Генератор локального справочника населённых пунктов Беларуси (TASK-153, D-033 п.4).
//
// Источник — OpenStreetMap (Overpass API), лицензия ODbL 1.0. Выгрузка одноразовая:
// результат (frontend/public/data/settlements-by.json) коммитится и используется фронтендом
// для мгновенных локальных подсказок — без обращений к внешним сервисам из браузера (§13.4).
//
// Запуск:  node scripts/content/build-settlements.mjs
//          node scripts/content/build-settlements.mjs --input=tmp/settlements-raw.json
//          node scripts/content/build-settlements.mjs --out=frontend/public/data/settlements-by.json
//
// Параметры (TASK-262): --bbox=south,west,north,east (вместо area BY), --places=city,town
// (ограничение типов НП), --ua="...", --input=, --out=.
//
// В объём входят населённые пункты place=city|town|village (деревни-хамлеты не входят:
// их десятки тысяч — не помещаются в лимит 400 КБ). Скрипт детерминирован: один и тот же
// вход даёт байт-в-байт одинаковый выход (без даты/времени, сортировка по код-поинтам).
import { readFileSync, writeFileSync, mkdirSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { pathToFileURL } from 'node:url'

export const OVERPASS_URL = 'https://overpass-api.de/api/interpreter'
export const USER_AGENT = 'gabbro-settlements-builder/1.0 (+https://example.by)'
export const DEFAULT_OUT = 'frontend/public/data/settlements-by.json'
/** Жёсткий лимит размера справочника (acceptance criteria TASK-153). */
export const MAX_BYTES = 400 * 1024
export const PLACES = ['city', 'town', 'village']

/** Нормализация имени для дедупликации: NFC, ё→е, схлопывание пробелов, регистр. */
export function dedupeKey(value) {
  return String(value ?? '')
    .normalize('NFC')
    .replace(/ё/g, 'е')
    .replace(/Ё/g, 'Е')
    .replace(/\s+/g, ' ')
    .trim()
    .toLowerCase()
}

/** Имя населённого пункта: русское написание (name:ru), иначе name. */
export function selectName(tags) {
  const name = tags?.['name:ru'] ?? tags?.name
  return typeof name === 'string' ? name.trim() : ''
}

function round4(value) {
  return Number(Number(value).toFixed(4))
}

function compareStrings(a, b) {
  // Сравнение по код-поинтам — детерминировано на любой платформе (в отличие от localeCompare).
  if (a < b) return -1
  if (a > b) return 1
  return 0
}

/**
 * Строит компактный датасет из элементов Overpass.
 * Формат: { source, license, regions[], districts[], settlements[[name, districtIdx, regionIdx, lat, lon]] }.
 * districtIdx/regionIdx = -1, если адресных тегов нет.
 */
export function buildDataset(elements, allowedPlaces = PLACES) {
  const seen = new Set()
  const records = []

  for (const element of Array.isArray(elements) ? elements : []) {
    const tags = element?.tags ?? {}
    if (!allowedPlaces.includes(tags.place)) continue
    const name = selectName(tags)
    if (name === '') continue
    const lat = Number(element.lat)
    const lon = Number(element.lon)
    if (!Number.isFinite(lat) || !Number.isFinite(lon)) continue

    const district = typeof tags['addr:district'] === 'string' ? tags['addr:district'].trim() : ''
    const region = typeof tags['addr:region'] === 'string' ? tags['addr:region'].trim() : ''
    const key = `${dedupeKey(name)}|${dedupeKey(district)}|${dedupeKey(region)}`
    if (seen.has(key)) continue
    seen.add(key)
    records.push({ name, district, region, lat: round4(lat), lon: round4(lon) })
  }

  const dictionary = (values) => {
    const unique = [...new Set(values.filter((value) => value !== ''))].sort(compareStrings)
    const index = new Map(unique.map((value, i) => [value, i]))
    return { unique, index }
  }
  const districts = dictionary(records.map((record) => record.district))
  const regions = dictionary(records.map((record) => record.region))

  const settlements = records
    .map((record) => [
      record.name,
      districts.index.get(record.district) ?? -1,
      regions.index.get(record.region) ?? -1,
      record.lat,
      record.lon,
    ])
    .sort(
      (a, b) =>
        compareStrings(a[0], b[0]) || a[1] - b[1] || a[2] - b[2] || a[3] - b[3] || a[4] - b[4],
    )

  return {
    source: 'OpenStreetMap (Overpass API)',
    license: 'ODbL 1.0',
    regions: regions.unique,
    districts: districts.unique,
    settlements,
  }
}

/** Сериализует датасет детерминированно (без пробелов, фиксированный порядок ключей). */
export function serializeDataset(dataset) {
  return `${JSON.stringify(dataset)}\n`
}

/**
 * Запрос к Overpass. По умолчанию — area BY (прежнее поведение, TASK-153);
 * `bbox` (south,west,north,east) заменяет area на ограничивающий прямоугольник (TASK-262).
 */
export function buildOverpassQuery({ bbox = '', places = PLACES } = {}) {
  const placeFilter = `place~"^(${places.join('|')})$"`
  if (bbox !== '') {
    const [south, west, north, east] = bbox
    return `[out:json][timeout:240];(node[${placeFilter}]["name"](${south},${west},${north},${east}););out;`
  }
  return `[out:json][timeout:240];area["ISO3166-1"="BY"][admin_level=2]->.by;(node[${placeFilter}]["name"](area.by););out;`
}

/** Запрос к Overpass: населённые пункты (по умолчанию — Беларусь, city|town|village). */
export async function fetchSettlements(options = {}) {
  const { bbox = '', places = PLACES, userAgent = USER_AGENT, url = OVERPASS_URL } = options
  const query = buildOverpassQuery({ bbox, places })
  const response = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded', 'User-Agent': userAgent },
    body: new URLSearchParams({ data: query }),
  })
  if (!response.ok) throw new Error(`Overpass вернул HTTP ${response.status}`)
  const body = await response.json()
  return body.elements ?? []
}

/** Разбирает --bbox=south,west,north,east; ошибка при неверном формате или диапазоне. */
export function parseBbox(raw) {
  const parts = String(raw).split(',').map((value) => Number(value.trim()))
  if (parts.length !== 4 || parts.some((value) => !Number.isFinite(value))) {
    throw new Error(`--bbox: ожидается south,west,north,east (4 числа), получено «${raw}»`)
  }
  const [south, west, north, east] = parts
  if (south < -90 || south > 90 || north < -90 || north > 90) {
    throw new Error('--bbox: широты должны быть в диапазоне −90…90')
  }
  if (west < -180 || west > 180 || east < -180 || east > 180) {
    throw new Error('--bbox: долготы должны быть в диапазоне −180…180')
  }
  if (south >= north || west >= east) {
    throw new Error('--bbox: границы должны быть south < north и west < east')
  }
  return parts
}

export function parseArgs(argv) {
  const args = { input: '', out: DEFAULT_OUT, bbox: '', ua: USER_AGENT, places: PLACES, help: false }
  for (const arg of argv) {
    if (arg === '--help' || arg === '-h') args.help = true
    else if (arg.startsWith('--input=')) args.input = arg.slice('--input='.length)
    else if (arg.startsWith('--out=')) args.out = arg.slice('--out='.length)
    else if (arg.startsWith('--bbox=')) args.bbox = parseBbox(arg.slice('--bbox='.length))
    else if (arg.startsWith('--ua=')) args.ua = arg.slice('--ua='.length)
    else if (arg.startsWith('--places=')) {
      const places = arg
        .slice('--places='.length)
        .split(',')
        .map((value) => value.trim())
        .filter(Boolean)
      if (places.length === 0 || places.some((place) => !PLACES.includes(place))) {
        throw new Error(`--places: допустимы ${PLACES.join(',')}, получено «${arg}»`)
      }
      args.places = places
    }
  }
  return args
}

function usage() {
  return `
Генератор справочника населённых пунктов (Overpass API, ODbL 1.0).

Использование: node scripts/content/build-settlements.mjs [опции]

Опции:
  --input=FILE            готовый ответ Overpass (без сети)
  --out=FILE              куда записать JSON (по умолчанию ${DEFAULT_OUT})
  --bbox=S,W,N,E          ограничивающий прямоугольник вместо area BY
  --places=city,town      типы НП (по умолчанию ${PLACES.join(',')})
  --ua="..."              User-Agent для Overpass
  -h, --help              эта справка
`
}

async function main() {
  const args = parseArgs(process.argv.slice(2))
  if (args.help) {
    console.log(usage())
    return
  }
  const elements = args.input
    ? JSON.parse(readFileSync(args.input, 'utf8')).elements
    : await fetchSettlements({ bbox: args.bbox, places: args.places, userAgent: args.ua })
  const dataset = buildDataset(elements, args.places)
  const json = serializeDataset(dataset)
  const bytes = Buffer.byteLength(json, 'utf8')
  if (bytes > MAX_BYTES) {
    throw new Error(`Справочник ${bytes} байт превышает лимит ${MAX_BYTES} (TASK-153)`)
  }
  const out = resolve(process.cwd(), args.out)
  mkdirSync(dirname(out), { recursive: true })
  writeFileSync(out, json)
  console.log(
    `settlements: ${dataset.settlements.length} НП, районов ${dataset.districts.length}, ` +
      `областей ${dataset.regions.length}, ${bytes} байт → ${args.out}`,
  )
}

// Запуск только как CLI (при импорте из тестов сеть не трогается).
if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main().catch((error) => {
    console.error(error)
    process.exitCode = 1
  })
}
