# TASK-140 — Админка «Товары»: вечный «Загрузка…» вместо формы создания товара

- **Статус:** DONE
- **Этап:** 15
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- React/Vite admin SPA (`frontend/src/pages/admin`, `frontend/src/features/admin`); Go `httpapi` (только если причина подтверждена на бэке); диагностика в браузере (Network/console) — через Playwright-скрипт в `tmp/`.

## Необходимые тесты (§39–40)
- Vitest: `frontend/src/pages/admin/AdminProductsPage.test.tsx` — регресс на «вечный лоадер» (сбой загрузки → сообщение + повтор) и на создание товара.
- При правке бэка: unit/httpapi-тесты `backend/internal/httpapi/admin_products_test.go`.
- E2E `e2e/tests/admin.spec.ts` — создание товара из админки.
- `make verify`, `make e2e`.

## Цель
Создание товара в админке работает, а при сбое страница не остаётся навсегда в состоянии «Загрузка…» — показывает ошибку по §26 с возможностью повтора.

## Контекст (только релевантное!)
- Пункт владельца (2026-09-17): «при попытке создать товар падает на эту страницу и все!»; скриншот `Downloads/Screenshot 2026-09-17 230650.png`: раздел «Товары», сессия жива (шапка: `admin` / «На сайт» / «Выйти»), контент — только текст «Загрузка…», ни формы, ни ошибки.
- Контракты: `API.md` §6.5–6.11 (товары CRUD + изображения §6.10–6.11) — **не меняются**.
- Решения: §26 (формат ошибок), `D-026` (планирование). Ошибка в UI должна рендериться по §26 — это уже принято для публичной части (TASK-093), для админки проверить/применить.

## Входные данные
- Скриншот владельца; `frontend/src/pages/admin/AdminProductsPage.tsx`, `AdminProductEditPage.tsx`; клиент `frontend/src/features/admin/api.ts`; backend `backend/internal/httpapi/admin_products.go`, `backend/internal/usecase/admin_product.go`.
- Прод https://192.168.100.170 — воспроизведение через админку (учётные данные — в файле на VPS, `docs/DEPLOY.md`); локальный стек — `make` + `docker compose`.

## Разрешено изменять (allowed files)
- `frontend/src/pages/admin/AdminProductsPage.tsx`, `AdminProductEditPage.tsx`, `AdminProductsPage.test.tsx`
- `frontend/src/features/admin/api.ts`, `frontend/src/features/admin/lib/errors.ts`, `frontend/src/features/admin/types.ts`
- если причина на бэке: `backend/internal/httpapi/admin_products.go` (+ `admin_products_test.go`), `backend/internal/usecase/admin_product.go` (+ тест)
- `e2e/tests/admin.spec.ts`
- `docs/CHANGELOG.md`, `docs/tasks/TASK-140.md` (отчёт)

## Запрещено (forbidden)
- `docs/API.md`, `docs/DATABASE.md` (заморожены, D-009/D-010)
- Публичный каталог, корзина, доставка, заказы, отзывы, настройки, тарифы
- `backend/internal/platform/*`, `frontend/src/shared/**`, глобальный CSS `frontend/src/index.css` (кроме случая, когда сообщение об ошибке физически нельзя показать без правки стилей — тогда минимальная правка + пометка в отчёте)

## Критерии готовности (acceptance criteria)
- [ ] Причина «вечного лоадера» установлена и описана в отчёте (что ломалось, как воспроизвести)
- [ ] Создание товара работает: товар появляется в списке админки и в публичном каталоге (проверено локально и на проде)
- [ ] При сбое запроса страница показывает сообщение по §26 + повтор; состояние «Загрузка…» не может сохраниться навсегда (закрыто тестом)
- [ ] `make verify` зелёный, `make e2e` PASS

## Команды проверки
```bash
cd frontend && npm test -- --run src/pages/admin/AdminProductsPage.test.tsx
make verify
make e2e
# прод-смоук после деплоя: Playwright-скрипт создания товара (tmp/), затем удаление тестового товара
```

## Ожидаемый результат
- Раздел «Товары» создаёт товар; при сбое — понятное сообщение и повтор.
- Регресс-тест защищает от возврата «вечного лоадера».

## Отчёт (заполняется после исполнения)
- Статус: DONE (2026-09-17)
- **Причина «вечного лоадера» (установлена):** маршрут `products/new` в `AppRoutes.tsx` объявлен БЕЗ параметра `:id`, поэтому `useParams().id === undefined`. Компонент считал `isNew = params.id === 'new'` → `false`, `productId = Number(undefined) = NaN`; эффект загрузки при `NaN` делал ранний `return`, не меняя статус, — начальное состояние `'loading'` оставалось навсегда, и запрос к API вообще не отправлялся. Воспроизведено на проде Playwright-скриптом (`tmp/t140-repro.mjs`): после клика «Создать товар» URL `/admin/products/new`, на экране только «Загрузка…», в Network нет ни одного запроса к `/api/admin/products*` (подтверждено списком ответов: после dashboard/products нет запросов).
- **Фикс:** `isNew = params.id === undefined || params.id === 'new'`; некорректный id (`/admin/products/abc`) → явная ошибка «некорректный адрес страницы» с возвратом к списку (без вечного лоадера); ошибка загрузки карточки → сообщение §26 + кнопка «Повторить» (reload-токен) + «← К списку»; ошибки сохранения/изображений показываются над формой, введённые данные и кнопка не теряются (отдельные состояния `error`/`message`, `saving`). Список товаров: при ошибке — «Повторить», сообщение «Товары не найдены.» в этом состоянии не показывается.
- **Команды:** `npm test -- --run src/pages/admin/AdminProductEditPage.test.tsx src/pages/admin/AdminProductsPage.test.tsx` → 9 PASS; `make verify` → PASS (274 Vitest, verify-stamp f46e41b); `make e2e` → **11 passed** (новый сценарий: создание товара из UI → карточка → список админки → публичный каталог → удаление через UI).
- **Результаты:** создание товара работает локально (e2e); регресс-тесты: 5 новых в `AdminProductEditPage.test.tsx` (products/new без :id — форма, а не лоадер; создание+переход; сбой загрузки+повтор; некорректный id; сбой создания сохраняет форму) и 1 новый в `AdminProductsPage.test.tsx` (сбой → сообщение + повтор, без «вечного лоадера»).
- **Известные проблемы:** нет; прод-смоук 2026-09-17 — PASS (товар создан id=5, виден в списке/каталоге, удалён; `tmp/t15-prod-smoke.mjs`).
