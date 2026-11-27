# TASK-101 — Security review (§27)

- **Статус:** IN_PROGRESS
- **Этап:** 10
- **Зависимости:** TASK-100 (аудит PASS — базис для безопасности)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Security review по списку §27: смоук-проверка каждой позиции фактическими командами (curl/psql/grep), исправление найденных пробелов, повторяемый скрипт проверки.

## Необходимые тесты (§39–40)
- Существующие unit/integration/httpapi-тесты безопасности (CSRF, rate limit, uploads, сессии) — зелёные.
- Новый смоук security-скрипт (grep/curl) — PASS.

## Цель
Пройти по §27 (обязательный список) и фактически подтвердить каждую позицию; найденные пробелы — исправить; зафиксировать повторяемую проверку `scripts/security-check.sh` и отчёт.

## Контекст (только релевантное!)
- ТЗ §27: SQL injection protection; parameterized queries; XSS protection; CSRF for cookie-auth; CORS config; rate limiting; request size limits; upload limits; MIME validation; secure cookies; security headers; отсутствие секретов в Git; `.env.example` без реальных секретов.
- ТЗ §22 (admin auth), §26 (error format), D-010 (сессии/токен+CSRF Origin), D-017 (admin CSRF), D-018 (uploads filestore), D-016 (границы тела 256 KiB, quote 400).
- Реализации: `httpapi/middleware.go` (security headers, recover), `httpapi/admin_auth.go` (Origin-CSRF, cookie), `httpapi/ratelimit.go`, `platform/filestore` (MIME по сигнатуре, uuid), pgx (параметризованные запросы), `internal/config`.

## Входные данные
- Код middleware/admin_auth/ratelimit/filestore; Makefile; .env.example; git history.

## Разрешено изменять (allowed files)
- `scripts/security-check.sh` (новый), `Makefile` (цель `security-check`, подключить к `verify`), `docs/AUDIT.md` (секция §27), `docs/SECURITY.md` (новый отчёт), точечные исправления найденных пробелов (с фиксацией).

## Запрещено (forbidden)
- Менять контракты API.md/DATABASE.md; ослаблять существующие защиты.

## Критерии готовности (acceptance criteria)
- [ ] Каждая позиция §27 подтверждена фактической проверкой (команда в отчёте).
- [ ] `make security-check` — exit 0; секретов в git (history) нет; `.env.example` без реальных значений.
- [ ] Найденные пробелы исправлены с тестом; существующие тесты зелёные.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make security-check && make verify'
# ручные смоуки: curl -i заголовки/CSRF/rate-limit на dev-стеке; git log -S для секретов
```

## Ожидаемый результат
- Позиции §27 задокументированы проверками; security-check входит в verify; пробелов нет.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `make security-check` (новый скрипт scripts/security-check.sh, подключён к `make verify`), динамический смоук на dev-стеке (security-smoke: headers/429/403×2/413/CORS/404 §26), e2e-прогоны этапа (415/413 uploads, CSRF), скан истории git.
- Результаты: все 13 позиций §27 — PASS (docs/SECURITY.md); правок кода не потребовалось — защиты этапов 7–8 подтверждены.
- Известные проблемы: нет.