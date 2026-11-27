import { render } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { OSM_ATTRIBUTION, WAREHOUSE } from '../config'
import { DeliveryMap } from './DeliveryMap'

interface ClickEvent {
  latlng: { lat: number; lng: number }
}

const leafletState = vi.hoisted(() => ({
  center: null as [number, number] | null,
  zoom: 0,
  clickHandler: null as null | ((event: ClickEvent) => void),
  views: [] as Array<[number, number, number]>,
  fitBounds: [] as unknown[],
  removed: 0,
  prefixes: [] as string[],
  tileOptions: null as null | { attribution?: string },
  polylines: [] as Array<{ latlngs: Array<[number, number]>; options: Record<string, unknown> }>,
  polylinesRemoved: 0,
  setLatLngCalls: [] as Array<[number, number]>,
  circleMarkers: [] as Array<[number, number]>,
}))

vi.mock('leaflet', () => {
  const markerLayer = {
    addTo: vi.fn().mockReturnThis(),
    bindTooltip: vi.fn().mockReturnThis(),
    setLatLng: vi.fn((latlng: [number, number]) => {
      leafletState.setLatLngCalls.push(latlng)
      return markerLayer
    }),
  }
  const polylineLayer = {
    addTo: vi.fn().mockReturnThis(),
    remove: vi.fn(() => {
      leafletState.polylinesRemoved += 1
    }),
    getBounds: vi.fn(() => ({ bounds: true })),
  }
  const map = {
    setView: vi.fn((center: [number, number], zoom: number) => {
      leafletState.views.push([center[0], center[1], zoom])
      return map
    }),
    fitBounds: vi.fn((bounds: unknown) => {
      leafletState.fitBounds.push(bounds)
      return map
    }),
    on: vi.fn((event: string, handler: (event: ClickEvent) => void) => {
      if (event === 'click') leafletState.clickHandler = handler
      return map
    }),
    off: vi.fn(),
    remove: vi.fn(() => {
      leafletState.removed += 1
    }),
    // Control аттрибуции: префикс библиотеки отключается в DeliveryMap (TASK-115).
    attributionControl: {
      setPrefix: vi.fn((prefix: string) => {
        leafletState.prefixes.push(prefix)
        return map.attributionControl
      }),
    },
  }
  return {
    map: vi.fn((_container: unknown, options: { center: [number, number]; zoom: number }) => {
      leafletState.center = options.center
      leafletState.zoom = options.zoom
      return map
    }),
    tileLayer: vi.fn((_url: string, options: { attribution?: string }) => {
      leafletState.tileOptions = options
      return markerLayer
    }),
    circleMarker: vi.fn((latlng: [number, number]) => {
      leafletState.circleMarkers.push(latlng)
      return markerLayer
    }),
    polyline: vi.fn((latlngs: Array<[number, number]>, options: Record<string, unknown>) => {
      leafletState.polylines.push({ latlngs, options })
      return polylineLayer
    }),
  }
})

const ROUTE_GEOMETRY = '_p~iF~ps|U_ulLnnqC_mqNvxq`@'

beforeEach(() => {
  leafletState.center = null
  leafletState.zoom = 0
  leafletState.clickHandler = null
  leafletState.views = []
  leafletState.fitBounds = []
  leafletState.removed = 0
  leafletState.prefixes = []
  leafletState.tileOptions = null
  leafletState.polylines = []
  leafletState.polylinesRemoved = 0
  leafletState.setLatLngCalls = []
  leafletState.circleMarkers = []
})

describe('DeliveryMap (§13: Leaflet + OSM)', () => {
  it('центрируется на складе и передаёт клик как точку Б', () => {
    const onPick = vi.fn()
    render(<DeliveryMap destination={null} onPick={onPick} />)

    expect(leafletState.center).toEqual([WAREHOUSE.lat, WAREHOUSE.lon])
    expect(leafletState.zoom).toBe(12)

    leafletState.clickHandler?.({ latlng: { lat: 54.1, lng: 28.2 } })
    expect(onPick).toHaveBeenCalledWith(54.1, 28.2)
  })

  it('точка А — из prop warehouse (настройки §5.9), а не из build-time конфига (D-052)', () => {
    const moscow = { lat: 55.7558, lon: 37.6173, label: 'Склад (г. Москва)' }
    render(<DeliveryMap destination={null} onPick={vi.fn()} warehouse={moscow} />)

    expect(leafletState.center).toEqual([moscow.lat, moscow.lon])
    expect(leafletState.zoom).toBe(12)
    // Маркер точки А создан сразу по координатам из prop (точка Б — тем же стартовым маркером).
    expect(leafletState.circleMarkers).toContainEqual([moscow.lat, moscow.lon])
  })

  it('настройки пришли после монтирования: маркер А и центр обновляются (D-052)', () => {
    const onPick = vi.fn()
    const { rerender } = render(<DeliveryMap destination={null} onPick={onPick} />)
    expect(leafletState.center).toEqual([WAREHOUSE.lat, WAREHOUSE.lon])

    const moscow = { lat: 55.7558, lon: 37.6173, label: 'Склад (г. Москва)' }
    rerender(<DeliveryMap destination={null} onPick={onPick} warehouse={moscow} />)

    expect(leafletState.setLatLngCalls).toContainEqual([moscow.lat, moscow.lon])
    expect(leafletState.views).toContainEqual([moscow.lat, moscow.lon, 12])
  })

  it('выбранная точка Б не сбивается приходом настроек склада (D-052)', () => {
    const onPick = vi.fn()
    const destination = { lat: 55.9095, lon: 37.7339 }
    const { rerender } = render(<DeliveryMap destination={destination} onPick={onPick} />)
    const viewsBefore = leafletState.views.length

    rerender(
      <DeliveryMap
        destination={destination}
        onPick={onPick}
        warehouse={{ lat: 55.7558, lon: 37.6173, label: 'Склад (г. Москва)' }}
      />,
    )

    // Маркер склада переехал, но вид остался на выбранной точке Б.
    expect(leafletState.setLatLngCalls).toContainEqual([55.7558, 37.6173])
    expect(leafletState.views.length).toBe(viewsBefore)
  })

  it('при выборе точки Б центрируется на ней', () => {
    const onPick = vi.fn()
    const { rerender } = render(<DeliveryMap destination={null} onPick={onPick} />)

    rerender(<DeliveryMap destination={{ lat: 55, lon: 27 }} onPick={onPick} />)

    expect(leafletState.views).toContainEqual([55, 27, 13])
  })

  it('удаляет карту при размонтировании', () => {
    const onPick = vi.fn()
    const { unmount } = render(<DeliveryMap destination={null} onPick={onPick} />)

    const before = leafletState.removed
    unmount()

    expect(leafletState.removed).toBe(before + 1)
  })

  it('префикс Leaflet отключён, атрибуция «© OpenStreetMap» сохранена (TASK-115)', () => {
    const onPick = vi.fn()
    render(<DeliveryMap destination={null} onPick={onPick} />)

    expect(leafletState.prefixes).toContain('')
    expect(leafletState.tileOptions).toEqual({ attribution: OSM_ATTRIBUTION, maxZoom: 19 })
    expect(leafletState.tileOptions?.attribution).toContain('OpenStreetMap')
    expect(leafletState.tileOptions?.attribution).toContain('openstreetmap.org/copyright')
  })

  it('рисует линию маршрута при наличии геометрии (D-035)', () => {
    render(<DeliveryMap destination={{ lat: 40.7, lon: -120.95 }} routeGeometry={ROUTE_GEOMETRY} onPick={vi.fn()} />)

    expect(leafletState.polylines).toHaveLength(1)
    const [line] = leafletState.polylines
    expect(line.latlngs).toEqual([
      [38.5, -120.2],
      [40.7, -120.95],
      [43.252, -126.453],
    ])
    expect(line.options.className).toBe('delivery-map__route')
    // Маршрут показывается целиком (склад + точка Б).
    expect(leafletState.fitBounds).toHaveLength(1)
  })

  it('без геометрии линия не рисуется, карта работает', () => {
    render(<DeliveryMap destination={{ lat: 54.2, lon: 28.6 }} onPick={vi.fn()} />)

    expect(leafletState.polylines).toHaveLength(0)
    expect(leafletState.fitBounds).toHaveLength(0)
  })

  it('пустая/битая геометрия не ломает карту (линия не рисуется)', () => {
    const { rerender } = render(<DeliveryMap destination={null} routeGeometry="" onPick={vi.fn()} />)
    expect(leafletState.polylines).toHaveLength(0)

    rerender(<DeliveryMap destination={null} routeGeometry="_p~iF~ps|U_###" onPick={vi.fn()} />)
    expect(leafletState.polylines).toHaveLength(0)
  })

  it('смена геометрии заменяет линию (старая снимается)', () => {
    const onPick = vi.fn()
    const { rerender } = render(
      <DeliveryMap destination={{ lat: 40.7, lon: -120.95 }} routeGeometry={ROUTE_GEOMETRY} onPick={onPick} />,
    )

    rerender(
      <DeliveryMap destination={{ lat: 40.7, lon: -120.95 }} routeGeometry="_p~iF~ps|U_ulLnnqC" onPick={onPick} />,
    )

    expect(leafletState.polylines).toHaveLength(2)
    expect(leafletState.polylinesRemoved).toBe(1)
  })

  it('вырожденный маршрут (обе точки совпали) — линия есть, границы не подгоняются', () => {
    // Encoded polyline с двумя одинаковыми точками (54.2279, 28.5050).
    const same = encodeTestPolyline([
      [54.2279, 28.505],
      [54.2279, 28.505],
    ])
    render(<DeliveryMap destination={{ lat: 54.2279, lon: 28.505 }} routeGeometry={same} onPick={vi.fn()} />)

    expect(leafletState.polylines).toHaveLength(1)
    expect(leafletState.fitBounds).toHaveLength(0)
  })
})

// Простейший encoder для теста вырожденного маршрута (precision 5, zigzag).
function encodeTestPolyline(points: Array<[number, number]>): string {
  const encodeSigned = (value: number): string => {
    let v = value < 0 ? ~(value << 1) : value << 1
    let out = ''
    while (v >= 0x20) {
      out += String.fromCharCode((0x20 | (v & 0x1f)) + 63)
      v >>= 5
    }
    return out + String.fromCharCode(v + 63)
  }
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
