# TASK-073 — Тарифы доставки + настройки

- **Статус:** READY
- **Этап:** 7
- **Зависимости:** TASK-070 (adminAuth), TASK-071 (admin-shell), TASK-050 (tariffs read-path)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go: CRUD тарифов, key-value JSONB settings с валидацией типов, публичный read-path.
- React: таблица тарифов с inline-редактированием, форма настроек.

## Необходимые тесты (§39–40)
- unit: валидация тарифа (name/max_weight/base/per_km/sort), настройки (замороженные ключи/типы/диапазоны, неизвестный ключ → 400), partial PATCH.
- integration (PostgreSQL): tariffs list/create/update/delete; settings read/upsert; JSONB round-trip (messengers, warehouse_lat/lon).
- httpapi: §6.18–6.21 (CRUD тарифов: 200/201/200/204, 400/404), §6.22–6.23 (GET — 8 ключей, PATCH partial → полный набор, 400), §5.9 `GET /api/settings/public` (без авторизации).
- frontend: страница тарифов (создание/правка/удаление/активность), форма настроек (валидация, сохранение).

## Цель
Реализовать CRUD тарифов доставки и управление настройками (§21, D-005), а также публичный `GET /api/settings/public` (§5.9) с единым источником значений для сайта.

## Контекст (только релевантное!)
- API.md §6.18–6.21 (тарифы: DTO `{id,name,max_weight_kg,base_rate_minor,per_km_rate_minor,is_active,sort_order}`, сортировка sort_order,id; delete не трогает исторические заказы), §6.22–6.23 (settings: замороженные ключи; неизвестный ключ/тип → 400), §5.9 (public settings: company_name, contact_phone, contact_email, contact_address, messengers, warehouse{lat,lon,address}).
- DATABASE.md §2.9 (delivery_tariffs), §2.10 (settings: 8 ключей + типы; seed-заглушки), §7.
- D-005 (тарифы/настройки редактируются в админке), §21 (доставка CRUD, настройки: контакты/координаты/мессенджеры).
- `domain.SelectTariff` — правила выбора транспорта уже под тестами; тарифы обязаны оставаться совместимыми (max_weight_kg > 0, активность, sort_order).

## Входные данные
- `backend/internal/postgres/delivery.go`, `repository/delivery.go`, `domain/delivery.go`, seed-значения, admin-shell из TASK-071/072.

## Разрешено изменять (allowed files)
- `backend/internal/repository/delivery.go` (добавить `AdminDeliveryTariffRepository`), `backend/internal/repository/settings.go`
- `backend/internal/postgres/delivery_admin.go`, `backend/internal/postgres/settings.go`, `*_test.go` (новые)
- `backend/internal/usecase/admin_tariff.go`, `backend/internal/usecase/admin_settings.go`, `*_test.go` (новые)
- `backend/internal/httpapi/admin_settings.go`, `backend/internal/httpapi/admin_settings_test.go` (тарифы+настройки+public settings)
- `backend/internal/httpapi/router.go`, `backend/cmd/server/main.go`
- `frontend/src/features/admin/**`, `frontend/src/pages/admin/**`, `frontend/src/app/AppRoutes.tsx`, `frontend/src/index.css`
- `docs/tasks/TASK-073.md`, `docs/TASKS.md`, `docs/CHANGELOG.md`

## Запрещено (forbidden)
- Менять контракты/схему; добавлять новые settings-ключи вне замороженного набора; менять формулы доставки.
- Затрагивать публичные DTO quote/orders.

## Критерии готовности (acceptance criteria)
- [ ] Тарифы §6.18–6.21: полный CRUD, сортировка §6.18, 400/404, DELETE не влияет на исторические заказы (снапшоты).
- [ ] Настройки §6.22–6.23: GET — все 8 ключей; PATCH partial (типы/диапазоны), неизвестный ключ → 400 `VALIDATION_ERROR`; ответ — полный набор.
- [ ] `GET /api/settings/public` §5.9 — без авторизации, форма `{company_name, contact_phone, contact_email, contact_address, messengers, warehouse{lat,lon,address}}`.
- [ ] Admin SPA: `/admin/tariffs` (CRUD), `/admin/settings` (8 ключей, мессенджеры как список type/url).
- [ ] Все Go/Frontend тесты зелёные; `make verify` — PASS.

## Команды проверки
```bash
cd backend && gofmt -l cmd internal && go vet ./... && go test ./...
cd frontend && npm test -- --run && npm run lint && npm run typecheck && npm run build
```
Ручной smoke: изменить тариф/настройки → `GET /api/settings/public` и расчёт quote отражают изменения.

## Ожидаемый результат
- Этап 7 функционально закрыт (admin-функции §21); публичный settings — источник для этапа 9.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `gofmt`/`go vet`; `go test ./...`; Vitest/typecheck/lint/build; `tmp/smoke-admin.sh` (тарифы CRUD, PATCH настроек, `GET /api/settings/public`).
- Результаты: CRUD §6.18–6.21 и настройки §6.22–6.23 зелёные (8 замороженных ключей, JSONB round-trip); публичный §5.9 отдаёт `warehouse{lat,lon,address}`; smoke ALL PASS.
- Известные проблемы: нет; публичный settings пока не подключён к страницам сайта (этап 9).
