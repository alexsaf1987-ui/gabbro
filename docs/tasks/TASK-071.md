# TASK-071 — Dashboard + товары CRUD + изображения

- **Статус:** READY
- **Этап:** 7
- **Зависимости:** TASK-070 (adminAuth), TASK-022 (products), TASK-061 (orders)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go: usecase-валидация DTO/DTO-маппинг, pgx (пагинация, фильтры, транзакции не нужны), multipart.
- Uploads: MIME по сигнатуре (`http.DetectContentType`), лимит 10 MiB, безопасное имя `uuid.ext`, best-effort удаление файла (§20, §27, §32).
- React 19 + TS 7 + react-router v7: admin-shell, guard, формы, таблицы; Vitest.

## Необходимые тесты (§39–40)
- unit (domain/usecase): валидация товара (name/size/pcs/weight/price), частичный PATCH, неизвестные поля; загрузка изображения (MIME/размер/имя), удаление; dashboard-статистика (fake-репозиторий).
- integration (PostgreSQL): admin list (пагинация/q/is_active), create/update/delete, 409 `product_used_in_orders` при FK RESTRICT, изображение insert/delete.
- httpapi: dashboard DTO §6.4; CRUD-коды (201/200/204/404/409); multipart: 415 (не картинка/подделка), 413 (превышение), 404 (нет товара).
- frontend (Vitest): guard redirect, login-форма, список товаров, форма создания/редактирования (парсинг BYN → minor), загрузка изображения.

## Цель
Реализовать dashboard и полный CRUD товаров с изображениями: API.md §6.4–6.11 на backend и соответствующий admin-раздел SPA (shell под cookie-сессией).

## Контекст (только релевантное!)
- API.md §6.4 (dashboard: new_orders, pending_reviews, active_products, total_orders, recent_orders 5), §6.5–6.11 (list/create/get/patch/delete/images), §1 (пагинация, тело ≤256 KiB; upload ≤10 MiB jpeg/png/webp сигнатура), §9 (валидация), §3 (409 CONFLICT `product_used_in_orders`).
- DATABASE.md §2.3 (products), §2.4 (product_images: file_path `products/<uuid>.<ext>`, mime CHECK, size 1..10 MiB), §7 (удаление товара из заказа запрещено → 409; деактивация через PATCH).
- §21 (admin UI: dashboard, товары CRUD + изображения), §22 (всё под авторизацией), §32 (безопасные имена/lazy loading).
- D-005: товары редактируются в админке; D-009: цена за м² (minor units).

## Входные данные
- TASK-070 (adminAuth, context), `backend/internal/postgres/product.go`, `usecase/product.go`, `httpapi/handlers.go`, `frontend/src/app/AppRoutes.tsx`, `shared/api/client.ts`.
- Новый `platform/filestore` (создаётся здесь; в TASK-082 переиспользуется для отзывов).

## Разрешено изменять (allowed files)
- `backend/internal/domain/admin_product.go`, `backend/internal/domain/admin_dashboard.go`, `backend/internal/domain/*_test.go` (новые)
- `backend/internal/platform/filestore/**`
- `backend/internal/repository/product.go`, `backend/internal/repository/dashboard.go` (новые порты)
- `backend/internal/postgres/product_admin.go`, `backend/internal/postgres/dashboard.go`, `backend/internal/postgres/*_test.go` (новые)
- `backend/internal/usecase/admin_product.go`, `backend/internal/usecase/admin_dashboard.go`, `backend/internal/usecase/*_test.go` (новые)
- `backend/internal/httpapi/admin_products.go`, `backend/internal/httpapi/admin_products_test.go`, `static uploads` (роут `/uploads/`)
- `backend/internal/httpapi/router.go`, `backend/cmd/server/main.go`, `backend/internal/config/config.go` (только `UPLOADS_DIR`)
- `frontend/src/features/admin/**`, `frontend/src/pages/admin/**`, `frontend/src/app/AppRoutes.tsx`, `frontend/src/index.css`, `frontend/src/shared/api/client.ts` (только apiPatch/apiDelete/apiUpload)
- `docs/tasks/TASK-071.md`, `docs/TASKS.md`, `docs/CHANGELOG.md`, `.env.example` (`UPLOADS_DIR`)

## Запрещено (forbidden)
- Менять контракты, миграции, seed, чужие usecase (order/delivery/cart), публичные DTO.
- Принимать файл по Content-Type заголовку без проверки сигнатуры; хранить оригинальное имя.
- `float` для денег; хардкод секретов.

## Критерии готовности (acceptance criteria)
- [ ] `GET /api/admin/dashboard` отдаёт §6.4 (recent_orders — 5 последних).
- [ ] CRUD §6.5–6.9: список с пагинацией/q/is_active (включая неактивные, +`is_active`), create 201, get 200/404, patch 200/404/400, delete 204/409 `product_used_in_orders`.
- [ ] Изображения §6.10–6.11: upload → 201 `{id,url,sort_order,alt_text}`, `url=/uploads/products/<uuid>.<ext>`; не-картинка/подделка сигнатуры → 415; >10 MiB → 413; удаление → 204 (файл best-effort); статика `/uploads/` отдаётся только из `UPLOADS_DIR`.
- [ ] Все маршруты за `adminAuth`; мутации — за `requireSameOrigin`.
- [ ] Admin SPA: `/admin` (guard+layout), login, dashboard, товары (список/создание/редактирование/удаление/деактивация/изображения), деньги в minor без float.
- [ ] Все Go/Frontend тесты зелёные; `make verify` — PASS.

## Команды проверки
```bash
cd backend && gofmt -l cmd internal && go vet ./... && go test ./...
cd frontend && npm test -- --run && npm run lint && npm run typecheck && npm run build
```
Ручной smoke: поднять стек, `curl` login → CRUD товара + upload картинки.

## Ожидаемый результат
- Полный admin-товарный контур и shell SPA; TASK-072/073 добавляют свои страницы в тот же layout.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `gofmt`/`go vet`; `go test ./...` (unit+integration); Vitest/typecheck/lint/build; `make e2e` (3 passed); `tmp/smoke-admin.sh` (реальный стек: login, 401, CSRF 403, dashboard, products CRUD, upload/415, статика `/uploads/`, tariffs CRUD, settings+public, logout) — ALL PASS.
- Результаты: контракт §6.4–6.11 соблюдён; смоук выявил и исправил реальный баг: `/uploads/` без `StripPrefix` отдавал 404 (добавлен тест `uploads_test.go`).
- Известные проблемы: `GET /api/admin/contact-messages` (§6.24) — будет реализован вместе с формой обратной связи на следующем этапе.
