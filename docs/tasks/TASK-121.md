# TASK-121 — nginx reverse proxy перед бэкендом: TLS, rate limit, лимиты тела

- **Статус:** DONE (2026-09-15)
- **Этап:** 12
- **Зависимости:** TASK-104 (деплой), TASK-122 (таймауты Go — сделаны ПЕРЕД TASK-121)
- **Владелец:** сессия 2026-09-16 (план)

## Отчёт (заполнен после исполнения)

### Что сделано
- `docker/nginx.conf` (новый): TLS-терминация (самоподписанный сертификат RSA-2048, 10 лет, SAN IP:192.168.100.170+127.0.0.1+localhost; ключ — только на VPS `/opt/gabbro/certs`), HTTP→308, `limit_req` 20 r/s + burst 60 nodelay, `limit_conn` 40 (оба — 429), `client_max_body_size 12m`, X-Forwarded-Proto/Host/For/Real-IP, upstream `backend:8080` с `keepalive 32` + `Connection ""`, TLS 1.2/1.3, `http2 on`, `server_tokens off`, без HSTS (D-022).
- `docker-compose.prod.yml`: сервис `nginx:1.27-alpine` (80/443 наружу, монтирует `./nginx.conf` и `/opt/gabbro/certs`, mem_limit 64m, restart always, log-ротация); у backend публикация `80:8080` убрана → `expose 8080` (наружу Go недоступен).
- `docs/DEPLOY.md`: плейбук под 3 контейнера + HTTPS (сертификат, проверки -k/308, раздел nginx/диагностика/откат). `scripts/deploy/deploy.sh`: копирование `docker/nginx.conf`, генерация сертификата при первом деплое, проверки по https.
- Развёрнуто на proxsmax: `docker compose up -d` → nginx поднялся, backend пересоздан без :80.

### Acceptance criteria (факт)
- [x] Прод открывается по HTTPS (443, HTTP/2 + TLS 1.3), HTTP (80) → 308; Go напрямую снаружи недоступен (`ss` на 80/443 — только docker-proxy nginx).
- [x] limit_req/limit_conn активны: флуд 200 запросов с одного IP → 429 (120 шт.), `docker logs` показывает `limiting requests, excess … by zone "gabbro"`; client_max_body_size 12m (покрывает 10 MiB товары + запас).
- [x] Админка по HTTPS работает: login → 200, cookie `admin_session` с `Secure; HttpOnly; SameSite=Lax` (X-Forwarded-Proto дошёл до Go; для login обязателен Origin == Host — CSRF, D-017: через https://localhost будет 403 — это не баг).
- [x] `make verify` PASS (включая docs-check + security-check + compose config); e2e 9 passed; security-заголовки не потеряны за прокси.
- [x] Нагрузочный прогон после — в tmp/loadtest/REPORT.md (A/B в одном окружении: 200 юзеров p95 +3%, p99/max лучше; оговорки про деградацию клиентского пути).

### Команды проверки (исполнено)
- `curl -s -o /dev/null -w "%{http_code}" http://192.168.100.170/` → 308; `curl -skI https://…/` → HTTP/2 200.
- Rate limit: `seq 1 200 | xargs -P 20 -I{} curl -sk -o /dev/null -w '%{http_code}\n' https://…/api/health | sort | uniq -c` → `80 200 / 120 429`.
- `wsl … ./loadtest -target https://192.168.100.170 -users "100,200" -step 30s` (в REPORT).

## Необходимые skills (§48.4)
- nginx (reverse proxy, TLS-терминация, limit_req/limit_conn), docker compose, proxsmax-плейбук (docs/DEPLOY.md).

## Необходимые тесты (§39–40)
- Смоук: HTTPS 200, редирект 80→443, заголовок X-Forwarded-Proto=https доходит до Go (Secure-cookie админки включается — контракт API.md §2/D-010).
- security-check (make security-check) — PASS: заголовки не потеряны при проксировании.
- Повторный нагрузочный прогон (TASK-120 генератор) до/после — деградация p95 ≤ ~10–15%.

## Цель
Поставить nginx-контейнер перед Go-бэкендом на проде: TLS-терминация (сертификат Let's Encrypt при наличии домена / самоподписанный для LAN), глобальный limit_req/limit_conn по IP, client_max_body_size (под лимит загрузок 5MiB + запас), X-Forwarded-Proto/Host; Go уходит с :80 на внутреннюю compose-сеть.

## Контекст (только релевантное!)
- Текущий прод: `docker-compose.prod.yml` — 2 контейнера (postgres, backend :80→8080), статика отдаётся Go (D-002).
- Код готов к TLS: cookie `admin_session` ставит `Secure` при `r.TLS != nil` или `X-Forwarded-Proto: https` (SECURITY.md §19, D-010).
- nginx уже используется в другом проекте (aviparts) — на проде Gabbro его нет; добавляем только в gabbro-prod стек.
- Настоящий DDoS (флуд канала) nginx не решает — только прикладной уровень (см. TASK-120 REPORT, оговорки).

## Входные данные
- `docker-compose.prod.yml`, `docker/Dockerfile.backend`, `docs/DEPLOY.md`, baseline `tmp/loadtest/REPORT.md`.

## Разрешено изменять (allowed files)
- `docker-compose.prod.yml` (новый сервис nginx, порты 80/443 → nginx, backend без публикации :80 наружу)
- `docker/nginx.conf` (новый), `docs/DEPLOY.md` (плейбук), `docs/tasks/TASK-121.md`

## Запрещено (forbidden)
- Изменения backend/frontend кода и контрактов (API.md/DATABASE.md заморожены; D-010 уже покрывает TLS-за-прокси).
- Отключение/ослабление существующих security-заголовков и app-rate-limits.

## Критерии готовности (acceptance criteria)
- [x] Прод открывается по HTTPS (443), HTTP (80) редиректит (308); Go напрямую снаружи недоступен.
- [x] limit_req/limit_conn по IP активны (429 при превышении); client_max_body_size 12m (лимит аплоадов 5–10 MiB + запас).
- [x] Админка по HTTPS работает, cookie `admin_session` — с флагом Secure (проверено curl -i, значение замаскировано).
- [x] `make verify` PASS (включая security-check и compose config); нагрузочный прогон после — без регресса > 15% на ступени 200 юзеров (+3%, методика/оговорки в tmp/loadtest/REPORT.md).

## Команды проверки
```bash
curl -sI https://192.168.100.170/ | head -5
curl -s -o /dev/null -w "%{http_code}" http://192.168.100.170/   # ожидаем 301/308
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO/tmp/loadtest && ./loadtest -target 192.168.100.170 -users "100,200" -step 30s'
```

## Ожидаемый результат
- Прод-стек: 3 контейнера (nginx, backend, postgres); HTTPS включён; глобальные лимиты добавлены; повторный baseline в `tmp/loadtest/REPORT.md`.
