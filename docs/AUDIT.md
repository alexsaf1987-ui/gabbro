# AUDIT.md — финальный аудит по §42 (TASK-100)

Дата: 2026-09-14. Среда прогона: WSL2 Ubuntu (Go 1.27.1, Docker 29.5.3, Node 24.21), PostgreSQL 17.11 (контейнер), Playwright chromium. Все проверки — фактические прогоны, даты/логи команд указаны.

## Отчёт §42

```text
Build: PASS
Typecheck: PASS
Lint: PASS
Unit tests: PASS
Integration tests: PASS
E2E tests: PASS
Database migrations: PASS
Seed: PASS
Docker: PASS
Admin: PASS
Catalog: PASS
Cart: PASS
Delivery: PASS
Orders: PASS
Reviews: PASS
Mobile: PASS
SEO: PASS
```

## Доказательства (команды и результаты)

| Пункт | Команда | Результат |
|---|---|---|
| Build | `make verify` (в т.ч. `npm run build` → vite 8.3, dist 530.6 kB JS / 36.9 kB CSS) | PASS, exit 0 |
| Typecheck | `npm run typecheck` (tsc -b) внутри verify | PASS |
| Lint | `npm run lint` (oxlint) внутри verify | PASS (exit 0; 3 неблокирующих warning react(set-state-in-effect), см. «Замечания») |
| Unit tests | `go test ./...` (domain/usecase/config/seed/filestore/osrm/nominatim) + Vitest | 9 Go-пакетов ok; Vitest 42 файла / 229 passed |
| Integration tests | `go test -count=1 ./...` на свежей `gabbro_test` (DROP/CREATE перед прогоном; миграции тесты накатывают сами) | 9 пакетов ok, FAILs нет (postgres 2.3s, httpapi 6.8s — реальные обращения к БД) |
| E2E tests | `make e2e` (заглушки OSRM/Nominatim, D-015) | **9 passed** (admin §39, главный сценарий, 502-без-цены, публичные страницы + 404/SEO, 3 отзыва, мобильный layout) |
| Database migrations | чистая БД `gabbro_audit`: `migrate up` → version=1 dirty=false; повторный up — no-op; 12 public tables; `down-all` → 1 таблица (schema_migrations); повторный up | PASS |
| Seed | `ADMIN_INITIAL_PASSWORD=… make seed` ×2: первый products=4 tariffs=3 settings=8 admins=1, второй — 0/0/0/0 | PASS (идемпотентен) |
| Docker | dev-стек `up --build`: postgres healthy → backend `{"status":"ok"}`; frontend/`/admin` 200. prod-образ `gabbro-prod-backend` (multi-stage, статика в Go): health 200, `/` 200, `/admin` 200, `/api/nope` → JSON §26 NOT_FOUND, robots/sitemap 200 | PASS |
| Admin | E2E admin.spec.ts (login → dashboard → заказ → статус → logout + запись в БД) | PASS |
| Catalog | E2E главный сценарий (каталог → товар → расчёт) | PASS |
| Cart | E2E главный сценарий (корзина: количество/вес, серверный пересчёт) | PASS |
| Delivery | E2E главный сценарий (quote со стаба OSRM 10.42 км, 11563/2761563) + сценарий «ошибка внешнего API → 502 без цены» | PASS |
| Orders | E2E главный сценарий (номер GBR-…, запись orders/order_items в БД, статус new) | PASS |
| Reviews | E2E reviews.spec.ts ×3 (pending→approved; вредный файл 415; rejected не публикуется) | PASS |
| Mobile | **E2E-регрессия mobile.spec.ts (новая)**: viewport 375×667 — бургер виден, aria-expanded, Esc, нет горизонтального скролла | PASS (после фикса бага, см. ниже) |
| SEO | E2E public-pages.spec.ts: title каталога, robots.txt, sitemap.xml; prod-смоук: robots/sitemap 200; usePageMeta — 229 Vitest | PASS |

## Найденные и исправленные проблемы

1. **Критический CSS-баг мобильной навигации (§29)** — обнаружен фактическим прогоном mobile-smoка:
   базовое правило `.site-burger { display:none }` (строка 954) шло **после** `@media (max-width:760px)`
   (строка 843), поэтому при равной специфичности побеждало и скрывало бургер на мобильных —
   мобильное меню было недоступно. jsdom-тесты CSS не вычисляют, E2E шли на 1280×900 — баг не ловился.
   **Исправление:** блок «Бургер-меню» перенесён перед «Адаптив» (базовые стили до media-запросов),
   добавлен регрессионный E2E `e2e/tests/mobile.spec.ts`.

## Замечания (не блокируют, зафиксированы)

- oxlint: 3 warning `react(set-state-in-effect)` (ReviewsPage, Header, AdminContactsPage) — паттерн
  «данные из API в эффекте», exit 0, не влияет на работу; признаны допустимыми (D-002-стиль, без SSR).
- Vite: предупреждение о chunk > 500 kB (SPA одним бандлом) — на VPS 1 ядро это даже плюс (1 запрос); code-splitting можно сделать позже отдельной задачей (не требует ТЗ).
- prod-образ без `SESSION_SECRET` падает с понятной ошибкой при `APP_ENV=production` — проверено и ожидаемо (§35, D-010).

## Итог

Все 17 строк §42 — PASS. Пункт «Mobile» потребовал исправления реального дефекта, найденного именно
аудит-прогоном («запрещено писать «в целом должно работать»» — §42 соблюдён). После исправления
`make verify` exit 0, `make e2e` 9 passed.