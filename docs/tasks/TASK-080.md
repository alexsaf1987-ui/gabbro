# TASK-080 — Reviews API (создание, публичный список)

- **Статус:** DONE
- **Этап:** 8
- **Зависимости:** TASK-073 (admin-shell, финальный read-path настроек), TASK-071 (filestore/uploads, UPLOADS_DIR)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go: multipart-парсинг (photos[] с лимитами и сигнатурной проверкой), пагинация, единый формат ошибок §26.
- React: публичная страница со списком approved + форма с клиентской валидацией §9.

## Необходимые тесты (§39–40)
- unit: валидация ReviewInput (name 2…100, phone «+»9–15 цифр, rating 1–5, text 10…2000).
- integration (PostgreSQL): create → pending + AddPhotos; ListApproved только approved + created_at DESC + пагинация.
- httpapi: GET /api/reviews (только approved, фото с /uploads/reviews/), POST /api/reviews (201 {id,status:pending}, 400/413/415/429; вредный файл → 415 без создания).
- frontend: форма (валидация, успех-сообщение), список (XSS-safe текст), страница.

## Цель
Публичный API отзывов §5.6–5.7: создание отзыва (всегда pending, премодерация §19) с фотографиями и список только approved для сайта.

## Контекст (только релевантное!)
- API.md §5.6 `GET /api/reviews` (ответ: `{items:[{id,name,rating,text,photos:[{id,url}],created_at}], total, page, per_page}`, только approved, created_at DESC), §5.7 `POST /api/reviews` (multipart: name, phone, rating, text, photos[] 0…5 файлов ≤5 MiB, jpeg/png/webp по сигнатуре; ответ 201 `{id, status:"pending"}`; ошибки 400/413/415/429/500), §8 (rate limit 5/час/IP), §9 (валидация: name 2…100, телефон, rating 1–5, review.text 10…2000, изображения ≤5 MiB сигнатура), §19–20 (премодерация, XSS-экранирование), §32 (безопасные имена, запрет исполняемых файлов).
- DATABASE.md §2.7 (reviews: CHECK rating/text/phone), §2.8 (review_photos: file_path UNIQUE `reviews/<uuid>.<ext>`, size ≤5242880, mime IN jpeg/png/webp).
- D-018 (uploads: UUID-имена, MIME по сигнатуре).

## Входные данные
- `backend/internal/platform/filestore` (MaxReviewPhotoBytes=5 MiB, DetectImageMIME, uuid-имена), `backend/internal/httpapi` (express-роутер, rateLimit, writeError §26), admin-shell (TASK-071).

## Разрешено изменять (allowed files)
- `backend/internal/domain/review.go` (новый), `backend/internal/repository/review.go` (новый), `backend/internal/postgres/review.go` (новый), `backend/internal/usecase/review.go` (новый), `backend/internal/httpapi/reviews.go` (новый), `backend/internal/httpapi/router.go`, `backend/cmd/server/main.go`.
- Frontend: `frontend/src/features/reviews/**` (новые), `frontend/src/pages/ReviewsPage.tsx` (новый), `frontend/src/app/AppRoutes.tsx`, `frontend/src/shared/ui/Header.tsx`, `frontend/src/shared/api/client.ts` (additive apiUploadFiles), `frontend/src/index.css`.

## Запрещено (forbidden)
- Менять замороженные контракты API.md/DATABASE.md; чужие модули (orders/cart/delivery/admin CRUD), filestore-логику.

## Критерии готовности (acceptance criteria)
- [x] GET /api/reviews отдаёт только approved (DTO §5.6 без телефона), пагинация, ошибки 400/500 по §26.
- [x] POST /api/reviews: 201 {id,status:"pending"}; валидация §9 с details; 413 для файла >5 MiB; 415 для не-изображения; 429 при лимите 5/час/IP.
- [x] Фотографии сохраняются как `reviews/<uuid>.<ext>`, при ошибке БД файлы удаляются (без сирот).
- [x] Frontend: `/reviews` — список approved + форма; на сайте текст отзыва рендерится как текст (XSS-safe).

## Команды проверки
```bash
make verify   # глобально (см. отчёт этапа)
make e2e      # e2e/tests/reviews.spec.ts: отправить → pending не виден → approve → виден (6 passed total)
```

## Ожидаемый результат
- Публичный эндпоинт отзывов; сайт показывает только approved; форма отправки с фото и премодерацией.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `go build ./...`, `gofmt -l`, `go vet ./...`, `go test ./...` (unit + integration gabbro_test), `npm run typecheck/lint/test -- --run/build`, `make verify`, `make e2e`.
- Результаты: все PASS. Domain-тесты валидации, usecase (pending + фото, откат файлов при ошибке БД, 415), httpapi (201-контракт, 400 details, 413, 415 без создания отзыва, 429 на 6-м), postgres integration (create/AddPhotos/ListApproved/каскад/CHECK), frontend: форма и список под тестами (206 Vitest всего), E2E отзывов 3 passed.
- Известные проблемы: нет.