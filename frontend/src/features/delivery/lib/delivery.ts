// Чистые помощники доставки: валидация координат и форматирование расстояния.
// Стоимость на клиенте НЕ считается — только отображение чисел, пришедших с сервера (§13.4, D-004).

export interface LatLon {
  lat: number
  lon: number
}

/** Максимальное расхождение между точкой клика и найденным адресом (D-034):
 *  в поле Nominatim возвращает ближайший дом в километрах — такой адрес не подставляем. */
export const REVERSE_MAX_DISTANCE_M = 1000

/** Расстояние между двумя точками по большому кругу (гаверсинус), метры. */
export function distanceMeters(from: LatLon, to: LatLon): number {
  const earthRadiusM = 6371000
  const toRad = (degrees: number): number => (degrees * Math.PI) / 180
  const dLat = toRad(to.lat - from.lat)
  const dLon = toRad(to.lon - from.lon)
  const h =
    Math.sin(dLat / 2) ** 2 +
    Math.cos(toRad(from.lat)) * Math.cos(toRad(to.lat)) * Math.sin(dLon / 2) ** 2
  return 2 * earthRadiusM * Math.asin(Math.sqrt(h))
}

/** Адрес из reverse можно подставлять, только если он рядом с точкой клика (D-034). */
export function isReverseResultUsable(requested: LatLon, result: LatLon): boolean {
  return distanceMeters(requested, result) <= REVERSE_MAX_DISTANCE_M
}

/** Координаты конечны и в диапазонах API.md §9: lat −90…90, lon −180…180. */
export function isValidCoordinates(lat: number, lon: number): boolean {
  return (
    Number.isFinite(lat) &&
    Number.isFinite(lon) &&
    lat >= -90 &&
    lat <= 90 &&
    lon >= -180 &&
    lon <= 180
  )
}

/** «10,42 км» — расстояние приходит с сервера (уже округлено half-up, §4). */
export function formatDistanceKm(distanceKm: number): string {
  return `${new Intl.NumberFormat('ru-RU', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(distanceKm)} км`
}

/** Название точки Б для подписи на карте. */
export function formatDestination(destination: LatLon): string {
  return `${destination.lat.toFixed(5)}, ${destination.lon.toFixed(5)}`
}

/** Декодирует encoded polyline (Google/OSRM, D-035) в точки.
 *  precision — знаков после запятой (OSRM `geometries=polyline` отдаёт 5).
 *  Пустая строка или битые данные → [] — линию в таком случае не рисуем. */
export function decodePolyline(encoded: string, precision = 5): LatLon[] {
  const factor = 10 ** precision
  const points: LatLon[] = []
  let index = 0
  let lat = 0
  let lon = 0

  // Одно значение формы: последовательность 5-битных групп (zigzag-кодирование).
  const nextDelta = (): number | null => {
    let result = 0
    let shift = 0
    let byte: number
    do {
      if (index >= encoded.length) return null
      byte = encoded.charCodeAt(index++) - 63
      if (byte < 0 || byte > 0x3f) return null
      result += (byte & 0x1f) * 2 ** shift
      shift += 5
    } while (byte >= 0x20)
    return result % 2 === 1 ? -((result + 1) / 2) : result / 2
  }

  while (index < encoded.length) {
    const deltaLat = nextDelta()
    const deltaLon = nextDelta()
    if (deltaLat === null || deltaLon === null) return []
    lat += deltaLat
    lon += deltaLon
    points.push({ lat: lat / factor, lon: lon / factor })
  }
  return points
}