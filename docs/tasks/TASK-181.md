# TASK-181 — Снятие отмены заказа: админка (кнопка возврата, тесты, e2e)

- **Статус:** DONE
- **Этап:** 19
- **Зависимости:** TASK-180
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React 19 + TypeScript 7, React Router, Vitest 5 + @testing-library/react (jsdom), Playwright (e2e в WSL).
- Админ-API: cookie-сессия, CSRF/заголовки — через `shared/api/client` (D-017); формат ошибок §26.

## Необходимые тесты (§39–40)
- Unit/Vitest (`form.test.ts`): `canRestoreOrder`/`restoreDeadline` — `cancelled` + `updated_at` 1 день назад → `true`; `cancelled` + 31 день назад → `false`; `new/confirmed/in_progress/completed` → `false`; битый `updated_at` → `false`.
- Unit/Vitest (`api.test.ts`): `restoreOrder(12)` — `POST /api/admin/orders/12/restore` с заголовками/credentials как у остальных admin-запросов; возвращает `{id,status,cancelled_from,updated_at}`; ошибка 400/404 → пробрасывается (не глотается).
- Компонентный (`AdminOrderDetailPage.test.tsx`): `cancelled` в пределах окна → кнопка «Вернуть заказ»; клик → вызов `restoreOrder`, статус в шапке обновлён на прежний, `cancelled_from` очищен, notice; `cancelled` c истёкшим окном → кнопки нет, есть подсказка «Срок возврата (30 дней) истёк»; `completed` → кнопки возврата нет; ошибка сервера (400) → сообщение об ошибке, статус не меняется.
- E2E (`e2e/tests/admin.spec.ts`): заказ через заглушечный стек → в карточке отмена (`new→cancelled`) → кнопка возврата → статус снова `new`/прежний; проверка статуса в БД; `completed` вернуть нельзя (кнопки нет).
- `make verify` (frontend lint/typecheck/test/build) и `make e2e`.

## Цель
В карточке отменённого заказа админка показывает кнопку «Вернуть заказ», вызывает `POST /api/admin/orders/{id}/restore` и возвращает заказ на прежнюю стадию; для заказов старше 30 дней и терминальных (`completed`) возврат недоступен (D-040).

## Контекст (только релевантное!)
- Решение **D-040**: возврат только админ; окно 30 дней; `completed` терминален; обычные переходы §7 в UI не меняются (в общей карте `ORDER_TRANSITIONS` `cancelled` остаётся терминальным — возврат рисуется отдельной кнопкой).
- Контракт TASK-180: `GET /api/admin/orders/{id}` (§6.13) отдаёт `cancelled_from: string | null`; `POST /api/admin/orders/{id}/restore` (§6.14.1) → `200 {id,status,cancelled_from:null,updated_at}`; ошибки `400 VALIDATION_ERROR {"reason":"not_cancelled"|"restore_window_expired"}`, `404`.
- Клиентская проверка окна — только UX (скрыть/подсказать); источник истины — сервер (окно по `updated_at`, момент отмены).
- Формат ошибок §26; CSRF/credentials — уже реализованы в `shared/api/client` (D-017) — использовать существующие хелперы.

## Входные данные
- `frontend/src/features/admin/types.ts` — `AdminOrder` (добавить `cancelled_from`), `ORDER_STATUSES/LABELS/TRANSITIONS`, `OrderStatus`.
- `frontend/src/features/admin/api.ts` (`fetchOrder`, `updateOrderStatus`), `api.test.ts` (образец моков), `frontend/src/shared/api/client.ts` (`apiPost`, `apiGet`).
- `frontend/src/features/admin/lib/form.ts` (`allowedTransitions`), `form.test.ts`.
- `frontend/src/pages/admin/AdminOrderDetailPage.tsx` (`changeStatus`, блок «Статус», `transitions.length === 0` → «Статус терминальный»), `AdminOrderDetailPage.test.tsx`.
- `e2e/tests/admin.spec.ts`, `e2e/scripts/run-e2e.sh` (стек/БД для проверок статуса).
- `docs/TEST_PLAN.md` (раздел «Этап 19» — заполнить по факту).

## Разрешено изменять (allowed files)
- `frontend/src/features/admin/types.ts`
- `frontend/src/features/admin/api.ts`, `frontend/src/features/admin/api.test.ts`
- `frontend/src/features/admin/lib/form.ts`, `frontend/src/features/admin/lib/form.test.ts`
- `frontend/src/pages/admin/AdminOrderDetailPage.tsx`, `frontend/src/pages/admin/AdminOrderDetailPage.test.tsx`
- `e2e/tests/admin.spec.ts`
- `docs/TEST_PLAN.md`, `docs/CHANGELOG.md`, `docs/TASKS.md`, `docs/tasks/TASK-181.md`

## Запрещено (forbidden)
- Backend (`backend/**`) и миграции — контракт уже сделан в TASK-180; при расхождении — BLOCKED, а не правка backend.
- Изменение `ORDER_TRANSITIONS`/`allowedTransitions` (обычные переходы §7 не меняются); публичный сайт, checkout, корзина.
- Прод-деплой (`scripts/deploy/**`) — TASK-182; `docs/API.md`, `docs/DATABASE.md`, `docs/DECISIONS.md`, `docs/DEVELOPMENT_PLAN.md`, `docs/archive/**`.
- Возврат средств/оплата, журнал статусов, клиентский доступ к заказам.

## Критерии готовности (acceptance criteria)
- [ ] `AdminOrder` содержит `cancelled_from: string | null`; тип/использование не ломают существующие страницы.
- [ ] `restoreOrder(id)` вызывает `POST /api/admin/orders/{id}/restore` через `shared/api/client`; типы ответа соответствуют §6.14.1.
- [ ] В `AdminOrderDetailPage`: для `cancelled` в пределах 30 дней — кнопка «Вернуть заказ» (disabled во время запроса); клик → `restoreOrder`, обновление статуса/`cancelled_from`/`updated_at` в состоянии, notice «Заказ возвращён в статус “…”»; окно истекло → кнопки нет + подсказка; `completed` → возврат недоступен; ошибка 400 → сообщение, состояние не меняется.
- [ ] Vitest: новые тесты зелёные; `npm run typecheck`, `npm run lint`, `npm run build` — PASS; `make verify` — PASS.
- [ ] E2E: админ отменяет заказ и возвращает его на прежнюю стадию (проверка в БД); `make e2e` — PASS.
- [ ] `docs/TEST_PLAN.md` дополнен проверками Этапа 19; отчёт в брифе заполнен; запись в `docs/CHANGELOG.md`; `docs/TASKS.md` — статус TASK-181.

## Команды проверки
```bash
# в WSL, login-shell
cd frontend && npm run typecheck && npm run lint && npm test -- --run && npm run build
make verify
make e2e
# точечно: npm test -- --run src/features/admin/lib/form.test.ts src/pages/admin/AdminOrderDetailPage.test.tsx
```

## Ожидаемый результат
- Админка умеет возвращать отменённый заказ на прежнюю стадию; для истёкшего окна/`completed` возврат недоступен.
- `cancelled_from` типизирован и читается из §6.13; e2e-сценарий покрывает отмену → восстановление.
- TASK-182 может выпустить изменение на прод и смоукнуть.

## Отчёт (заполняется после исполнения)
- Статус: DONE (2026-09-18)
- Команды: `npm run typecheck` / `npm run lint` / `npm test -- --run` / `npm run build`; `make verify`; `make e2e` (WSL, Playwright).
- Результаты: PASS. `AdminOrder.cancelled_from: OrderStatus | null`; `restoreOrder(id)` → `POST /api/admin/orders/{id}/restore` через `shared/api/client`; `RESTORE_WINDOW_DAYS=30`, `restoreDeadline`, `canRestoreOrder` (только cancelled и окно 30 дней, битая дата → false); страница — «Вернуть заказ» для cancelled в окне (disabled во время запроса), optimistic-обновление статуса/`cancelled_from`/`updated_at` и notice «Заказ возвращён в статус «…»», подсказка «Срок возврата (30 дней) истёк» вне окна, для completed кнопки нет, ошибка 400 → сообщение без смены состояния; `ORDER_TRANSITIONS` не менялись. E2E-сценарии: отмена (cancelled_from='new' в БД) → возврат (status=new, cancelled_from=NULL); completed вернуть нельзя. `make e2e` — 15 passed.
- Известные проблемы: нет. Два новых e2e-теста первоначально открывали «Заказы» без клика по навигации — исправлено (guard ведёт на Dashboard, как в существующих сценариях).
