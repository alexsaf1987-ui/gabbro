# TASK-253 — deploy.sh: cron на чистом сервере (дефект, найденный TASK-252)

- **Статус:** DONE 2026-09-20
- **Этап:** 27
- **Зависимости:** TASK-251
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Bash, Debian-пакеты (`cron`), systemd, ssh; понимание идемпотентности шагов деплоя.

## Необходимые тесты (§39–40)
- `bash -n scripts/deploy/deploy.sh`.
- `DEPLOY_DRY_RUN=1` — дефолты по-прежнему совпадают с `proxsmax`, параметры демо-стенда выводятся.
- Реальный повторный деплой на **демо-хост** (`gabbro-demo`) с `DEPLOY_ALLOW_BRANCH=1`: скрипт доходит до конца (все шаги, включая 11/11), `crontab -l | grep gabbro` на хосте непустой, первый прогон `backup.sh` создаёт дамп в `/opt/gabbro/backups/`.
- Прогон на `proxsmax` не требуется (шаг идемпотентен: на сервере с cron ничего не ставится); прод не трогаем.

## Цель
Устранить дефект, найденный первым прогоном TASK-252: на чистом Debian-сервере нет пакета `cron`, поэтому шаг 11/11 падал на `crontab: command not found` и деплой завершался с ненулевым кодом, не напечатав итоговое сообщение (хотя стек уже был поднят).

## Контекст (только релевантное!)
- Решения: **D-049** (деплой на произвольный чистый хост), **D-002** (бэкапы и log-ротация на 10 GB диске).
- Факт (2026-09-20, первый прогон TASK-252 на beget-VPS `45.144.179.134`): шаги 1–10 прошли (`health`, `308`, страницы — 200, миграции `version=4`, seed, смоук 6/6), шаг `[11/11] cron-бэкап` завершился `bash: line 1: crontab: command not found` → скрипт вышел с ошибкой до финального сообщения. На `proxsmax` cron был установлен изначально, поэтому дефект не проявлялся.
- Текущий шаг 1/11 ставит только Docker (идемпотентно) и log-ротацию; `cron` в provision-шаги не входит. Шаг 11/11: `crontab -l | grep -v 'gabbro/backup.sh'` + добавление строки `5 2 * * * /opt/gabbro/backup.sh`, затем первый прогон `backup.sh`.
- `docs/DEPLOY.md` и `docs/ENVIRONMENT.md` описывают cron-бэкап как часть прод-стенда; для чистого сервера это должно обеспечивать подготовка (шаг 1), а не предполагаться заранее.

## Входные данные
- `scripts/deploy/deploy.sh` (11 шагов, параметризован в TASK-251).
- Демо-хост `gabbro-demo` (Debian 13, cron отсутствует) — рабочий полигон для проверки.
- Логи первого прогона: `tmp/` (в git не попадают).

## Разрешено изменять (allowed files)
- `scripts/deploy/deploy.sh` (шаг подготовки сервера + шаг cron).
- `docs/DEPLOY.md` (оговорка про cron на чистом сервере).
- `docs/tasks/TASK-253.md` (отчёт), `docs/TASKS.md`, `docs/DEVELOPMENT_PLAN.md`, `docs/CHANGELOG.md`.

## Запрещено (forbidden)
- `frontend/**`, `backend/**`, `migrations/**`, `docker/**`, `docs/API.md`, `docs/DATABASE.md`.
- Любые действия на `proxsmax` (прод): деплой, перезапуск, правка `.env`.
- Обходы guard-ов без явной фиксации в отчёте (для проверки на демо-хосте допускается `DEPLOY_ALLOW_BRANCH=1` — фиксируется в отчёте).

## Критерии готовности (acceptance criteria)
- [ ] Шаг подготовки сервера (1/11) идемпотентно обеспечивает `cron`: на сервере с `crontab` — пропускается, на чистом Debian — ставит пакет `cron` и включает службу.
- [ ] Шаг 11/11 при отсутствии `crontab` даёт понятное предупреждение и **не роняет** скрипт после уже выполненного деплоя (финальное сообщение печатается).
- [ ] Повторный деплой на `gabbro-demo` проходит все шаги; на хосте создана задача `5 2 * * * /opt/gabbro/backup.sh`, первый бэкап выполнен (дамп в `/opt/gabbro/backups/`).
- [ ] `DEPLOY_DRY_RUN=1` — дефолты `proxsmax` не изменились.
- [ ] `docs/DEPLOY.md` дополнен оговоркой про cron; `make verify` зелёный.

## Команды проверки
```bash
bash -n scripts/deploy/deploy.sh
DEPLOY_DRY_RUN=1 bash scripts/deploy/deploy.sh

# проверка на демо-хосте (WSL, login-shell)
DEPLOY_ALLOW_BRANCH=1 DEPLOY_HOST=gabbro-demo DEPLOY_HOST_NAME=45.144.179.134 \
  DEPLOY_CERT_SAN_EXTRA='DNS:45.144.179.134.sslip.io' DEPLOY_TLS_INSECURE=0 \
  DEPLOY_SMOKE_URL=https://45.144.179.134.sslip.io \
  VITE_YM_COUNTER_ID=112825339 bash scripts/deploy/deploy.sh

ssh gabbro-demo 'crontab -l | grep gabbro; ls -l /opt/gabbro/backups/ | tail -3'
```

## Ожидаемый результат
- `deploy.sh` доводит развёртывание на чистом сервере до конца, включая cron-бэкап, и всегда печатает итог.
- TASK-252 может быть перезапущен на чистом `master` и завершиться успешно.

## Отчёт (заполняется после исполнения)
- Статус: **DONE** (2026-09-20)
- Команды: `bash -n scripts/deploy/deploy.sh`; `DEPLOY_DRY_RUN=1 bash scripts/deploy/deploy.sh`; реальный перезапуск на демо-хосте: `DEPLOY_ALLOW_BRANCH=1 DEPLOY_HOST=gabbro-demo DEPLOY_HOST_NAME=45.144.179.134 DEPLOY_CERT_SAN_EXTRA='DNS:45.144.179.134.sslip.io' DEPLOY_TLS_INSECURE=0 DEPLOY_SMOKE_URL=https://45.144.179.134.sslip.io VITE_YM_COUNTER_ID=112825339 bash scripts/deploy/deploy.sh`; `ssh gabbro-demo 'crontab -l | grep gabbro'`.
- Результаты: PASS
  - Шаг 1/11 на сервере без cron ставит пакет `cron` и включает службу (на сервере с `crontab` — пропускает, проверится при следующем выпуске на `proxsmax`).
  - Шаг 11/11 прошёл: задача создана — `5 2 * * * /opt/gabbro/backup.sh >> /opt/gabbro/backups/backup.log 2>&1`; первый бэкап снят — `/opt/gabbro/backups/gabbro-20260919-222137.dump (40K)`; итоговое сообщение «ДЕПЛОЙ ЗАВЕРШЁН» напечатано (в первом прогоне TASK-252 скрипт умирал именно здесь).
  - Шаг бэкапа при отсутствии `crontab` теперь предупреждает, а не роняет скрипт — стек к этому моменту уже поднят.
  - `DEPLOY_DRY_RUN=1`: дефолты не изменились (`proxsmax`, `192.168.100.170`, SAN `IP:192.168.100.170,IP:127.0.0.1,DNS:localhost`, User-Agent `gabbro-delivery/1.0 (+https://192.168.100.170)`, смоук с `-k`, аналитика выключена).
  - Попутно исправлен баг итогового вывода: `${YM_ID:+…}${YM_ID:-…}` давал «счётчик 112825339112825339» — заменено на явный `if`.
- Известные проблемы:
  - для проверки с рабочей ветки использован `DEPLOY_ALLOW_BRANCH=1` (обход branch-guard); он допустим только для демо-хоста — прод `proxsmax` не затрагивался (там ничего не запускалось);
  - полный прогон исправленного скрипта на чистом `master` — это перезапуск TASK-252 (его условие и есть проверка отсутствия регрессий).
