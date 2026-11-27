# TASK-052 — Nominatim-клиент (геокодинг) + endpoint geocode

- **Статус:** DONE
- **Этап:** 5
- **Зависимости:** TASK-050 (`platform.Geocoder`), TASK-051 (rate limit)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Бриф; §13.3 (текстовый адрес → Nominatim), §15 (timeout/HTTP errors/пустой ответ/валидация/кэш/секреты), API.md §3/§26 (502 `{service:"nominatim"}`), §9 (валидация), D-006.

## Необходимые тесты (§39–40)
- Unit (`platform/nominatim`, httptest): успех (разбор `lat/lon/display_name`, корректный путь `/search?q=…&format=jsonv2…`, заголовок `User-Agent`), `[]` → пустой результат без ошибки, HTTP 5xx/4xx → `*platform.UnavailableError{Service:"nominatim"}`, битый JSON → ошибка, таймаут → ошибка, пустой запрос → ошибка; **кэш**: повторный запрос без второго HTTP-вызова.
- Unit (usecase): `GeocodeUsecase.Search` — валидация `q` (3…200) → `ValidationError`; проброс ошибки внешнего сервиса.
- HTTP (`httpapi`): `GET /api/delivery/geocode` — `200 {items:[{lat,lon,display_name}]}`, пустой список → `200 {items:[]}`, `400` (пустой/короткий q), `502` Nominatim.
- Regression: `go vet` + все Go-тесты, `make verify`.

## Цель
Серверный геокодинг адреса через Nominatim (frontend не ходит во внешний API напрямую — §13.4/§15), с timeout/кэшем/User-Agent и публичным `GET /api/delivery/geocode?q=` (аддитивное расширение контракта, D-014).

## Контекст (только релевантное!)
- §13.3: пользователь вводит адрес текстом → Nominatim; §13.4: расчёт только на backend.
- §15: timeout, HTTP errors, пустой ответ, валидация, кэш, не падать при недоступности, без секретов.
- API.md §5.10 (новый, D-014): `GET /api/delivery/geocode?q=<3…200>` → `{items:[{lat,lon,display_name}]}`; ошибки `400`, `429`, `502`, `500`. Лимит 60/ч/IP (§8).
- D-006: `NOMINATIM_URL` в env; Nominatim требует идентифицирующий `User-Agent` (env `NOMINATIM_USER_AGENT`).

## Входные данные
- `platform/platform.go` (`Geocoder`, `GeocodeResult`), `httpapi/ratelimit.go` (TASK-051), `httpapi/router.go`/`handlers.go`/`errors.go`, `config/config.go`, `cmd/server/main.go`.

## Разрешено изменять (allowed files)
- `backend/internal/platform/nominatim/nominatim.go` (новый) + `nominatim_test.go` (новый); `backend/internal/usecase/geocode.go` (новый) + `geocode_test.go` (новый); `backend/internal/httpapi/geocode.go` (новый) + `geocode_test.go` (новый); правки `httpapi/router.go`, `config/config.go`, `cmd/server/main.go`, `.env.example`, `docs/API.md` (новый §5.10, D-014), `docs/ARCHITECTURE.md`, `docs/tasks/TASK-052.md`, `docs/TEST_PLAN.md`, `docs/DECISIONS.md`.

## Запрещено (forbidden)
- Менять существующие DTO/формулы quote/orders; вызывать Nominatim с фронтенда; хранить ключи/секреты; TODO/заглушки; трогать frontend (TASK-053).

## Критерии готовности (acceptance criteria)
- [ ] `platform/nominatim.Client` реализует `platform.Geocoder`: timeout, кэш по нормализованному запросу, `User-Agent`, разбор `lat/lon/display_name`, пустой ответ → `[]`, сбои → `*platform.UnavailableError{Service:"nominatim"}`; невалидный запрос отклоняется до HTTP.
- [ ] `GET /api/delivery/geocode` по API.md §5.10 с валидацией `q` и ошибками §26; rate limit 60/ч/IP.
- [ ] Unit+HTTP тесты PASS; `gofmt`/`go vet`/`go test ./...`/`make verify` — PASS; отчёт заполнен.
- [ ] API.md обновлён (аддитивно) и D-014 зафиксировано.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO/backend && gofmt -l . && go vet ./... && go test ./..."
# curl smoke: GET '/api/delivery/geocode?q=Борисов'
```

## Ожидаемый результат
- Backend-геокодинг готов; TASK-053 использует его в Leaflet UI.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `gofmt -l`, `go vet ./...`, `go test ./...`; smoke на реальном Nominatim (curl GET /api/delivery/geocode)
- Результаты: PASS — `platform/nominatim` (User-Agent, timeout 5c, кэш 24 ч, пустой ответ → `[]`, битые записи отбрасываются, `HTTP≠200`/битый JSON/таймаут → `UnavailableError{nominatim}`); `usecase.GeocodeUsecase` (q 3…200 → `ValidationError`); `GET /api/delivery/geocode` (API.md §5.10, D-014): `200 {items:[{lat,lon,display_name}]}`, пустой список → 200, 400/429/502; smoke: «Борисов» → 5 кандидатов. API.md v1.1 — аддитивно; D-014 в DECISIONS.md.
- Известные проблемы: нет.
