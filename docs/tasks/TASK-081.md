# TASK-081 — Модерация (approve/reject/delete)

- **Статус:** DONE
- **Этап:** 8
- **Зависимости:** TASK-080 (reviews API), TASK-070 (adminAuth/cookie-сессия), TASK-071 (admin-shell SPA)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go: статус-переходы pending→approved/rejected с 409-конфликтом, каскадное удаление с best-effort удалением файлов.
- React: админ-страница со статус-фильтром и действиями (§21 «Отзывы»).

## Необходимые тесты (§39–40)
- unit: List со статус-фильтром (неизвестный → 400), Moderate approve/reject (только pending; повтор → ErrReviewAlreadyModerated).
- integration (PostgreSQL): Moderate only-from-pending (409), moderated_at; Delete каскадно review_photos; admin List по статусам.
- httpapi: §6.15 (default pending, status=all), §6.16 (200 {id,status,moderated_at}; 400/404/409 with reason already_moderated), §6.17 (204/404), CSRF 403, 401 без сессии.
- frontend: админ-страница отзывов (фильтр, approve/reject/delete, 409 → сообщение + reload).

## Цель
Модерация отзывов под cookie-сессией (§21, API.md §6.15–6.17): список по статусам, approve/reject только из pending, удаление с очисткой файлов.

## Контекст (только релевантное!)
- API.md §6.15 `GET /api/admin/reviews?status=&page=&per_page=` (все статусы, default pending, status=all без фильтра; элемент `{id,name,phone,rating,text,status,photos,created_at,moderated_at}`, created_at DESC), §6.16 `PATCH /api/admin/reviews/{id}` `{action: approve|reject}` → 200 `{id,status,moderated_at}`, только из pending, иначе `409 CONFLICT {"reason":"already_moderated"}` (ошибки 400/404), §6.17 `DELETE /api/admin/reviews/{id}` → 204 (каскадно photos; файлы — best-effort; 404).
- §19 (статусы pending/approved/rejected), §21 (админ: список pending, просмотр, approve, reject, удаление), §22 (все admin API за сессией), DATABASE.md §2.7 (moderated_at TIMESTAMPTZ NULL).

## Входные данные
- TASK-080: `usecase/review.go`, `postgres/review.go` (общий репозиторий review), `httpapi/admin_auth.go` (adminAuth/requireSameOrigin), admin-shell из TASK-071.

## Разрешено изменять (allowed files)
- `backend/internal/domain/review.go` (ReviewStatus — уже добавлен в TASK-080), `backend/internal/repository/review.go`, `backend/internal/postgres/review.go`, `backend/internal/usecase/admin_review.go` (новый), `backend/internal/httpapi/admin_reviews.go` (новый), `backend/internal/httpapi/admin_router.go`, `backend/cmd/server/main.go`.
- Frontend: `frontend/src/features/admin/api.ts` (+types.ts), `frontend/src/pages/admin/AdminReviewsPage.tsx` (новый), `frontend/src/app/AppRoutes.tsx`, `frontend/src/features/admin/components/AdminLayout.tsx`.

## Запрещено (forbidden)
- Менять замороженные контракты; переходы статусов §19 вне pending→{approved,rejected}.

## Критерии готовности (acceptance criteria)
- [x] GET /api/admin/reviews: default pending; «all» без фильтра; 400 для неизвестного статуса; DTO §6.15 с phone и moderated_at.
- [x] PATCH: approve/reject из pending → 200; повтор → 409 {"reason":"already_moderated"}; 400 неизвестное действие; 404.
- [x] DELETE → 204; каскад review_photos; файлы удаляются best-effort; 404.
- [x] Все эндпоинты за cookie-сессией (401) и CSRF-проверкой (403); фронтенд `/admin/reviews` (фильтр/модерация/удаление, 409 → актуальное состояние).

## Команды проверки
```bash
make verify   # глобально (см. отчёт этапа)
make e2e      # reviews.spec.ts: admin approve/reject → статус в БД → публикация/непубликация
```

## Ожидаемый результат
- Админ может модерировать отзывы; на сайте публикуются только approved; документированные 409/404/400.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `go test ./...` (unit + integration), `npm test -- --run` (AdminReviewsPage.test), `make verify`, `make e2e`.
- Результаты: PASS. usecase (List-валидация, Moderate из pending, 409, Delete с удалением файла в tempdir), postgres integration (Moderate/Delete каскад/List по статусам), httpapi (401/400/404/409 reason/CSRF 403/204), frontend (страница: default pending, approve→PATCH, 409→alert+reload, delete→reload, фильтр approved).
- Известные проблемы: нет.