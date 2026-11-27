import { useEffect, useRef } from 'react'
import * as L from 'leaflet'
import 'leaflet/dist/leaflet.css'
import { OSM_ATTRIBUTION, OSM_TILE_URL, WAREHOUSE, type WarehouseConfig } from '../config'
import { decodePolyline, type LatLon } from '../lib/delivery'

export interface DeliveryMapProps {
  /** Выбранная точка Б; null — ещё не выбрана. */
  destination: LatLon | null
  /** Геометрия маршрута склад → точка Б (encoded polyline, §5.4/D-035); null/пусто — линии нет. */
  routeGeometry?: string | null
  /** Клик по карте задаёт точку Б (§13.3). */
  onPick: (lat: number, lon: number) => void
  /** Точка А — координаты склада из настроек §5.9 (D-052); без prop — build-time WAREHOUSE (D-005). */
  warehouse?: WarehouseConfig
}

/** Карта Leaflet/OSM (§13): точка А (склад — настройки §5.9, fallback конфиг), точка Б (клик
 *  пользователя) и линия маршрута после серверного расчёта (D-035). Карта только выбирает
 *  координаты — расстояние/стоимость считает сервер (§13.4), геометрия приходит в ответе §5.4. */
export function DeliveryMap({ destination, routeGeometry, onPick, warehouse = WAREHOUSE }: DeliveryMapProps) {
  const containerRef = useRef<HTMLDivElement | null>(null)
  const mapRef = useRef<L.Map | null>(null)
  const destinationMarkerRef = useRef<L.CircleMarker | null>(null)
  const warehouseMarkerRef = useRef<L.CircleMarker | null>(null)
  const routeLineRef = useRef<L.Polyline | null>(null)
  const onPickRef = useRef(onPick)
  // Уже применённые координаты склада: эффект ниже реагирует только на реальную смену prop
  // (настройки приходят асинхронно после монтирования), не дублируя setView на старте.
  const appliedWarehouseRef = useRef(`${warehouse.lat},${warehouse.lon}`)

  useEffect(() => {
    onPickRef.current = onPick
  }, [onPick])

  useEffect(() => {
    const container = containerRef.current
    if (!container) return

    const map = L.map(container, { center: [warehouse.lat, warehouse.lon], zoom: 12 })
    // TASK-115: убираем браузерный префикс библиотеки («Leaflet»/логотип) — он не обязателен;
    // атрибуция «© OpenStreetMap» остаётся (лицензия ODbL, §13.1/D-006).
    map.attributionControl.setPrefix('')
    mapRef.current = map

    L.tileLayer(OSM_TILE_URL, { attribution: OSM_ATTRIBUTION, maxZoom: 19 }).addTo(map)
    warehouseMarkerRef.current = L.circleMarker([warehouse.lat, warehouse.lon], {
      radius: 9,
      color: '#7a4f00',
      fillColor: '#c8791e',
      fillOpacity: 1,
    })
      .addTo(map)
      .bindTooltip(warehouse.label)

    const destinationMarker = L.circleMarker([warehouse.lat, warehouse.lon], {
      radius: 9,
      color: '#083b73',
      fillColor: '#1073c6',
      fillOpacity: 1,
    })
    destinationMarker.addTo(map)
    destinationMarkerRef.current = destinationMarker

    const handleClick = (event: L.LeafletMouseEvent) => {
      onPickRef.current(event.latlng.lat, event.latlng.lng)
    }
    map.on('click', handleClick)

    return () => {
      map.off('click', handleClick)
      map.remove()
      mapRef.current = null
      destinationMarkerRef.current = null
      warehouseMarkerRef.current = null
      routeLineRef.current = null
    }
  }, [])

  // D-052: координаты склада из настроек §5.9 приходят после первого рендера — переносим
  // точку А и (пока точка Б не выбрана) центр карты. Если пользователь уже выбрал точку Б,
  // вид не меняем — маркер склада просто встаёт на актуальное место.
  useEffect(() => {
    const key = `${warehouse.lat},${warehouse.lon}`
    if (key === appliedWarehouseRef.current) return
    appliedWarehouseRef.current = key

    warehouseMarkerRef.current?.setLatLng([warehouse.lat, warehouse.lon])
    if (!destination) {
      destinationMarkerRef.current?.setLatLng([warehouse.lat, warehouse.lon])
      mapRef.current?.setView([warehouse.lat, warehouse.lon], 12)
    }
  }, [warehouse.lat, warehouse.lon, destination])

  useEffect(() => {
    if (!destination) return
    destinationMarkerRef.current?.setLatLng([destination.lat, destination.lon])
    mapRef.current?.setView([destination.lat, destination.lon], 13)
  }, [destination])

  // Линия маршрута (D-035): появляется/обновляется вместе с расчётом, снимается при смене точки.
  // Пустая/битая геометрия → линия не рисуется, остальной UI не страдает.
  useEffect(() => {
    routeLineRef.current?.remove()
    routeLineRef.current = null

    const map = mapRef.current
    if (!map || !routeGeometry) return

    const points = decodePolyline(routeGeometry)
    if (points.length < 2) return

    const line = L.polyline(
      points.map((point) => [point.lat, point.lon] as [number, number]),
      { color: '#c8791e', weight: 4, opacity: 0.9, className: 'delivery-map__route' },
    )
    line.addTo(map)
    routeLineRef.current = line
    // Показываем маршрут целиком: и склад, и точку Б. Для вырожденного маршрута
    // (обе точки совпали, например адрес = адрес склада) не подгоняем границы —
    // у таких границ нет размера, и fitBounds не имеет смысла.
    const hasExtent = points.some(
      (point) => point.lat !== points[0].lat || point.lon !== points[0].lon,
    )
    if (hasExtent) {
      map.fitBounds(line.getBounds(), { padding: [24, 24] })
    }
  }, [routeGeometry])

  return <div ref={containerRef} className="delivery-map" role="application" aria-label="Карта выбора точки доставки" />
}
