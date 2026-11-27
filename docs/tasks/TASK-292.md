# TASK-292 — DAST: OWASP ZAP baseline + nmap + nikto (`make dast`)

- **Статус:** DONE 2026-09-21
- **Этап:** 34
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Запуск внешних сканеров (ZAP baseline в Docker, `nmap`, `nikto`) только в read-only-режиме, параметризация цели, сбор отчёта; чтение D-056.

## Необходимые тесты (§39–40)
- `make dast` против заданного хоста выполняется и формирует отчёт (ZAP alerts + nmap + nikto); повторяемо, без разрушительных операций.
- Сканирование не создаёт/не меняет данные стенда (`GET`/пассивный анализ; `POST /api/orders`, админ-мутации не вызываются).

## Цель
Дать воспроизводимый read-only внешний аудит веб-приложения — OWASP ZAP baseline, `nmap` (порты/версии) и `nikto` — целью `make dast`, с целью по умолчанию `https://192.168.100.170` (свой прод) и переопределением через `DAST_TARGET`.

## Контекст (только релевантное!)
- Пробел, найденный в анализе пробелов (2026-09-21): динамического внешнего сканирования не было; `SECURITY.md` «динамика» = ручные curl-смоуки в gitignored `tmp/` (невоспроизводимо).
- Решение **D-056**: DAST — **read-only, безопасные профили**, только свой стенд; результаты — в `docs/SECURITY.md`; разрушительные/шумные проверки запрещены.
- Цель — их собственный прод `192.168.100.170` (плейбук `docs/DEPLOY.md`), либо локальный dev/preview-стек; по умолчанию — прод-URL.
- Прод за nginx (`docker/nginx.conf`) с TLS и `limit_req`/`limit_conn`; самоподписанный сертификат на `proxsmax` — сканеры должны уметь его игнорировать осознанно.
- Контракты `API.md`/`DATABASE.md` и prod-код не затрагиваются.

## Входные данные
- `docs/DEPLOY.md` (адрес/HTTPS), `docker/nginx.conf`, `docs/API.md` (публичные пути), `docs/SECURITY.md` (что уже проверено).
- WSL Ubuntu с Docker; образ ZAP `ghcr.io/zaproxy/zaproxy:stable`; `nmap`/`nikto` могут требовать установки.

## Разрешено изменять (allowed files)
- `scripts/security/**` — скрипт `dast.sh` (ZAP/nmap/nikto) и, при необходимости, идемпотентный установщик;
- `Makefile` — новая цель `dast`;
- `.gitignore` — артефакты отчётов;
- `.env.example` — только если вводятся несекретные переменные (например `DAST_TARGET`);
- `docs/SECURITY.md` — раздел «Динамический аудит (DAST)» с результатами;
- `docs/TEST_PLAN.md` — запись о проверке.

## Запрещено (forbidden)
- Менять `API.md`/`DATABASE.md`, prod-код, миграции, `docker-compose*.yml`;
- любые разрушительные/изменяющие операции: создание заказов/отзывов, admin-мутации, brute-force логина, fuzz с записью, отключение сервисов;
- сканировать чужие хосты (только свой стенд из `DAST_TARGET`, дефолт — `proxsmax`);
- коммитить сырые логи с внутренними данными/секретами; глушить findings без записи в `docs/SECURITY.md`.

## Критерии готовности (acceptance criteria)
- [x] `make dast` (при `DAST_TARGET` по умолчанию — `https://192.168.100.170`) выполняет ZAP baseline, `nmap -sV`, `nikto` и пишет отчёты в gitignored `tmp/`.
- [x] Скрипт read-only: `POST /api/orders`/админ-мутации/брутфорс не выполняются (задокументировано и подтверждено).
- [x] Результаты (severity/alerts, открытые порты, замечания nikto) сведены в `docs/SECURITY.md`; для каждого значимого finding — вывод (исправить/принять) и, при необходимости, бриф-дефект.
- [x] Самоподписанный сертификат обрабатывается осознанно (флаг/настройка), а не «сканирование упало».
- [x] `make verify`, `make plan-check`, `make docs-check` — зелёные.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make dast'
# против локального/альтернативного стенда:
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && DAST_TARGET=https://<host> make dast'
```

## Ожидаемый результат
- Скрипт `scripts/security/dast.sh` + цель `make dast`; раздел DAST в `docs/SECURITY.md` с результатами первого прогона; при находках — бриф-дефект. SQL-инъекции — отдельно в TASK-293.

## Отчёт (заполняется после исполнения)
- **Статус:** DONE 2026-09-21
- **Команды:**
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && DAST_GUARD_SSH=proxsmax make dast'` — PASS (ZAP FAIL 0, nmap 3 open, nikto 12 items, guard 6/6 → 6/6).
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make security-tools'` — идемпотентно; добавлены `nmap` 7.94 и `nikto` 2.1.5 (apt).
  - `wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make verify'` — PASS.
- **Результаты:**
  - `scripts/security/dast.sh` (новая цель `make dast`, вне `verify`; D-056 решение 2): OWASP ZAP baseline (Docker, spider 2 мин) + `nmap -sV -Pn --top-ports 1000` + `nikto -Tuning 12b`; отчёты в gitignored `tmp/security/` (`zap/zap-report.{html,json,md,xml}`, `nmap.{txt,xml}`, `nikto.txt`, `dast-summary.txt`); non-zero при ZAP FAIL-правилах и ошибках инструментов.
  - `install-tools.sh` расширен идемпотентной установкой `nmap`/`nikto` (apt, sudo); `Makefile` — цель `dast`; `.env.example` — несекретный `DAST_TARGET` (комментарий).
  - **ZAP:** FAIL 0, WARN 8, PASS 59. WARN — CSP (Medium; закрывается TASK-295), HSTS (Low, принято по D-022), COEP/COOP/CORP/Permissions-Policy (Low, принято), suspicious comments/cache (Info, принято).
  - **nmap:** открыты только 22 (OpenSSH 10.0p2), 80 и 443 (nginx); остальные filtered.
  - **nikto:** 12 записей, все — «uncommon header» наших security-заголовков и ложные SPA catch-all срабатывания (`/crossdomain.xml`, `robots.txt`) — triage в SECURITY.md.
  - **Read-only:** профиль ZAP baseline (пассивный + spider, без логина/форм); nikto без PUT/DELETE (плагин `put_del_test` исключён); по логам прод-nginx/бэкенда — 0 запросов к `/api/orders`, `/api/admin/*`, `/api/reviews`; единственный POST — версионный зонд nmap на `/sdk` (несуществующий путь, ничего не сохраняет); guard `orders/reviews` 6/6 → 6/6. Самоподписанный TLS — `DAST_TLS_VERIFY=0` осознанно (`=1` — строгая проверка).
- **Известные проблемы:** ZAP фиксирует отсутствие CSP — это уже запланировано в TASK-295 (не глушится); новых брифов-дефектов не требуется. Отчёты DAST содержат внутренний IP стенда и лежат в gitignored `tmp/` (в git не коммитятся).
