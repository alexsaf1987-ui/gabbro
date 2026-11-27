# TASK-090 — О нас / Контакты / форма обратной связи

- **Статус:** DONE
- **Этап:** 9
- **Зависимости:** TASK-082 (XSS-safe рендер текста, filestore), TASK-030 (роутинг/каркас), TASK-071 (admin-паттерны), TASK-073 (public settings §5.9)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go: JSON-handler с MaxBytesReader + rate limit (паттерн orders/reviews), repository/usecase поверх pgx, admin-список с пагинацией §6.24.
- React/TS: страница с формой (клиентская валидация §9, единый парсер ошибок §26), маршруты в Layout.

## Необходимые тесты (§39–40)
- unit: `ValidateContactInput` — name 2…100, phone нормализация «+»9–15 цифр, email ≤254 опционален, message 10…5000.
- httpapi: POST /api/contact — 201 `{id}`, 400 с details, 413 (тело > лимит), 429 (5/час/IP).
- postgres integration: вставка в `contact_messages`, CHECK-ограничения БД (name/phone/message), возврат id/created_at; admin-список §6.24 пагинация + сортировка DESC.
- frontend: страницы /about, /contacts (форма: клиентская валидация, 201 → success, 429/400 → сообщение), навигация §31 (О нас, Контакты).
- E2E: отправка формы через публичный UI → запись в БД (присоединено к e2e).

## Цель
Публичные страницы «О нас» и «Контакты» с формой обратной связи: POST /api/contact (§5.8) сохраняет сообщение в `contact_messages` (защита §20: валидация, rate limit 5/час, лимит тела), админ видит сообщения §6.24; контакты каталога подтягиваются из `GET /api/settings/public` (§5.9) с fallback на site-content.

## Контекст (только релевантное!)
- ТЗ §5.1 (посетитель «отправляет сообщение через форму обратной связи»), §6 (обязательные страницы: «О нас», «Контакты»), §20 (server+client validation, rate limiting, request size limit, XSS-safe), §31 (Header: каталог, отзывы, о нас, контакты, телефон, корзина), §30 (Footer flexbox), §44 (нет реальных данных — seed/config значения).
- API.md §5.8 POST /api/contact: JSON `{name, phone, email|null, message 10…5000}` → `201 {id}`; ошибки 400/413/429/500. §6.24 GET /api/admin/contact-messages: пагинация, `created_at DESC`. §8: rate limit 5/час/IP. §9: name 2…100 (trim, экранирование при выводе), phone «+»9–15 цифр (NormalizePhone), email ≤254 опционален, message 10…5000.
- DATABASE.md §2.11: contact_messages (name VARCHAR(100), phone VARCHAR(20) CHECK 7..20, email VARCHAR(254) NULL с `position('@')>1`, message TEXT CHECK 10..5000, created_at, индекс DESC).
- DECISIONS.md: D-005 (seed-контакты — заглушки, замена в админке), D-013 (серверный пересчёт), D-018; новый вариант — контакты на странице из settings/public с fallback на `shared/content/site.ts`.

## Входные данные
- `backend/internal/domain/order.go` (NormalizePhone + ValidationError), `backend/internal/postgres/review.go` (паттерн репозитория), `backend/internal/httpapi/orders.go` (MaxBytesReader + rate limit + writeError), `frontend/src/features/reviews/**` (форма/валидация/errors), `frontend/src/shared/content/site.ts`.

## Разрешено изменять (allowed files)
- `backend/internal/domain/contact.go` (+test), `backend/internal/repository/contact.go`, `backend/internal/postgres/contact.go` (+integration), `backend/internal/usecase/contact.go` (+test), `backend/internal/httpapi/contact.go` (+test), `backend/internal/httpapi/admin_contacts.go` (+test), `backend/internal/httpapi/router.go`, `backend/cmd/server/main.go`.
- `frontend/src/features/contact/**` (новое), `frontend/src/pages/AboutPage.tsx`, `frontend/src/pages/ContactsPage.tsx` (+tests), `frontend/src/app/AppRoutes.tsx`, `frontend/src/shared/ui/Header.tsx`, Footer, `frontend/src/index.css`, `frontend/src/shared/content/site.ts`.
- `e2e/tests/*.spec.ts` (новый сценарий контакта).

## Запрещено (forbidden)
- Менять контракты API.md/DATABASE.md; трогать логику reviews/orders; чужие фичи.

## Критерии готовности (acceptance criteria)
- [x] POST /api/contact: 201 `{id}`, запись в contact_messages; 400/413/429 по контракту; валидация §9 (name/phone/email/message).
- [x] GET /api/admin/contact-messages §6.24 (под adminAuth + requireSameOrigin), сортировка DESC.
- [x] Страницы /about и /contacts в навигации §31; форма на /contacts: клиентская валидация, success state, 429 → «слишком часто», текст рендерится XSS-safe.
- [x] Контакты (телефон/email/адрес) на странице/футере из settings/public с fallback на site-content.
- [x] Тесты: go unit/httpapi/integration, Vitest для страниц/формы, E2E отправки формы → запись в БД.

## Команды проверки
```bash
wsl -d Ubuntu bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && go test ./internal/domain/... ./internal/httpapi/... ./internal/postgres/...'
wsl -d Ubuntu bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO/frontend && npm test -- --run && npm run lint && npm run typecheck && npm run build'
make e2e
```

## Ожидаемый результат
- Форма обратной связи работает end-to-end (UI → API → БД → список в админке), контакты каталога из settings.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: go test (domain/httpapi/postgres), frontend vitest/lint/typecheck/build, make e2e.
- Результаты: PASS (подробности — в CHANGELOG.md сессии этапа 9).
- Известные проблемы: нет.