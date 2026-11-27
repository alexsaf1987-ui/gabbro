# TASK-261 — Seed-оверрайды настроек через `SEED_SETTINGS_OVERRIDES` для демо-профиля (backend)

- **Статус:** DONE 2026-09-20
- **Этап:** 28
- **Зависимости:** none (TASK-260 параллельно; использование — в TASK-263)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Go (seed, pgx/v5), env-конфигурация; понимание D-005 (настройки — данные, D-004 расчёты на сервере).

## Необходимые тесты (§39–40)
- Unit: парсинг `SEED_SETTINGS_OVERRIDES` (валидный JSON, пусто, мусор → понятная ошибка).
- Integration (test-БД): seed с оверрайдами апсертит указанные ключи и не трогает остальные; повторный запуск идемпотентен; без переменной поведение прежнее (0 изменений на существующей БД).

## Цель
Дать деплою способ задать демо-значения настроек (телефон/email/адрес/координаты склада) без правки кода seed: переменная окружения `SEED_SETTINGS_OVERRIDES` (JSON-объект «ключ → значение») применяется после базовых настроек как upsert (D-050 решение 3). Прод не задаёт переменную — поведение прежнее.

## Контекст (только релевантное!)
- D-050: контакты/склад демо — данные, не код; UI берёт их из `GET /api/settings/public` (§5.9, TASK-143/D-031).
- Seed сегодня: `backend/internal/seed/seed.go` — `settings` карта, `INSERT … ON CONFLICT (key) DO NOTHING` (ручные правки не перетирает).
- DATABASE.md §2.10 — ключи настроек (`contact_phone`, `contact_email`, `contact_address`, `warehouse_lat`, `warehouse_lon`, `warehouse_address`, …); контракт не меняется.
- Значения для демо задаёт TASK-263 на демо-хосте (не в репо); в `.env.example` — пустое значение с пояснением (§35 — секреты/значения вне репо).
- Валидация телефона (домен) допускает `+` и 9–15 цифр — `+7 (495)…` проходит; валидацию не менять.

## Входные данные
- `backend/internal/seed/seed.go` (+ `seed_test.go`), `backend/cmd/seed/main.go`.
- `docker-compose.prod.yml` (env для сервисов; в TASK-263 туда добавится переменная), `.env.example`.
- `docs/ENVIRONMENT.md` — описание переменных среды.

## Разрешено изменять (allowed files)
- `backend/internal/seed/seed.go` (+ `seed_test.go` — unit-тесты разбора).
- `backend/internal/postgres/seed_overrides_test.go` (новый) — интеграционный тест по образцу остальных integration-тестов этого пакета (свойства seed проверяются там же, где и интеграция БД).
- `backend/cmd/seed/main.go` (если переменная читается там — по архитектуре seed-пакета).
- `.env.example`, `docs/ENVIRONMENT.md` (раздел про `SEED_SETTINGS_OVERRIDES`).
- `docker-compose.prod.yml` — только добавление env-переменной в сервис seed (пустой дефолт).

## Запрещено (forbidden)
- Миграции, `DATABASE.md`/`API.md`, домен/валидация, httpapi, frontend.
- Значения демо-контактов в репозитории (только на хосте демо, §35).
- Изменение поведения seed при пустой переменной (идемпотентность/`ON CONFLICT DO NOTHING` — как есть).

## Критерии готовности (acceptance criteria)
- [ ] `SEED_SETTINGS_OVERRIDES=''` — seed ведёт себя ровно как сейчас (тесты green, прод-дефолт).
- [ ] `SEED_SETTINGS_OVERRIDES='{"contact_phone":"+7 (495) 000-00-00"}'` — после seed ключ содержит новое значение (upsert), остальные ключи не изменены.
- [ ] Некорректный JSON → seed падает с понятной ошибкой до записи в БД; недопустимый ключ (не из §2.10) → ошибка/отказ (не молча).
- [ ] Повторный запуск с теми же оверрайдами — идемпотентен; без переменной на уже засеянной БД — 0 изменений.
- [ ] `make verify` зелёный; `docker compose config -q` проходит.

## Команды проверки
```bash
make verify
# интеграционно на dev-БД (WSL):
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO && go test ./backend/internal/seed/... -count=1"
```

## Ожидаемый результат
- Деплой демо (TASK-263) сможет одной переменной задать московские контакты/склад; прод — без переменной, прежний seed.

## Отчёт (заполняется после исполнения)
- Статус: **DONE 2026-09-20**
- Команды: `go vet ./...` — OK; `go test ./internal/seed/...` — ok; `go test ./internal/postgres/ -run TestSeed -count=1` — 2 PASS (в т.ч. новый `TestSeedSettingsOverridesIntegration`); `make verify` — PASS; `docker compose config -q` — OK.
- Результаты:
  - `seed.ParseSettingsOverrides`: пусто/пробелы → nil (прежнее поведение); JSON-объект валидируется по замороженному набору §2.10 (9 ключей), типы значений и диапазоны (широта/долгота/НДС 0…100); мусор/массив/null/неизвестный ключ/чужой тип → понятная ошибка.
  - `seed.Options` + `seed.RunWithOptions`; `Run` оставлен как обёртка (совместимость с существующими вызовами, `cart_test.go` не тронут). Оверрайды применяются в той же транзакции после базовых настроек: `INSERT … ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, порядок ключей детерминирован; счётчик `Stats.SettingsOverrides`.
  - `cmd/seed`: `SEED_SETTINGS_OVERRIDES` разбирается до подключения к БД (мусор не запускает транзакцию); лог содержит `settings_overrides`.
  - `.env.example`, `docs/ENVIRONMENT.md` — переменная описана (значения демо — только в `.env` хоста, §35). В `docker-compose.prod.yml` сервиса seed нет (seed запускается шагом 9 `deploy.sh` через `go run`), поэтому переменная передаётся окружением на dev-машине (TASK-263); правка compose не требуется.
  - Тесты: 11 unit-кейсов разбора + интеграционный (апсерт 6 ключей, неизменность `company_name`/`vat_rate_percent`, 9 ключей всего, идемпотентный повтор, ручная правка не перетирается без переменной).
- Известные проблемы: нет.
