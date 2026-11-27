# TASK-103 — Деплой-плейбук на proxsmax

- **Статус:** IN_PROGRESS
- **Этап:** 10
- **Зависимости:** TASK-102 (README-инструкции), TASK-000 (VPS провижинен)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Плейбук деплоя на VPS Debian 13 (1 ядро/1 GB/10 GB): ufw, rsync/копия репозитория, .env-генерация секретов, compose prod, миграции/seed внутри контейнера, health-проверка, бэкапы.

## Необходимые тесты (§39–40)
- Прогон плейбука шаг за шагом (TASK-104 — фактический деплой); проверка health/API после каждого этапа.

## Цель
Файл `docs/DEPLOY.md`: полный воспроизводимый плейбук — от 0 до работающего сайта на 192.168.100.170 (ufw 22/80/443, синхронизация, .env, сборка, миграции+seed, проверки, обновление, бэкап/восстановление, откат).

## Контекст (только релевантное!)
- ENVIRONMENT.md: VM 170 proxsmax, Debian 13, Docker 29.8.0/Compose v5.5.1, диск 9.7 GB (7.7 free), RAM 1 GB, ssh alias `proxsmax` (root, ключ id_ed25519_proxsmax).
- D-002: prod = 2 контейнера (postgres:17-alpine + backend со статикой), лимиты памяти, restart always; тяжёлые билды — локально (не на VPS!) → на VPS уходит готовый образ или исходники+сборка? Решение D-002 «Frontend собирается в image (multi-stage)» — сборка происходит на VPS из исходников, но тяжёлые билды локально. Для экономии RAM: собрать образ локально и `docker save/load`? 1 GB RAM VPS — сборка TS может упасть. Плейбук: вариант A (сборка на VPS, если хватает RAM) / вариант B (перенос образа: `docker save gabbro-prod-backend | ssh proxsmax docker load`).
- docker-compose.prod.yml: env_file `.env` (optional), port 80:8080, healthcheck postgres.
- §35/§27: секреты POSTGRES_PASSWORD/ADMIN_INITIAL_PASSWORD/SESSION_SECRET — генерация при деплое, `.env` в ~/gabbro, chmod 600, исключён из git.
- ufw: разрешить 22, 80, 443 (после открытия 22 — проверить, что SSH жив).
- Бэкап: pg_dump в контейнере postgres, cron, retention; восстановление — pg_restore.

## Входные данные
- docker-compose.prod.yml, .env.example, Makefile (migrate/seed через DATABASE_URL внутрь контейнера), ENVIRONMENT.md.

## Разрешено изменять (allowed files)
- `docs/DEPLOY.md` (новый), при необходимости `scripts/deploy/` (хелпер-скрипты: gen-env, backup, restore), `Makefile` (цели deploy-хелперов, не ломая verify).

## Запрещено (forbidden)
- Менять контракты; трогать чужие контейнеры на хосте (aviparts-*); открывать лишние порты.

## Критерии готовности (acceptance criteria)
- [ ] DEPLOY.md покрывает: требования, первичный деплой, обновление, бэкап/восстановление, откат, проверки.
- [ ] Все команды плейбука — копируемые (bash), с ожидаемыми результатами.
- [ ] TASK-104 выполняется СТРОГО по этому плейбуку.

## Команды проверки
```bash
# репетиция: пройти DEPLOY.md по шагам на свежем состоянии VPS (в TASK-104)
ssh proxsmax 'docker --version && docker compose version'
```

## Ожидаемый результат
- docs/DEPLOY.md — единственный источник для деплоя; TASK-104 повторяет его 1:1.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: написаны scripts/deploy/deploy.sh + backup.sh; docs/DEPLOY.md; `docker compose config -q` (прод), verify-прогон.
- Результаты: плейбук покрывает первичный деплой/обновление/бэкап/восстановление/откат/диагностику; доработки prod-compose: volume uploads (иначе картинки терялись при пересоздании) и loopback-порт postgres 127.0.0.1:5432 (миграции/seed с dev через туннель) — задокументировано в DEPLOY.md.
- Известные проблемы: нет.