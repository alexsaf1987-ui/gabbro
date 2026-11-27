# TASK-271 — Seed-оверрайды тарифов доставки SEED_TARIFF_OVERRIDES: российские ставки демо (backend)

- **Статус:** DONE
- **Этап:** 30
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go/seed (`internal/seed`, pgx/v5, транзакция seed) + симметрия с `SEED_SETTINGS_OVERRIDES` (TASK-261) + `scripts/deploy/deploy.sh` (шаг 9).

## Необходимые тесты (§39–40)
- Unit: `ParseTariffOverrides` — пусто → nil; валидный JSON; мусор/массив/null; пустое имя тарифа; неизвестное поле; неверные типы; ставки < 0; `max_weight_kg` ≤ 0; пустой объект полей.
- Integration (PostgreSQL): оверрайд обновляет существующий тариф по имени, остальные не тронуты; повторный запуск идемпотентен; ненайденное имя → ошибка без частичных изменений (транзакция откатывается); без переменной тарифы, отредактированные админом, не перетираются.

## Цель
Добавить воспроизводимый механизм демо-оверрайдов тарифов доставки `SEED_TARIFF_OVERRIDES` (по образцу `SEED_SETTINGS_OVERRIDES`, D-050 решение 3): сид обновляет существующие тарифы по имени. Конкретные российские значения применяются на демо-выпуске (TASK-273), в репозиторий не коммитятся.

## Контекст (только релевантное!)
- Запрос владельца (2026-09-21): «Расчёт за транспорт ориентируйся на российские ставки!». Причина: демо-профиль «Москва» показывает «₽», но числа тарифов — seed-заглушки BY (`5000 + 100/км`, `10000 + 150/км`, `20000 + 250/км`), т.е. в рублях очевидно нереалистичны.
- Решения: **D-005** (тарифы — данные: seed + админка), **D-050** решение 3 (демо-данные — seed-оверрайды, значения только в env хоста, §35), **D-053** решение 2 (новый `SEED_TARIFF_OVERRIDES`; предложенные российские значения — в DECISIONS.md).
- Контракты: `DATABASE.md` §2.9 (`delivery_tariffs`), §5 (идемпотентность seed) — не меняются; `API.md` не меняется; формула §4 `base + per_km × км` и выбор транспорта — не меняются.
- Образец: `Options.SettingsOverrides`, `ParseSettingsOverrides`, `RunWithOptions` (UPSERT настроек), `cmd/seed`, `deploy.sh` шаг 9.

## Входные данные
- `backend/internal/seed/seed.go` — `Options`, `RunWithOptions`, `ParseSettingsOverrides`, таблица `tariffs` (имена: «До 1.5 т», «До 5 т», «До 20 т»).
- `backend/internal/seed/seed_test.go` — образец unit-тестов; `backend/internal/postgres/seed_overrides_test.go` — образец integration.
- `backend/cmd/seed/main.go`, `scripts/deploy/deploy.sh` (строка `SEED_SETTINGS_OVERRIDES`), `.env.example`, `docs/ENVIRONMENT.md`, `docs/DEPLOY.md`.

## Разрешено изменять (allowed files)
- `backend/internal/seed/seed.go`
- `backend/internal/seed/seed_test.go`
- `backend/internal/postgres/seed_overrides_test.go`
- `backend/cmd/seed/main.go`
- `scripts/deploy/deploy.sh`
- `.env.example`
- `docs/ENVIRONMENT.md`
- `docs/DEPLOY.md`
- `docs/TEST_PLAN.md` (попутно — новые тест-кейсы)

## Запрещено (forbidden)
- `API.md`, `DATABASE.md`, миграции — не трогать (схема не меняется).
- Формула расчёта/выбор транспорта (`internal/domain/delivery.go`, usecase), admin API/UI, frontend.
- Менять базовый seed-набор тарифов (`tariffs`) и его значения — прод не должен измениться.
- Коммитить конкретные демо-значения/секреты (только пример-заглушка в `.env.example`).

## Критерии готовности (acceptance criteria)
- [ ] Формат `SEED_TARIFF_OVERRIDES`: JSON-объект «имя тарифа → объект с полями `max_weight_kg`/`base_rate_minor`/`per_km_rate_minor`/`is_active`»; ненайденное имя тарифа — ошибка, транзакция откатывается; пустая строка = nil (прежнее поведение).
- [ ] Юнит- и интеграционные тесты из «Необходимые тесты» — PASS.
- [ ] `deploy.sh` прокидывает `SEED_TARIFF_OVERRIDES` в `cmd/seed` (шаг 9) и печатает его в DRY RUN; пусто = прежнее поведение.
- [ ] `.env.example`, `ENVIRONMENT.md`, `DEPLOY.md` описывают переменную (с примером без реальных демо-значений).
- [ ] `gofmt`, `go vet ./...`, `go test ./...`, `make verify` — PASS; на проде/в базовом seed ничего не изменено.

## Команды проверки
```bash
cd backend && go test ./internal/seed/ -run Tariff -v
cd backend && go test ./internal/postgres/ -run Seed -v   # нужен postgres:5433 (docker compose up -d postgres)
cd backend && go vet ./... && go test ./...
DEPLOY_DRY_RUN=1 SEED_TARIFF_OVERRIDES='{"До 1.5 т":{"base_rate_minor":500000}}' \
  DEPLOY_HOST=gabbro-demo DEPLOY_HOST_NAME=45.144.179.134 bash scripts/deploy/deploy.sh
make verify
```

## Ожидаемый результат
- Сид умеет переопределять тарифы по имени; TASK-273 выпускает демо со ставками «До 1.5 т — 5 000 ₽ + 50 ₽/км, До 5 т — 10 000 ₽ + 70 ₽/км, До 20 т — 25 000 ₽ + 110 ₽/км».
- Прод и базовый seed не изменены; механизм симметричен настройкам (`SEED_SETTINGS_OVERRIDES`).

## Отчёт (заполняется после исполнения)
- Статус: DONE 2026-09-21
- Команды: `gofmt`/`go vet`/`go build ./cmd/...`; `go test ./internal/seed/ -run TestParseTariffOverrides -v`; `go test ./internal/postgres/ -run "TestSeedTariffOverridesIntegration|TestSeedSettingsOverridesIntegration" -v`; `DEPLOY_DRY_RUN=1 … bash scripts/deploy/deploy.sh`; `make verify` (WSL).
- Результаты: PASS. Unit — `ParseTariffOverrides` (12 подтестов); integration — `UPDATE` трёх тарифов по имени, ненайденное имя → ошибка и откат, повторный запуск идемпотентен, без переменной ручные правки не перетираются. Демо-выпуск TASK-273 применил `tariff_overrides=3` (5 000/50, 10 000/70, 25 000/110); прод-тарифы не изменились; DRY RUN печатает `SEED_TARIFF_OVERRIDES`.
- Известные проблемы: нет.
