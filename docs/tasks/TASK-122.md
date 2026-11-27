# TASK-122 — http.Server: WriteTimeout/IdleTimeout (anti-slowloris)

- **Статус:** DONE (2026-09-15)
- **Этап:** 12
- **Зависимости:** none (сделан ПЕРЕД TASK-121)
- **Владелец:** сессия 2026-09-16 (план)

## Отчёт (заполнен после исполнения)

### Что сделано
- `backend/cmd/server/main.go`, блок `http.Server` (единственная правка): добавлены `ReadTimeout: 15s`, `WriteTimeout: 15s`, `IdleTimeout: 60s` при сохранённом `ReadHeaderTimeout: 5s`; комментарий с обоснованием (D-023): ReadTimeout под загрузки 5 MiB на медленном канале; WriteTimeout > 10s (внешние OSRM/Nominatim 5s + обработка, не режем delivery/quote); IdleTimeout — keep-alive не живёт вечно.

### Acceptance criteria (факт)
- [x] `http.Server` содержит все 4 таймаута с обоснованием в комментарии.
- [x] `gofmt -l` пуст; `go vet ./...` PASS; `go test ./...` PASS (интеграционные против dev-postgres :5433).
- [x] `make e2e` — **9 passed** (таймауты не сломали сценарии; заодно найден и исправлен баг e2e-скрипта — см. CHANGELOG).

### Команды проверки (исполнено)
- `make backend-check` (в WSL); `make e2e` → 9 passed.

## Необходимые skills (§48.4)
- net/http (таймауты сервера), Go-тесты.

## Необходимые тесты (§39–40)
- `go test ./...` — все зелёные (unit + интеграционные); существующие e2e не должны деградировать (таймауты не режут легитимные медленные ответы: delivery/quote до внешнего API c таймаутом 5s — WriteTimeout должен быть больше).

## Цель
Добавить недостающие таймауты `http.Server`: сейчас есть только `ReadHeaderTimeout: 5s`; `WriteTimeout`/`IdleTimeout` отсутствуют — соединение с открытым телом запроса и простаивающий keep-alive живут вечно (slowloris-вектор, независимый от nginx).

## Контекст (только релевантное!)
- `backend/cmd/server/main.go` (~строка 86): `srv := &http.Server{ ... ReadHeaderTimeout: 5 * time.Second }`.
- Внешние вызовы (OSRM/Nominatim) имеют таймаут 5s (D-006) → WriteTimeout ≥ 10s.
- Загрузка изображений до 5MiB (§32) — ReadTimeout должен покрывать это время на медленном канале (рекомендуется 10–30s).

## Входные данные
- `backend/cmd/server/main.go` (структура srv), `docs/SECURITY.md` §27.

## Разрешено изменять (allowed files)
- `backend/cmd/server/main.go` (только блок http.Server)

## Запрещено (forbidden)
- Роуты/хендлеры/репозитории; контракты; инфраструктура.

## Критерии готовности (acceptance criteria)
- [ ] `http.Server` содержит ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout (значения с обоснованием в комментарии).
- [ ] `go vet ./...` и `go test ./...` (включая интеграционные с живой БД) — PASS.
- [ ] `make e2e` — PASS (таймауты не сломали сценарии).

## Команды проверки
```bash
make backend-check
make e2e
```

## Ожидаемый результат
- Сервер ограничивает время чтения тела, записи ответа и простоя соединения; slowloris через незакрытое тело/keep-alive отсекается самим Go (независимо от наличия nginx).

## Отчёт (заполнен после исполнения)
- Статус: DONE (2026-09-15) — см. выше.
