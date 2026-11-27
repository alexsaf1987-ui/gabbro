# TASK-264 — fail2ban на proxsmax + документация (SECURITY.md: SQL-инъекции; ENVIRONMENT/DEPLOY: fail2ban)

- **Статус:** DONE 2026-09-21
- **Этап:** 28
- **Зависимости:** none (скрипт-установщик создаётся здесь, если TASK-263 ещё не создал; согласовать в отчётах)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Linux-администрирование (systemd, apt), SSH `ssh proxsmax`; документация проекта.

## Необходимые тесты (§39–40)
- Проверка на сервере: `systemctl is-active fail2ban` = active; `fail2ban-client status sshd` возвращает jail; конфиг переживает reboot (`is-enabled` = enabled).
- `make verify` зелёный (доки не ломают checks); `scripts/security-check.sh` — PASS.

## Цель
Установить fail2ban «на постоянку» на прод-сервер `proxsmax` (D-051) идемпотентным скриптом и зафиксировать документацию: правила fail2ban (ENVIRONMENT/DEPLOY) и аудит-факт по SQL-инъекциям (SECURITY.md, D-051 решение 3).

## Контекст (только релевантное!)
- D-051: sshd-jail (`bantime=1h`, `findtime=10m`, `maxretry=5`), автозапуск; nginx-джейлы отложены (логи в контейнере, rate-limit уже есть — D-022/TASK-121).
- SQL-инъекции: backend — pgx только с параметризованными запросами (`$1…$N`); `fmt.Sprintf` в SQL — только номера плейсхолдеров/целые (`order_admin.go`, `product_admin.go`); валидация на домене; CHECK/FK в БД. Факт аудита — в `docs/SECURITY.md` + правило «новые запросы — только параметры».
- §27/security-check — обязательный список проверок не должен пострадать.

## Входные данные
- `scripts/ops/install-fail2ban.sh` (из TASK-263) или создаётся здесь.
- `docs/SECURITY.md`, `docs/ENVIRONMENT.md`, `docs/DEPLOY.md`; доступ `ssh proxsmax` (root, ключ id_ed25519_proxsmax).

## Разрешено изменять (allowed files)
- `scripts/ops/install-fail2ban.sh` (создать/доработать, идемпотентно).
- `docs/SECURITY.md` — разделы «fail2ban» и «SQL-инъекции» (аудит + правила).
- `docs/ENVIRONMENT.md`, `docs/DEPLOY.md` — короткие упоминания fail2ban.
- Прямые изменения на сервере `proxsmax` — только через запуск установщика (без ручных правок вне скрипта).

## Запрещено (forbidden)
- Приложение/контракты/миграции, frontend, `deploy.sh` (кроме одной строки-упоминания в DEPLOY.md).
- Отключение/ослабление существующих проверок security-check; любые секреты в репо.

## Критерии готовности (acceptance criteria)
- [ ] На `proxsmax`: fail2ban установлен и активен (sshd-jail), `is-enabled` = enabled, скрипт повторный запуск — идемпотентен (без дублей конфигов).
- [ ] `docs/SECURITY.md`: раздел «SQL-инъекции» — аудит (параметризованные запросы, роль `fmt.Sprintf`) + правило для новых запросов; раздел «fail2ban» — что стоит, где, параметры.
- [ ] `docs/ENVIRONMENT.md`/`docs/DEPLOY.md` содержат упоминание установщика.
- [ ] `make verify` зелёный (security-check PASS).

## Команды проверки
```bash
make verify
ssh proxsmax 'systemctl is-active fail2ban && systemctl is-enabled fail2ban && fail2ban-client status sshd'
bash scripts/ops/install-fail2ban.sh --check 2>/dev/null || ssh proxsmax 'fail2ban-client -d | head -1'   # конфиг валиден
```

## Ожидаемый результат
- Прод-сервер защищён fail2ban постоянно; защита и её границы документированы; вопрос владельца о SQL-инъекциях закрыт зафиксированным аудитом.

## Отчёт (заполняется после исполнения)
- Статус: **DONE 2026-09-21**
- Команды: `make verify` — PASS (включая `security-check` §27); `ssh proxsmax 'bash -s' < scripts/ops/install-fail2ban.sh`; проверка `systemctl is-active/is-enabled` + `fail2ban-client status sshd`; повторный запуск установщика (идемпотентность); `ssh <host> 'bash -s -- --check' < scripts/ops/install-fail2ban.sh`.
- Результаты:
  - **`proxsmax`:** fail2ban установлен, `active=active enabled=enabled`, sshd-джейл работает (`Journal matches: _SYSTEMD_UNIT=ssh.service`); конфиг `/etc/fail2ban/jail.d/gabbro-sshd.local` (`bantime=1h findtime=10m maxretry=5`), автозапуск; повторный запуск идемпотентен (без дублей конфигов).
  - **Демо-хост:** тем же установщиком fail2ban активен/enabled, `--check` — OK (TASK-263).
  - **Документация:** `SECURITY.md` — раздел «SQL-инъекции: аудит» (pgx-параметризация; `fmt.Sprintf` только для `$N`/целых в `order_admin.go`/`product_admin.go`; правило «новые запросы — только параметры») и раздел «fail2ban» (что/где/параметры/границы: nginx-джейлы отложены, rate-limit уже есть); `ENVIRONMENT.md` — пункт о fail2ban в проде; `DEPLOY.md` — команды установки/проверки.
  - `security-check` §27 не ослаблен — PASS.
- Известные проблемы: нет.
