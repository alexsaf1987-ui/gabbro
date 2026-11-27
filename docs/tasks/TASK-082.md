# TASK-082 — Uploads (MIME/размер/безопасные имена)

- **Статус:** DONE
- **Этап:** 8
- **Зависимости:** TASK-080 (фото отзывов), TASK-071 (filestore/статика /uploads/, D-018)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go: файловое хранилище с проверкой сигнатуры (не Content-Type), лимитами, uuid-именами, protection от path traversal.

## Необходимые тесты (§39–40)
- unit: filestore — сохранение в подкаталог `reviews/`, отклонение исполняемого файла, uuid-имена, traversal-safe delete.
- httpapi: POST /api/reviews с вредным файлом → 415 и отзыв не создаётся; файл >5 MiB → 413.
- E2E: вредный файл через API → 415, count в БД не меняется (§32).

## Цель
Загрузка фотографий отзывов по D-018: безопасные имена `reviews/<uuid>.<ext>`, тип только по сигнатуре (исполняемые файлы запрещены §20/§32), лимит ≤5 MiB, статика /uploads/ отдаёт только изображения.

## Контекст (только релевантное!)
- API.md §5.7 (photos[] 0…5, ≤5 MiB, jpeg/png/webp по сигнатуре — не по заголовку), §9 (изображения: «проверка сигнатуры, не только заголовка»), §32 (ограничение размера, MIME-проверка, безопасное имя файла, невозможность загрузить исполняемый файл, lazy loading), §20 (проверка загружаемых изображений).
- DATABASE.md §2.8 (mime_type CHECK IN jpeg/png/webp, size_bytes CHECK BETWEEN 1 AND 5242880, file_path UNIQUE).
- D-018 (UUID-имена, MIME по сигнатуре, лимиты 10/5 MiB, статика /uploads/ только изображений) — уже реализовано; этот таск закрывает пробел для отзывов и усиливает тестами.

## Входные данные
- `backend/internal/platform/filestore` (MaxReviewPhotoBytes=5 MiB, DetectImageMIME, Save/Delete с isWithinRoot), `backend/internal/httpapi/uploads.go` (serving только изображений, no listing).

## Разрешено изменять (allowed files)
- `backend/internal/platform/filestore/filestore_test.go` (TestStoreSaveReviewPhotos — новые тесты).
- Косвенно: `backend/internal/httpapi/reviews.go` (лимит тела = 5×5 MiB + поля; per-file LimitReader + DetectImageMIME), `backend/internal/usecase/review.go` (откат файлов при ошибке БД).

## Запрещено (forbidden)
- Менять логику filestore (DetectImageMIME/uuid/Delete) и статики /uploads/ — они уже под тестами D-018; менять контракты.

## Критерии готовности (acceptance criteria)
- [x] Фото отзывов: подкаталог `reviews/`, имена `uuid.ext`, mime по сигнатуре, отклонение скриптов/не-изображений (415), лимит 5 MiB (413), максимум 5 файлов (400).
- [x] При ошибке БД после сохранения файлов — best-effort удаление (нет сирот в uploads).
- [x] E2E: POST /api/reviews с `evil.sh` → 415, счётчик reviews в БД не меняется; `huge.png` >5 MiB → 413.

## Команды проверки
```bash
go test ./internal/platform/filestore/... ./internal/httpapi/...   # unit
make e2e   # reviews.spec.ts «вредный файл отклоняется сервером»
```

## Ожидаемый результат
- Вредные файлы (исполняемые скрипты, подделанные расширения) не сохраняются и не публикуются; uploads без сирот.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `go test ./internal/platform/filestore/...`, `go test ./internal/httpapi/...`, `go test ./internal/postgres/...` (CHECK mime/size в БД), `make e2e`.
- Результаты: PASS. Filestore: Save в `reviews/` (webp), отклонение скрипта по сигнатуре, изоляция подкаталогов products/reviews, delete; httpapi: 415 для shell-скрипта (без создания отзыва), 413 >5 MiB, 400 для 6 файлов; postgres: CHECK на rating/text/phone в БД; E2E: 415/413 без изменения счётчика reviews.
- Известные проблемы: нет.