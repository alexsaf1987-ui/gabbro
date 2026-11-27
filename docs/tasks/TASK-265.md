# TASK-265 — Геокодинг демо-профиля: NOMINATIM_COUNTRY_CODES (дефект, найденный TASK-263)

- **Статус:** DONE 2026-09-21
- **Этап:** 28
- **Зависимости:** TASK-263 (смоук выявил дефект; после TASK-265 TASK-263 перезапускается)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go (config/env, net/http, pgx не затрагивается), тесты Nominatim-клиента; понимание D-006/D-032/D-033/D-050.

## Необходимые тесты (§39–40)
- Unit: `config.Load` — дефолт `by`, значение из env (`ru`); Nominatim-клиент — `countrycodes` в запросе (`ru`/`by`, пустое значение = параметр не отправляется).
- Регрессия: существующие тесты Nominatim/httpapi/geocode зелёные без изменений (дефолт `by`).
- Функциональная: на демо-стенде `GET /api/delivery/geocode?q=Мытищи` возвращает кандидата (после деплоя TASK-263).

## Цель
Устранить дефект, найденный смоуком TASK-263: Nominatim-запрос всегда содержит `countrycodes=by` (D-032), поэтому на демо-профиле «Москва» поиск адреса возвращает пустой список. Сделать список стран конфигурируемым через env `NOMINATIM_COUNTRY_CODES` (дефолт `by` — поведение прода/дефолта не меняется; демо задаёт `ru`).

## Контекст (только релевантное!)
- D-032: `countrycodes=by` — ограничение поиска Беларусью (склад в Борисове). D-033: viewbox-смещение к складу. D-050: демо-профиль «Москва» — склад в Москве, тексты/подсказки РФ; серверный геокодинг должен находить российские адреса.
- Смоук TASK-263: `GET /api/delivery/geocode?q=Мытищи` на демо → `{"items":[]}` (Nominatim напрямую с `countrycodes=ru` отдаёт результат); пустой ответ кэшируется на 24 ч (`DefaultTTL`), поэтому после фикса нужен рестарт backend (деплой это делает).
- Контракты `API.md`/`DATABASE.md` не меняются (это env-конфигурация, §5.10 остаётся прежним).

## Входные данные
- `backend/internal/platform/nominatim/nominatim.go` — `Geocode` (жёсткий `params.Set("countrycodes", "by")`), `New`, `WithViewbox`, кэш.
- `backend/internal/config/config.go` — поля/`Load` (по образцу `NominatimUserAgent`).
- `backend/cmd/server/main.go` — сборка клиента (`nominatim.New(...).WithViewbox(...)`).
- `backend/internal/platform/nominatim/nominatim_test.go` — образец тестов запроса.
- `.env.example`, `docs/ENVIRONMENT.md`, `docs/DEPLOY.md` (демо-раздел), `scripts/deploy/deploy.sh` (DRY RUN/итог — печать переменной).

## Разрешено изменять (allowed files)
- `backend/internal/platform/nominatim/nominatim.go` (+ `nominatim_test.go`) — поле/метод `WithCountryCodes`, параметр запроса.
- `backend/internal/config/config.go` (+ `config_test.go`) — `NominatimCountryCodes` (`NOMINATIM_COUNTRY_CODES`, дефолт `by`).
- `backend/cmd/server/main.go` — проброс конфигурации в клиент.
- `.env.example`, `docs/ENVIRONMENT.md`, `docs/DEPLOY.md` — описание переменной (демо `ru`).
- `scripts/deploy/deploy.sh` — печать/проброс `NOMINATIM_COUNTRY_CODES` (дефолт `by`).
- `docs/tasks/TASK-265.md`, `docs/TASKS.md`, `docs/DEVELOPMENT_PLAN.md`, `docs/CHANGELOG.md` — отчёты/реестр.

## Запрещено (forbidden)
- `API.md`/`DATABASE.md`, миграции, домен/usecase/httpapi, frontend, изменение дефолтного поведения (`by` остаётся дефолтом).
- Правка кэша/таймаутов Nominatim вне объёма; секреты в репо.

## Критерии готовности (acceptance criteria)
- [ ] Дефолт без переменной — `countrycodes=by` (байт-в-байт прежний запрос; существующие тесты зелёные).
- [ ] `NOMINATIM_COUNTRY_CODES=ru` → запрос содержит `countrycodes=ru`; пустое значение (`NOMINATIM_COUNTRY_CODES=`) → параметр не отправляется.
- [ ] `config.Load` читает переменную (unit-тест: дефолт/значение).
- [ ] `make verify` зелёный.
- [ ] На демо после перевыпуска (TASK-263, перезапуск): `GET /api/delivery/geocode?q=Мытищи` → непустой список; смоук TASK-263 PASS.

## Команды проверки
```bash
make verify
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO/backend && go test ./internal/platform/nominatim/... ./internal/config/... -count=1"
# после деплоя демо:
curl -s 'https://45.144.179.134.sslip.io/api/delivery/geocode?q=%D0%9C%D1%8B%D1%82%D0%B8%D1%89%D0%B8'
```

## Ожидаемый результат
- Геокодинг настраивается под рынок демо; прод/дефолт не изменены. TASK-263 перезапускается и закрывается.

## Отчёт (заполняется после исполнения)
- Статус: **DONE 2026-09-21**
- Команды: `go vet ./...`; `go test ./internal/platform/nominatim/... ./internal/config/... -count=1` — ok; `make verify` — PASS; демо-перевыпуск (TASK-263, вторая попытка); `GET /api/delivery/geocode?q=Мытищи` на демо; смоук TASK-263 (moscow).
- Результаты:
  - `config.Load`: `NOMINATIM_COUNTRY_CODES` читается через `os.LookupEnv` — не задана → `by` (прежнее поведение D-032), задана `ru` → `ru`, задана пустой → фильтр отключён; поле `NominatimCountryCodes`; unit-тест на все три случая.
  - Nominatim-клиент: поле `countryCodes` (дефолт `by` в `New`), метод `WithCountryCodes`; параметр `countrycodes` отправляется только при непустом значении; `cmd/server` прокидывает конфигурацию. Тесты: `ru` в запросе, пустое значение — параметр отсутствует; существующие тесты (в т.ч. `countrycodes=by`) зелёные без правок.
  - Документация: `.env.example`, `ENVIRONMENT.md` (прод-пункт + таблица демо), `DEPLOY.md` (демо: `NOMINATIM_COUNTRY_CODES=ru` в `.env` хоста и идемпотентная команда добавления). На демо-хосте переменная добавлена, backend перезапущен деплоем.
  - **Проверка на демо:** `GET /api/delivery/geocode?q=Мытищи` → непустой список; смоук TASK-263 (moscow) — **82/82 PASS**, включая «Геокодинг: кандидат „Мытищи“ выбран» и серверный расчёт доставки **1 089,12 ₽**.
- Известные проблемы: нет. Прод/дефолт не изменены (без переменной — `by`).
