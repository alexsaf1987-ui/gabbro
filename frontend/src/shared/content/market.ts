// Рыночный профиль демо-стенда (D-050, Этап 28): build-time `VITE_DEMO_PROFILE`.
//
// Пустое значение = обычный сайт (Беларусь, «BYN») — поведение байт-в-байт прежнее.
// Значение `moscow` = временный демо-профиль для показа стенда: отображение «как для
// Москвы» — валюта «₽», тексты «Москва/Московская область», баннер «тестовый сайт»,
// `noindex`, справочник адресов Москвы/МО (VITE_SETTLEMENTS_URL).
//
// Границы (D-050): это ТОЛЬКО представление. Деньги остаются minor units по D-003/D-039
// (те же числа), контакты/склад меняются настройками демо-БД (seed-оверрайды, TASK-261),
// BY-варианты контента сохраняются в коде и остаются дефолтом — откат = выпуск без профиля.
//
// Значение окружения читается при каждом вызове (как в `shared/lib/metrica.ts`), поэтому
// профиль тестируется через `vi.stubEnv` без перезагрузки модуля.

export type MarketProfile = 'by' | 'moscow'

/** Активный рыночный профиль: 'moscow' только при явном VITE_DEMO_PROFILE=moscow. */
export function marketProfile(): MarketProfile {
  return String(import.meta.env.VITE_DEMO_PROFILE ?? '').trim().toLowerCase() === 'moscow' ? 'moscow' : 'by'
}

/** Демо-профиль «Москва» включён. */
export function isMoscowDemo(): boolean {
  return marketProfile() === 'moscow'
}

/** Суффикс денег для отображения: ' BYN' (обычный) или ' ₽' (демо-профиль). Числа не меняются. */
export function moneySuffix(): string {
  return isMoscowDemo() ? ' ₽' : ' BYN'
}

/** Подпись валюты для форм/ошибок админки: 'BYN' или '₽'. */
export function currencyLabel(): string {
  return isMoscowDemo() ? '₽' : 'BYN'
}

/**
 * Замена BY-географии на Москву/Московскую область в текстах §7-модулей.
 * Пары применяются по порядку (длинные фразы — первыми), регистр исходных строк сохраняется.
 */
const MOSCOW_REPLACEMENTS: ReadonlyArray<readonly [from: string, to: string]> = [
  ['по всей Беларуси', 'по Москве и Московской области'],
  ['всю Беларусь', 'Москву и Московскую область'],
  ['по Беларуси', 'по Москве и Московской области'],
  ['в Беларуси', 'в Москве и Московской области'],
  ['Беларуси', 'Москве и Московской области'],
  ['Беларусь', 'Москва и Московская область'],
  ['в Борисове', 'в Москве'],
  ['г. Борисов', 'г. Москва'],
  ['Борисов', 'Москва'],
  ['республики', 'Московской области'],
  ['республике', 'Московской области'],
  ['Республики', 'Московской области'],
  ['Республика', 'Московская область'],
]

/** Переводит строку контента в «московский» вид; вне демо-профиля возвращает её без изменений. */
export function marketText(text: string): string {
  if (!isMoscowDemo()) return text
  let result = text
  for (const [from, to] of MOSCOW_REPLACEMENTS) {
    result = result.split(from).join(to)
  }
  return result
}

/** Значение, зависящее от профиля: BY-вариант — дефолт, moscow-вариант — только на демо. */
export function marketValue<T>(byValue: T, moscowValue: T): T {
  return isMoscowDemo() ? moscowValue : byValue
}

function deepMap(value: unknown): unknown {
  if (typeof value === 'string') return marketText(value)
  if (Array.isArray(value)) return value.map(deepMap)
  if (typeof value === 'object' && value !== null) {
    return Object.fromEntries(Object.entries(value as Record<string, unknown>).map(([key, item]) => [key, deepMap(item)]))
  }
  return value
}

/**
 * Рекурсивно переводит все строки значения в «московский» вид (вне демо-профиля — без
 * изменений и копий). Для контентных модулей §7: тексты остаются данными, а перевод
 * географии живёт в одном месте.
 */
export function marketDeep<T>(value: T): T {
  if (!isMoscowDemo()) return value
  return deepMap(value) as T
}

/** Содержимое `<meta name="robots">`: в демо-профиле сайт закрыт от индексации. */
export function robotsContent(): string {
  return isMoscowDemo() ? 'noindex, nofollow' : 'index, follow'
}

/** Текст баннера демо-стенда (D-050 решение 5). */
export const DEMO_BANNER_TEXT = 'Тестовый демонстрационный сайт: заказы не выполняются, оплата не принимается'
