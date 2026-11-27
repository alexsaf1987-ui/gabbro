// Заглушки внешних API для E2E (D-006: детерминизм, без доступа в интернет):
//   OSRM      → http://127.0.0.1:5999  (две альтернативы: длинная 52240 м, короткая 10420 м; D-043)
//   Nominatim → http://127.0.0.1:5998  (фиксированные кандидаты по запросу)
// Сценарий «внешний API с ошибкой не даёт цену» (§40): если широта точки Б < 53,
// OSRM отвечает 500 — backend обязан вернуть 502 EXTERNAL_SERVICE_UNAVAILABLE без цены.
import http from 'node:http'

const OSRM_PORT = 5999
const NOMINATIM_PORT = 5998

const DISTANCE_METERS = 10420 // пример API.md §5.4: 10.42 км → доставка 11563, итог 2761563
// D-043: OSRM отдаёт две альтернативы, длинная (быстрейшая) — первой; backend обязан
// выбрать минимальный distance (короткую, `DISTANCE_METERS`) — e2e ловит выбор при 10,42 км.
const LONG_ALTERNATIVE_METERS = 52240

// TASK-161: encoded polyline (precision 5) — линия маршрута склад → точка Б (D-035).
function encodeSigned(value) {
  let v = value < 0 ? ~(value << 1) : value << 1
  let out = ''
  while (v >= 0x20) {
    out += String.fromCharCode((0x20 | (v & 0x1f)) + 63)
    v >>= 5
  }
  return out + String.fromCharCode(v + 63)
}

function encodePolyline(points) {
  let output = ''
  let prevLat = 0
  let prevLon = 0
  for (const [lat, lon] of points) {
    const latE5 = Math.round(lat * 1e5)
    const lonE5 = Math.round(lon * 1e5)
    output += encodeSigned(latE5 - prevLat) + encodeSigned(lonE5 - prevLon)
    prevLat = latE5
    prevLon = lonE5
  }
  return output
}

const osrm = http.createServer((req, res) => {
  if (!req.url?.startsWith('/route/v1/')) {
    res.statusCode = 404
    res.end('{}')
    return
  }
  // /route/v1/driving/28.505000,54.227900;28.654321,54.123456?overview=...
  const coordsPart = req.url.split('/route/v1/driving/')[1]?.split('?')[0] ?? ''
  const points = coordsPart.split(';').map((pair) => pair.split(',').map(Number))
  const anyLatBelow53 = points.some(([lon, lat]) => Number.isFinite(lat) && lat < 53)
  if (anyLatBelow53) {
    res.statusCode = 500
    res.setHeader('Content-Type', 'application/json')
    res.end(JSON.stringify({ message: 'stub: osrm failure for southern points' }))
    return
  }
  res.setHeader('Content-Type', 'application/json')
  // Геометрия строится по запрошенным точкам, вторая точка в URL — точка Б.
  const geometry = encodePolyline(points.map(([lon, lat]) => [lat, lon]))
  // Длинная альтернатива (первая) — с объездом через смещённую середину; короткая (вторая) — прямая.
  const [from, to] = points
  const detour = [(from[1] + to[1]) / 2 + 0.05, (from[0] + to[0]) / 2 + 0.05]
  const longGeometry = encodePolyline([from, detour, to].map(([lon, lat]) => [lat, lon]))
  res.end(
    JSON.stringify({
      code: 'Ok',
      routes: [
        { distance: LONG_ALTERNATIVE_METERS, duration: 2556, geometry: longGeometry },
        { distance: DISTANCE_METERS, duration: 2670, geometry },
      ],
    }),
  )
})

const nominatim = http.createServer((req, res) => {
  const url = new URL(req.url ?? '/', 'http://127.0.0.1')
  if (url.pathname.startsWith('/reverse')) {
    // TASK-160: обратный геокодинг. Возвращаем точку клика с адресом — порог расхождения пройден.
    const lat = Number(url.searchParams.get('lat') ?? '0')
    const lon = Number(url.searchParams.get('lon') ?? '0')
    res.setHeader('Content-Type', 'application/json')
    res.end(
      JSON.stringify({
        lat: String(lat),
        lon: String(lon),
        display_name: `Тестовая точка ${lat.toFixed(5)}, ${lon.toFixed(5)}`,
      }),
    )
    return
  }
  if (!url.pathname.startsWith('/search')) {
    res.statusCode = 404
    res.end('[]')
    return
  }
  const q = (url.searchParams.get('q') ?? '').toLowerCase()
  let items = []
  if (q.includes('чернобыль')) {
    items = [{ lat: '51.2763', lon: '30.2219', display_name: 'Чернобыль, Украина (тестовая точка)' }]
  } else if (q.includes('борисов')) {
    items = [{ lat: '54.2279', lon: '28.5050', display_name: 'г. Борисов, Минская область, Беларусь (тест)' }]
  }
  res.setHeader('Content-Type', 'application/json')
  res.end(JSON.stringify(items))
})

osrm.listen(OSRM_PORT, '127.0.0.1', () => console.log(`[stub] osrm on ${OSRM_PORT}`))
nominatim.listen(NOMINATIM_PORT, '127.0.0.1', () => console.log(`[stub] nominatim on ${NOMINATIM_PORT}`))