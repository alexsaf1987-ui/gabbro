# API.md — REST-контракт (v1, ЗАМОРОЖЕН)

> **Статус: v1 — заморожено (2026-09-14, TASK-002).**
> Дополнение v1.1 (2026-09-14, D-014): аддитивно добавлен §5.10 `GET /api/delivery/geocode` (существующие endpoint/DTO/формулы не изменены).
> Изменения контракта (endpoint/DTO/код ошибки/формула) — **только** через решение в `docs/DECISIONS.md`, затем правка этого файла.
> Источники: §25–26, §10–22 ТЗ; решения D-003 (BYN minor), D-004 (серверный расчёт), D-006 (OSRM/Nominatim), D-009 (цена за м²), D-010 (сессии).
> Схема БД — `docs/DATABASE.md`. Примеры DTO — §9 этого файла.

## 1. Общие правила

- База: `/api`. Формат: JSON UTF-8 (`Content-Type: application/json`), кроме multipart-загрузок.
- Даты/время: RFC 3339 UTC, например `2026-09-14T12:00:00Z`.
- **Деньги: только целые копейки BYN** — поля `*_minor` (int64). Валюта обозначается явно: `"currency": "BYN"` в ответах с суммами. `float`/строки-цены запрещены. Конвертация RUB→BYN отсутствует (§11, D-003).
- Площадь — м² (число, до 3 знаков), вес — кг (до 3 знаков), расстояние — км (до 2 знаков).
- Пагинация: `?page=` (≥1, default 1), `?per_page=` (1…100, default 20); ответ `{ "items": [...], "total": N, "page": P, "per_page": K }`.
- Список/фильтры: `?q=` — поиск по подстроке (для заказов: номер, имя, телефон, email).
- Идемпотентные GET; мутации — POST/PATCH/DELETE. Все admin-мутации требуют cookie-сессию (см. §2).
- CSRF: cookie `SameSite=Lax` + требование заголовка `Origin` (same-origin) для admin-мутаций; JSON/multipart Content-Type обязателен.
- Лимиты: тело JSON ≤ 256 KiB; upload — изображения (см. §5.19/§6.7); rate limits — §8.
- Ошибки — единый формат §3 для **всех** endpoints (frontend парсит один формат).

## 2. Аутентификация администратора (§22, D-010)

- `POST /api/admin/login` создаёт серверную сессию (таблица `admin_sessions`); клиенту выдаётся cookie:
  `Set-Cookie: admin_session=<random 32 bytes base64url>; HttpOnly; SameSite=Lax; Path=/; Max-Age=43200[; Secure при TLS]`.
- В БД хранится только SHA-256 токена. TTL 12 ч; `last_seen_at` обновляется при запросах.
- Все `/api/admin/*` (кроме `login`) при отсутствии/истечении сессии → `401 UNAUTHORIZED`.
- `POST /api/admin/logout` удаляет сессию из БД и сбрасывает cookie.
- Пароль проверяется bcrypt; пароль/секреты никогда не логируются (§34).

## 3. Формат ошибок (§26) — заморожен

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Некорректные данные",
    "details": { "phone": "Укажите телефон в формате +375XXXXXXXXX" }
  }
}
```

| code | HTTP | Когда | `details` |
|---|---|---|---|
| `VALIDATION_ERROR` | 400 | невалидные поля/параметры/переход статуса | объект `{поле: сообщение}`; для не-полевых — `{"reason": "..."}` |
| `UNAUTHORIZED` | 401 | нет/истекла сессия, неверный логин | `{}` (без раскрытия причины) |
| `FORBIDDEN` | 403 | действие запрещено (резерв) | `{}` |
| `NOT_FOUND` | 404 | объект не найден (или неактивен для публичного API) | `{}` |
| `CONFLICT` | 409 | конфликт состояния (удаление товара из заказа, повторная модерация) | `{"reason": "..."}` |
| `PAYLOAD_TOO_LARGE` | 413 | превышен размер тела/файла | `{"max_bytes": N}` |
| `UNSUPPORTED_MEDIA_TYPE` | 415 | тип файла не разрешён | `{"allowed": ["image/jpeg","image/png","image/webp"]}` |
| `OVERWEIGHT` | 422 | вес превышает все активные тарифы | `{"total_weight_kg": W, "max_weight_kg": M}` |
| `RATE_LIMITED` | 429 | превышен лимит запросов | `{"retry_after_sec": N}` |
| `EXTERNAL_SERVICE_UNAVAILABLE` | 502 | OSRM/Nominatim недоступны/ошибка/пустой ответ | `{"service": "osrm"\|"nominatim"}` |
| `INTERNAL_ERROR` | 500 | прочее | `{}` |

`message` — короткое русское сообщение для пользователя; `details` — машинночитаемые детали (может быть `{}`).
**Важно (§13):** при ошибке внешнего API стоимость доставки НЕ возвращается и заказ НЕ создаётся — никакой «ложной» цены.

## 4. Правила расчётов (заморожены; источник истины — сервер, §10, §16, D-004)

Для каждой позиции (area — площадь, введённая пользователем; `vat_rate_percent` — ставка НДС из настроек, целое 0…100):

```text
price_byn_vat_minor = round_half_up(price_byn_minor × (100 + vat_rate_percent) / 100)  # цена покупателя, с НДС (D-039)
quantity          = ceil(area × pcs_per_m2)                        # штук, int
weight_kg         = round_half_up(area × weight_per_m2, 3)         # кг
unit_price_minor  = price_byn_vat_minor                            # цена за м² с НДС, из БД + ставки (D-009/D-039)
line_total_minor  = round_half_up(area × unit_price_minor)         # копейки
```

Заказ/цитата:

```text
products_total_minor = Σ line_total_minor
total_weight_kg      = Σ weight_kg
distance_km          = round_half_up(osrm_distance_m / 1000, 2)
delivery_total_minor = round_half_up(base_rate_minor + distance_km × per_km_rate_minor)
total_minor          = products_total_minor + delivery_total_minor
```

Выбор транспорта: среди активных тарифов с `max_weight_kg ≥ total_weight_kg` выбирается минимальный `max_weight_kg` (при равенстве — меньший `sort_order`, затем `id`). Если подходящих нет → `422 OVERWEIGHT`.
Округление — half-up (0.5 вверх), единообразно; арифметика без `float64` (целочисленная/десятичная).
Все суммы в ответах сервер считает заново по БД; значения клиента (цены, веса, суммы, тариф) игнорируются/отсутствуют в запросах.

## 5. Публичные endpoints

### 5.1. GET /api/health
Ответ `200`: `{"status":"ok"}`. Без БД.

### 5.2. GET /api/products
Каталог: только `is_active = TRUE`, сортировка `id ASC`.
`price_byn_minor` — цена без НДС (ввод в админке); `price_byn_vat_minor` — вычисленная цена покупателя с НДС (всегда число, D-039).
Ответ `200`:
```json
{ "items": [ {
    "id": 1,
    "name": "Плитка габбро-диабаз 80×80×50 мм",
    "size_mm": "80x80x50",
    "pcs_per_m2": 121,
    "weight_per_m2": 123.0,
    "price_byn_minor": 220000,
    "price_byn_vat_minor": 242000,
    "description": "Плитка из габбро-диабаза, размер 80x80x50. Цена указана за 1 м².",
    "images": [ { "id": 1, "url": "/uploads/products/uuid.jpg", "alt_text": null, "sort_order": 0 } ]
  } ] }
```
Ошибки: `500`.

### 5.3. GET /api/products/{id}
`200` — объект товара (как в §5.2). Неактивный/несуществующий → `404 NOT_FOUND`. Ошибки: `400` (нечисловой id), `404`, `500`.

### 5.4. POST /api/delivery/quote
Серверный расчёт корзины и доставки для превью checkout (без создания заказа).
Запрос:
```json
{
  "items": [ { "product_id": 1, "area_m2": 12.5 } ],
  "destination": { "lat": 54.123456, "lon": 28.654321 }
}
```
Правила: `items` — 1…50 позиций, без дублей `product_id`, `area_m2` > 0 и ≤ 100000 (до 3 знаков); товар существует и активен; координаты в допустимых диапазонах.
Ответ `200`:
```json
{
  "currency": "BYN",
  "lines": [ { "product_id": 1, "name": "…", "area_m2": 12.5, "quantity": 1513,
               "weight_kg": 1537.5, "unit_price_minor": 242000, "line_total_minor": 3025000 } ],
  "products_total_minor": 3025000,
  "total_weight_kg": 1537.5,
  "distance_km": 10.42,
  "route_geometry": "kk~iIgk~lDjdFc_Hn_E__IzeFcdI",
  "transport": { "tariff_id": 2, "name": "До 5 т", "max_weight_kg": 5000.0 },
  "delivery_total_minor": 11563,
  "total_minor": 3036563
}
```
Аддитивное поле `route_geometry` (D-035): **encoded polyline** (precision 5, формат Google/OSRM) маршрута склад → точка Б — только для отображения линии на карте; в БД/заказе геометрия не хранится. Пустая/отсутствующая геометрия от OSRM трактуется как недоступность сервиса → `502` (без цены и без геометрии).
Ошибки: `400` (в т.ч. неактивный/несуществующий товар — без раскрытия), `422 OVERWEIGHT`, `429`, `502` (OSRM недоступен), `500`.

### 5.5. POST /api/orders (§16)
Запрос:
```json
{
  "customer": { "name": "Иван Петров", "phone": "+375291234567", "email": "ivan@example.com" },
  "delivery_method": "delivery",
  "address": "г. Минск, ул. Примерная, 10",
  "destination": { "lat": 54.123456, "lon": 28.654321 },
  "comment": "Позвонить за час",
  "items": [ { "product_id": 1, "area_m2": 12.5 } ]
}
```
Правила полей: `name` 2…100; `phone` нормализуется к `+` + 9–15 цифр; `email` ≤254 с `@`; `address` 5…500; `comment` ≤2000; `items` — как в §5.4. Сервер пересчитывает всё (цены/вес/маршрут/доставку) по БД (§16), фиксирует снапшот цен, сохраняет заказ и позиции в одной транзакции, генерирует `order_number` формата `GBR-YYYYMMDD-XXXXXX` (`crypto/rand`, retry при коллизии).
Способ получения `delivery_method` (аддитивно, D-030): `"delivery"` (значение по умолчанию, если поле отсутствует — полная совместимость) или `"pickup"`. При `pickup` поля `address`/`destination` не требуются и игнорируются, сервер не вызывает OSRM/Nominatim, `delivery_total_minor = 0`, `distance_km = 0`, транспорт не выводится, `total_minor = products_total_minor`; в заказе сохраняются адрес «Самовывоз: <адрес склада>» и координаты склада (из §5.9). При `delivery` — прежние правила (`address` 5…500 и `destination` обязательны). Неизвестное значение → `400 VALIDATION_ERROR` (`details.delivery_method`).
Ответ `201`:
```json
{
  "order_number": "GBR-20260914-7K2M4Q",
  "status": "new",
  "delivery_method": "delivery",
  "currency": "BYN",
  "products_total_minor": 3025000,
  "delivery_total_minor": 11563,
  "total_minor": 3036563,
  "distance_km": 10.42,
  "total_weight_kg": 1537.5,
  "lines": [ "… как в §5.4 …" ],
  "created_at": "2026-09-14T12:00:00Z"
}
```
Уведомление админу (email) отправляется асинхронно и не блокирует ответ и сохранение (§18).
Ошибки: `400`, `413`, `422 OVERWEIGHT`, `429`, `502`, `500`.

### 5.6. GET /api/reviews
Только `status = approved`, сортировка `created_at DESC`, пагинация.
Ответ `200`: `{ "items": [ { "id": 1, "name": "Анна", "rating": 5, "text": "…", "photos": [ {"id":1,"url":"/uploads/reviews/uuid.jpg"} ], "created_at": "…" } ], "total": N, "page": 1, "per_page": 20 }`.
Ошибки: `400`, `500`.

### 5.7. POST /api/reviews (§19–20)
`multipart/form-data`: `name` (2…100), `phone`, `rating` (1…5), `text` (10…2000), `photos[]` — 0…5 файлов по ≤5 MiB, MIME `image/jpeg|image/png|image/webp` (проверка сигнатуры, не только заголовка).
Ответ `201`: `{ "id": 17, "status": "pending" }`. Новый отзыв всегда `pending` — публикуется только после approve.
Ошибки: `400`, `413`, `415`, `429`, `500`.

### 5.8. POST /api/contact (§20)
JSON: `{ "name": "…", "phone": "…", "email": "…|null", "message": "10…5000" }` → `201 { "id": 5 }`.
Ошибки: `400`, `413`, `429`, `500`.

### 5.9. GET /api/settings/public
`200`:
```json
{
  "company_name": "Габбро-диабаз",
  "contact_phone": "+375 (00) 000-00-00",
  "contact_email": "info@example.by",
  "contact_address": "г. Борисов, ул. Примерная, 1",
  "messengers": [],
  "warehouse": { "lat": 54.2279, "lon": 28.5050, "address": "г. Борисов (заглушка)" }
}
```
Ошибки: `500`.

### 5.10. GET /api/delivery/geocode (D-014)
Текстовый адрес → координаты через Nominatim. Запрос выполняет **backend** (frontend не ходит во внешние API напрямую, §13.4/§15).
Query: `q` — адрес, 3…200 символов.
Ответ `200`:
```json
{ "items": [ { "lat": 54.2279, "lon": 28.5050, "display_name": "Борисов, Минская область, Беларусь" } ] }
```
Пустой результат `{"items":[]}` — адрес не найден (не ошибка). Ошибки: `400` (пустой/короткий `q`), `429`, `502 EXTERNAL_SERVICE_UNAVAILABLE {"service":"nominatim"}`, `500`.
Rate limit — 60/час/IP (§8).

### 5.11. GET /api/delivery/reverse (D-034, аддитивно)
Обратный геокодинг: координаты точки → адрес (для клика по карте). Запрос выполняет **backend** (frontend не ходит во внешние API напрямую, §13.4/§15).
Query: `lat` — число −90…90, `lon` — число −180…180 (обязательны).
Ответ `200`:
```json
{ "lat": 54.043225, "lon": 28.085944, "display_name": "39, Комсомольская улица, Смолевичи, …" }
```
Если рядом с точкой адреса нет, возвращается `200` с пустым `display_name` и координатами запроса (без выдуманного адреса). Ошибки: `422 VALIDATION_ERROR` (невалидные/вне диапазона `lat`/`lon`), `429`, `502 EXTERNAL_SERVICE_UNAVAILABLE {"service":"nominatim"}`, `500`.
Rate limit — 60/час/IP (§8).

## 6. Admin endpoints (все требуют cookie-сессию, кроме login)

Общие ошибки §6: `401 UNAUTHORIZED`, `429` (login), `500`.

### 6.1. POST /api/admin/login
JSON `{ "username": "admin", "password": "…" }` → `200 { "id": 1, "username": "admin" }` + `Set-Cookie` (§2).
Неверные данные → `401 UNAUTHORIZED` (единое сообщение, без раскрытия). Rate limit 10/15 мин на IP → `429`.

### 6.2. POST /api/admin/logout → `204` (без тела)

### 6.3. GET /api/admin/me → `200 { "id": 1, "username": "admin" }`; `401`

### 6.4. GET /api/admin/dashboard
`200`:
```json
{ "new_orders": 3, "pending_reviews": 2, "active_products": 4, "total_orders": 12,
  "recent_orders": [ { "id": 12, "order_number": "GBR-20260914-7K2M4Q",
                       "customer_name": "Иван", "total_minor": 2761563,
                       "status": "new", "created_at": "…" } ] }
```
`recent_orders` — 5 последних.

### 6.5. GET /api/admin/products?page=&per_page=&q=&is_active=
Все товары (включая неактивные); `q` — по `name`/`size_mm`; фильтр `is_active=true|false`.
Элемент — как публичный DTO + `"is_active": true`. Пагинация.

### 6.6. POST /api/admin/products
JSON: `{ "name", "size_mm", "pcs_per_m2", "weight_per_m2", "price_byn_minor", "description"?, "is_active"? }` → `201` (полный объект).
`price_byn_minor` — цена без НДС; `price_byn_vat_minor` в запросе отсутствует (при наличии игнорируется — вычисляется по ставке, D-039).
Ошибки: `400`, `500`.

### 6.7. GET /api/admin/products/{id} → `200`; `404`.

### 6.8. PATCH /api/admin/products/{id}
Частичное обновление перечисленных полей §6.6 (включая `price_byn_minor` — §21) → `200` — объект. `price_byn_vat_minor` не принимается (игнорируется). Ошибки: `400`, `404`.

### 6.9. DELETE /api/admin/products/{id}
`204`, если товар не входит в заказы; `409 CONFLICT {"reason":"product_used_in_orders"}` иначе. Деактивация — через `PATCH {"is_active": false}`. Каскадно удаляются `product_images` (файлы — best-effort). Ошибки: `404`, `409`.

### 6.10. POST /api/admin/products/{id}/images
`multipart/form-data`: `file` (≤10 MiB, jpeg/png/webp, проверка сигнатуры), `alt_text?` (≤200), `sort_order?` (int).
Имя файла — `uuid.ext` (безопасное), путь `/uploads/products/…`.
→ `201 { "id": 3, "url": "/uploads/products/uuid.jpg", "alt_text": null, "sort_order": 0 }`. Ошибки: `400`, `404`, `413`, `415`.

### 6.11. DELETE /api/admin/products/{id}/images/{imageId} → `204` (запись удаляется, файл — best-effort). Ошибки: `404`.

### 6.12. GET /api/admin/orders?status=&q=&page=&per_page=
Список: `{ "items": [ { "id", "order_number", "customer_name", "phone", "total_minor", "status", "created_at" } ], "total", "page", "per_page" }`. `status` — из §7; `q` — номер/имя/телефон/email. Сортировка `created_at DESC`.
Ошибки: `400`, `401`.

### 6.13. GET /api/admin/orders/{id}
Полный заказ:
```json
{ "id": 12, "order_number": "GBR-20260914-7K2M4Q",
  "customer": { "name": "Иван", "phone": "+375291234567", "email": "ivan@example.com" },
  "address": "г. Минск, ул. Примерная, 10",
  "delivery": { "lat": 54.123456, "lon": 28.654321, "distance_km": 10.42 },
  "total_weight_kg": 1537.5,
  "products_total_minor": 3025000, "delivery_total_minor": 11563, "total_minor": 3036563,
  "currency": "BYN", "comment": "…", "status": "new", "delivery_method": "delivery",
  "cancelled_from": null,
  "created_at": "…", "updated_at": "…",
  "items": [ { "product_id": 1, "product_name": "…", "size_mm": "80x80x50",
               "pcs_per_m2": 121, "weight_per_m2": 123.0, "area_m2": 12.5,
               "quantity": 1513, "unit_price_minor": 242000,
               "line_total_minor": 3025000, "weight_kg": 1537.5 } ] }
```
Ошибки: `404`.

`cancelled_from` (D-040): `null` — заказ не отменён (или отменён до миграции `000004`); `"new"|"confirmed"|"in_progress"` — прежняя стадия отменённого заказа для возврата (§6.14.1).

### 6.14. PATCH /api/admin/orders/{id}/status
JSON `{ "status": "confirmed" }` → `200 { "id": 12, "status": "confirmed", "updated_at": "…" }`.
Допустимые переходы (§7): `new→{confirmed,cancelled}`, `confirmed→{in_progress,cancelled}`, `in_progress→{completed,cancelled}`, `completed→{}`, `cancelled→{}`. Нарушение → `400 VALIDATION_ERROR {"status": "..."}`. Ошибки: `404`.
При переходе в `cancelled` прежний статус сохраняется в `cancelled_from` (D-040); восстановление из `cancelled` — отдельным действием §6.14.1 (в `cancelled→{}` не входит).

### 6.14.1. POST /api/admin/orders/{id}/restore
Возврат отменённого заказа на прежнюю стадию (D-040), без тела запроса.
→ `200 { "id": 12, "status": "confirmed", "cancelled_from": null, "updated_at": "…" }` (`cancelled_from` очищен; цель — `cancelled_from`, для старых заказов без него — `new`).
Только из `cancelled`; окно — 30 дней от `updated_at` (момент отмены). Не `cancelled` → `400 VALIDATION_ERROR { "reason": "not_cancelled" }`; окно истекло → `400 VALIDATION_ERROR { "reason": "restore_window_expired" }`; несуществующий заказ → `404`. Обычные переходы §7 не меняются.

### 6.15. GET /api/admin/reviews?status=&page=&per_page=
Все статусы (default: `pending`; `status=all` — без фильтра). Элемент: `{ "id", "name", "phone", "rating", "text", "status", "photos": [{"id","url"}], "created_at", "moderated_at" }`. Сортировка `created_at DESC`.

### 6.16. PATCH /api/admin/reviews/{id}
JSON `{ "action": "approve" | "reject" }` → `200 { "id", "status": "approved"|"rejected", "moderated_at": "…" }`. Только из `pending`; иначе `409 CONFLICT {"reason":"already_moderated"}`. Ошибки: `400`, `404`.

### 6.17. DELETE /api/admin/reviews/{id} → `204` (каскадно photos; файлы — best-effort). Ошибки: `404`.

### 6.18. GET /api/admin/delivery-tariffs → `200 { "items": [ { "id", "name", "max_weight_kg", "base_rate_minor", "per_km_rate_minor", "is_active", "sort_order" } ] }` (сортировка `sort_order, id`).

### 6.19. POST /api/admin/delivery-tariffs
JSON `{ "name", "max_weight_kg", "base_rate_minor", "per_km_rate_minor", "is_active"?, "sort_order"? }` → `201`. Ошибки: `400`.

### 6.20. PATCH /api/admin/delivery-tariffs/{id} → `200`. Ошибки: `400`, `404`.

### 6.21. DELETE /api/admin/delivery-tariffs/{id} → `204`. Исторические заказы не затрагиваются (снапшоты). Ошибки: `404`.

### 6.22. GET /api/admin/settings
`200` — объект по замороженным ключам (§2.10 DATABASE.md): `company_name`, `contact_phone`, `contact_email`, `contact_address`, `messengers`, `warehouse_lat`, `warehouse_lon`, `warehouse_address`, `vat_rate_percent`.

### 6.23. PATCH /api/admin/settings
JSON — частичный объект тех же ключей → `200` (полный набор). Неизвестный ключ/тип → `400 VALIDATION_ERROR`. `warehouse_lat/lon` — числа в допустимых диапазонах; `vat_rate_percent` — целое 0…100 (строка/дробное/вне диапазона → `400`); смена ставки немедленно меняет цены каталога и будущие расчёты (D-039).

### 6.24. GET /api/admin/contact-messages?page=&per_page=
`{ "items": [ { "id", "name", "phone", "email", "message", "created_at" } ], "total", "page", "per_page" }`, сортировка `created_at DESC`.

## 7. Статусы заказа (§17) — заморожены

```text
new → confirmed → in_progress → completed
  ↘        ↘            ↘
        cancelled (из new/confirmed/in_progress)
```
`completed` и `cancelled` — терминальные в обычном DAG переходов.
Восстановление отменённого заказа — отдельное действие §6.14.1 (D-040): `cancelled → cancelled_from` (при отсутствии — `new`), окно 30 дней от `updated_at`, только админ. `completed` вернуть нельзя.

## 8. Rate limiting (§20, §27)

| Endpoint | Лимит |
|---|---|
| `POST /api/admin/login` | 10 / 15 мин / IP |
| `POST /api/reviews` | 5 / час / IP |
| `POST /api/contact` | 5 / час / IP |
| `POST /api/orders` | 20 / час / IP |
| `POST /api/delivery/quote` | 60 / час / IP |

Превышение → `429 RATE_LIMITED` c `details.retry_after_sec`. Реализация — in-memory (single instance, D-002), лимиты конфигурируемы.

## 9. Валидация полей (заморожено)

| Поле | Правило |
|---|---|
| name (заказ/отзыв/контакт) | 2…100 символов, trim; HTML экранируется при выводе |
| phone | 9…15 цифр после нормализации, допускаются `+`, пробелы, `-`, `(`, `)`; хранится нормализованным |
| email | ≤254, обязателен для заказа, опционален для контакта |
| address | 5…500 |
| rating | целое 1…5 |
| review.text | 10…2000 |
| contact.message | 10…5000 |
| area_m2 | > 0, ≤ 100000, до 3 знаков |
| vat_rate_percent | целое 0…100 (настройка; строка/дробное/вне диапазона → 400, D-039) |
| координаты | lat −90…90, lon −180…180 |
| изображения | jpeg/png/webp, сигнатура файла, ≤5 MiB (отзывы) / ≤10 MiB (товары) |
| пароль админа | ≥12 символов (проверка при seed/CLI) |

XSS: пользовательский текст не исполняется — экранирование/текстовый рендер; upload — запрет исполняемых типов (§20, §32).
