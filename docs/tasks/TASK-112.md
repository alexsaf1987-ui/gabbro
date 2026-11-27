# TASK-112 — Прод-баг: отзыв с фото — 500 (права uploads-тома)

- **Статус:** DONE (2026-09-17)
- **Этап:** 11
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Docker/Docker Compose (прод-деплой, `docker volume`), `scripts/deploy/deploy.sh`.
- Диагностика по логам контейнера (`docker logs`), проверки через `curl -sk https://192.168.100.170`.
- Bash: сложные проверки — скрипт-файлом в `tmp/` (gitignored), не inline.

## Необходимые тесты (§39–40)
- Прод-смоук (обязателен, воспроизводит дефект владельца):
  - `POST /api/reviews` multipart с реальным jpeg/png → **201**, `GET /api/reviews` отдаёт фото, `/uploads/reviews/<uuid>.<ext>` → **200**.
  - `POST /api/admin/products/{id}/images` (или актуальный endpoint §6.10) с изображением → успех, файл отдаётся по `/uploads/...`.
  - Отзыв без фото → **201** (регресс-проверка).
- Юнит-тесты `filestore` и reviews не меняются (логика корректна — баг инфраструктурный).

## Цель
Устранить 500 при отправке отзыва с фотографией на проде: каталог тома `/app/uploads` принадлежит `root`, контейнер backend работает под `uid 10001(app)`; деплой-процедура должна идемпотентно выставлять владельца тома и прод должен принимать загрузки (отзывы и товары).

## Контекст (только релевантное!)
- Замечание владельца (`Downloads/Screenshot 2026-09-17 185442.png`): форма отзыва с фото → «Внутренняя ошибка».
- Диагностика (лог `docker logs gabbro-prod-backend-1`, 2026-09-16/17):
  `{"msg":"reviews","error":"filestore mkdir: mkdir /app/uploads/reviews: permission denied"}` → `POST /api/reviews` 500; отзыв без фото — 201.
- `docker exec gabbro-prod-backend-1 id` → `uid=10001(app)`; `ls -la /app/uploads` → `root root`, запись запрещена; том `gabbro-prod_uploads` создан root-процессом.
- D-018: filestore пишет в `UPLOADS_DIR` (`/app/uploads`), подкаталоги `products/`, `reviews/`; лимиты/сигнатуры корректны.
- D-022: прод = 3 контейнера; `docker-compose.prod.yml` монтирует `uploads:/app/uploads`; `docker/Dockerfile.backend` — `USER app`.
- Правило §27/§35: секреты только в `.env`; том и права — часть прод-инфраструктуры.

## Входные данные
- `docker-compose.prod.yml`, `docker/Dockerfile.backend`, `scripts/deploy/deploy.sh`, `docs/DEPLOY.md`.
- Логи и факты диагностики (выше) — воспроизводить не с нуля, а подтвердить до правки.
- `.env` на VPS (`/opt/gabbro/.env`, chmod 600) — не читать в чат, не копировать в git.

## Разрешено изменять (allowed files)
- `scripts/deploy/deploy.sh` (идемпотентный шаг выравнивания владельца тома до `up -d`)
- `docker-compose.prod.yml` (при необходимости: init-шаг/`user`-политика тома)
- `docs/DEPLOY.md` (диагностика и фикс)
- `tmp/` — скрипты прод-смоуков (multipart-загрузка)

## Запрещено (forbidden)
- `chmod 777`/снятие `USER app` — запрещено (ослабление безопасности, §27).
- Правки логики `filestore`, reviews, API/DATABASE (баг не в них).
- Чтение/вывод секретов из `.env` и админ-пароля; коммит файлов с секретами.
- Правки dev-стека (`docker-compose.yml`) без необходимости.

## Критерии готовности (acceptance criteria)
- [ ] `deploy.sh` идемпотентно выставляет владельца тома `uploads` = `10001:10001` (например, одноразовый `alpine`-контейнер с `chown -R`) до запуска backend; повторный запуск не ломает права.
- [ ] После деплоя на проде: `POST /api/reviews` с jpeg/png из формы → **201**, запись в `review_photos`, `/uploads/reviews/<uuid>.<ext>` → **200** (проверено `curl`).
- [ ] Загрузка изображения товара через админку на проде → успех, файл по `/uploads/...` → **200** (тот же filestore — регресс).
- [ ] Отзыв без фото по-прежнему → **201**; вредный/большой файл → **415/413** (D-018 не нарушен).
- [ ] `docs/DEPLOY.md` дополнен разделом диагностики «uploads: permission denied».
- [ ] Preflight `deploy.sh` (чистое дерево, master, verify-stamp) и `make verify` — PASS.

## Команды проверки
```bash
# диагностика (до правки)
ssh proxsmax "docker exec gabbro-prod-backend-1 id; ls -la /app/uploads; docker logs gabbro-prod-backend-1 --tail 50 | grep -i uploads"
# деплой (в WSL, из корня репо; deploy.sh сам прогоняет preflight)
bash scripts/deploy/deploy.sh
# прод-смоук (скрипт-файл в tmp/, напр. tmp/check-review-upload.sh, запуск: wsl -d Ubuntu -- bash tmp/check-review-upload.sh)
curl -sk -F "name=Проверка" -F "phone=+375291234567" -F "rating=5" -F "text=Проверка загрузки фото после фикса" \
  -F "photos[]=@tmp/test-photo.png;type=image/png" https://192.168.100.170/api/reviews
curl -sk -o /dev/null -w '%{http_code}\n' https://192.168.100.170/uploads/reviews/<uuid>.png
```

## Ожидаемый результат
- Прод принимает фотографии отзывов и изображения товаров; том `uploads` принадлежит сервисному пользователю при каждом деплое.
- Причина и фикс задокументированы в DEPLOY.md; повторное появление ловится прод-смоуком.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: диагностика — `ssh proxsmax "docker exec gabbro-prod-backend-1 id; docker exec gabbro-prod-backend-1 ls -la /app/uploads; docker logs gabbro-prod-backend-1 --tail 100 | grep -i uploads"`; фикс — шаг [6/9] `scripts/deploy/deploy.sh` (тот же chown выполнен вручную: `docker volume create gabbro-prod_uploads && docker run --rm --user root --entrypoint chown -v gabbro-prod_uploads:/app/uploads gabbro-prod-backend:latest -R 10001:10001 /app/uploads`); прод-смоук — `wsl -d Ubuntu -- bash tmp/check-prod-uploads.sh`; затем `bash scripts/deploy/deploy.sh` и повторный смоук.
- Результаты: подтверждена причина (`uid=10001(app)`, `/app/uploads` — `root:root`, `filestore mkdir ... permission denied`). После chown: владелец тома `10001:10001`; `POST /api/reviews` с PNG → **201**, файл `/uploads/reviews/<uuid>.png` → **200**; отзыв без фото → **201**; вредный файл → **415**; 6 MiB → **413**; админ-загрузка изображения товара → **201**, URL → **200**. Тестовые данные удалены. `deploy.sh` с новым шагом — PASS (идемпотентно, chown повторно прошёл), после деплоя смоук повторён: все PASS; `make verify` — PASS.
- Известные проблемы: нет (тестовые отзывы/изображение удалены best-effort после смоука).
