# Окружение (актуальное состояние на 2026-09-14)

## Проверки версий (TASK-003, 2026-09-14)

| Что проверено | Команда | Результат |
|---|---|---|
| Go в WSL | `wsl -d Ubuntu -- bash -lc "go version"` | `go1.27.1 linux/amd64` ✅ |
| PostgreSQL 17 (dev-образ) | `docker run postgres:17-alpine` + `SELECT version()` | `PostgreSQL 17.11 on x86_64-pc-linux-musl` ✅ (контейнер удалён) |
| TS 7 + Vite (тулинг) | temp-проект `npm create vite@latest . -- --template react-ts`, `typescript@7.0.2`, `npm run build` | `tsc -b && vite build` PASS (tsc 7.0.2, vite 8.3.0, @vitejs/plugin-react 6.1.1, react 19.2.8) ✅ |
| Docker/Compose в WSL | `docker --version; docker compose version` | 29.5.3 / v5.1.4 ✅ |

Вывод: fallback TS 5.9.x **не требуется** — стек TS 7.0.2 + Vite 8 работает (см. D-001).

## Dev-машина (Windows, C:/Users/SummerMan/GABBRO)

| Инструмент | Где | Версия | Статус |
|---|---|---|---|
| Node.js | Windows | 24.13.0 | ✅ |
| Node.js | **WSL2 Ubuntu 24.04** | **24.21.0** (npm 11.19.0) | ✅ установлен 2026-09-14 (NodeSource) для `make verify`; системный Node 18 заменён |
| npm | Windows | 11.6.2 | ✅ |
| Git | Windows (Git Bash) | — | ✅ |
| Docker + Compose | **WSL2 Ubuntu 24.04** | 29.5.3 / v5.1.4 | ✅ (в Windows PATH НЕТ — команды только через `wsl -d Ubuntu`) |
| PostgreSQL | WSL2 (система) | 16.14, кластер **down** | ⚠️ НЕ использовать; для dev берём `postgres:17` контейнером |
| Go | **WSL2 Ubuntu 24.04** | **1.27.1** (последний стабильный) | ✅ установлен 2026-09-13: `/usr/local/go/bin`, GOROOT=`/usr/local/go`, GOPATH=`/home/riper/go`, PATH через `/etc/profile.d/go.sh` |
| govulncheck | **WSL2 Ubuntu 24.04** | **v1.8.0** (`~/go/bin`) | ✅ `make security-tools` (идемпотентно, D-056/TASK-290); используется `make security-audit` |
| gitleaks | **WSL2 Ubuntu 24.04** | **8.30.1** (`~/.local/bin`) | ✅ `make security-tools` (идемпотентно, D-056/TASK-290); используется `make security-audit` |
| trivy | **WSL2 Ubuntu 24.04** | **0.75.0** (`~/.local/bin`) | ✅ `make security-tools` (идемпотентно, D-056/TASK-291); используется `make image-scan` |
| nmap | **WSL2 Ubuntu 24.04** | **7.94** (apt) | ✅ `make security-tools` (идемпотентно, D-056/TASK-292); используется `make dast` |
| nikto | **WSL2 Ubuntu 24.04** | **2.1.5** (apt) | ✅ `make security-tools` (идемпотентно, D-056/TASK-292); используется `make dast` |
| sqlmap | **WSL2 Ubuntu 24.04** | **1.8.4** (apt) | ✅ `make security-tools` (идемпотентно, D-056/TASK-293); используется `make sqlmap` |

- Docker-команды на этой машине: `wsl -d Ubuntu -- docker ...` (либо добавить docker в Windows PATH через WSL interop — решить в TASK-003).
- **Занятые порты хоста (2026-09-14):** 5432 (контейнер `aviparts-postgres`) и 80 (`aviparts-nginx`) — чужие контейнеры, не трогать. Поэтому dev-Postgres Gabbro проброшен на **5433**, а `docker-compose.prod.yml` (порт 80) локально не поднимается — только на VPS.
- **WSL default user: `riper` (НЕ root) — для операций в системных каталогах нужен `sudo`** (например, apt, /usr/local, /etc).
- Go-команды в WSL: доступны по `go` (login shell) или напрямую `/usr/local/go/bin/go`.
- Диск WSL: 937 GB свободно, RAM 7.6 GB.

## Prod — VPS `proxsmax` (фактическое состояние на 2026-09-15, TASK-104/121/122)

- **Деплой**: Gabbro работает на **https://192.168.100.170** (3 контейнера `gabbro-prod-*`: postgres:17-alpine + backend со статикой (D-002) + nginx reverse proxy (TASK-121/D-022)); HTTP (80) → 308 на HTTPS; плейбук — `docs/DEPLOY.md`, скрипт `scripts/deploy/deploy.sh`.
- **nginx (TASK-121)**: TLS-терминация (самоподписанный сертификат `/opt/gabbro/certs`, 10 лет, SAN IP), `limit_req` 20 r/s + burst 60 / `limit_conn` 40 → 429, тело ≤ 12m, X-Forwarded-Proto→Secure-cookie; конфиг `docker/nginx.conf` → `/opt/gabbro/nginx.conf` (bind-mount, read-only), mem_limit 512m (пик под нагрузкой 375MB), ulimits nofile 65535.
- **Firewall**: ufw active (22/80/443); SSH жив.
- **fail2ban (D-051, TASK-264)**: sshd-джейл (`bantime=1h findtime=10m maxretry=5`), автозапуск; установщик — `scripts/ops/install-fail2ban.sh` (идемпотентно), проверка `--check`; документация — `docs/SECURITY.md`.
- **Геокодинг (D-032/TASK-265)**: `NOMINATIM_COUNTRY_CODES` в `.env` backend — фильтр стран Nominatim; не задана = `by` (прежнее поведение прода), пустая = без фильтра. Демо-профиль «Москва» использует `ru`.
- **Секреты**: `/opt/gabbro/.env` (chmod 600), админ-пароль — `/root/gabbro-admin-password.txt` (600), TLS-ключ — `/opt/gabbro/certs/privkey.pem` (600).
- **Бэкапы**: cron ежедневно 02:05 (`/opt/gabbro/backup.sh`), pg_dump custom в `/opt/gabbro/backups/`, retention 7 дней; первый прогон выполнен (2026-09-14).
- **Dev-машина (важно)**: SSH-ключи/конфиг для работы `ssh proxsmax` **из WSL** скопированы в WSL `~/.ssh/` (Windows: `C:/Users/SummerMan/.ssh` → WSL идентично; chmod 600). Docker-команды и деплой — только в WSL.

- Исходные параметры VM (для пересоздания): **Proxmox** node `pve` (192.168.100.21), PVE 9.2.18, ssh alias `proxmox`; VMID **170**, Debian 13 (trixie), 1 core kvm64 / 1024 MB / 10 GB thin (`local-lvm`, discard=on), virtio-scsi, net vmbr0, agent, onboot=1, cloud-init (root+ssh), TZ Europe/Minsk, IP 192.168.100.170/24, gw .1, DNS 1.1.1.1 (одиночный nameserver — иначе ломается netplan).
- SSH alias `proxsmax` → root, ключ `~/.ssh/id_ed25519_proxsmax` (Windows и WSL).
- На VPS установлено: **Docker 29.8.0 + Compose v5.5.1** (лог-ротация 10m×3 в daemon.json), git, curl, cron, ufw.
- Диск: 9.7 GB раздел /, свободно ~7.7 GB (до деплоя).

## Демо-стенд (временный, внешний VPS beget, D-049)

- **Назначение:** показать сайт несколько дней. Это **не прод**: прод остаётся на `proxsmax` (192.168.100.170), данные прода (заказы, отзывы, загруженные фото) на стенд не переносятся — на нём пустая БД с seed.
- **Хост:** beget.com «Timely Eris», `45.144.179.134` (Debian 13 trixie, 1 vCPU / 966 MB / 9.7 GB); ssh-алиас **`gabbro-demo`**, ключ `~/.ssh/id_ed25519_gabbro_demo` (Windows и WSL) — вход **только по ключу**, пароль отключён drop-in `/etc/ssh/sshd_config.d/10-gabbro-hardening.conf` (меньший номер, чем cloud-init — в `sshd_config` побеждает первое значение); пароль root ротирован.
- **Стек:** тот же `docker-compose.prod.yml` (3 контейнера); Docker `29.8.1` + Compose `v5.5.1` ставит шаг 1 `deploy.sh` вместе с пакетом `cron`, log-ротация `10m×3`, ufw `22/80/443`, swap 2 GB (RAM 966 MB — чуть меньше, чем у `proxsmax`); cron-бэкап (`02:05`, retention 7) ставит шаг 11 — первый дамп `gabbro-20260919-222546.dump (40K)`.
- **Публичный адрес:** `https://45.144.179.134.sslip.io` — сертификат Let's Encrypt (на голый IP LE не выдаёт, D-022/D-049).
- **Аналитика:** счётчик Метрики включается при сборке `VITE_YM_COUNTER_ID` (D-048); на проде `proxsmax` аналитика выключена.
- **Секреты:** `/opt/gabbro/.env` (600), админ-пароль — `/root/gabbro-admin-password.txt` (600), новый root-пароль — `/root/gabbro-demo-root-password.txt` (600).
- **Замечание о хостере:** в `/root/.ssh/authorized_keys` есть ключ `beget-access-key` (доступ поддержки хостинга). Для временного стенда оставлен сознательно; при размещении реальных данных ключ необходимо удалить (D-049).
- **Удаление стенда** прод не затрагивает: удаляется VPS, `proxsmax` продолжает работать.

### Демо-профиль «Москва» (D-050, Этап 28; переменные — только в `.env` демо-хоста)

| Переменная | Где | Значение | Смысл |
|---|---|---|---|
| `VITE_DEMO_PROFILE` | build-arg сборки статики | `moscow` на демо; пусто на проде/локально | Включает демо-вид «Москва»: «₽», тексты Москвы/МО, баннер «тестовый сайт», `noindex`. Пусто = обычный сайт (BY). |
| `VITE_SETTLEMENTS_URL` | build-arg сборки статики | `/data/settlements-ru-moscow.json` на демо; пусто = `/data/settlements-by.json` | Локальный справочник подсказок адреса (TASK-153/262). |
| `SEED_SETTINGS_OVERRIDES` | окружение `cmd/seed` (шаг 9 `deploy.sh`) | JSON-объект «ключ → значение» | Разовые демо-значения настроек (телефон/e-mail/адрес/координаты склада) поверх базового seed; пусто = прежнее поведение (D-050 решение 3). |
| `SEED_TARIFF_OVERRIDES` | окружение `cmd/seed` (шаг 9 `deploy.sh`) | JSON-объект «имя тарифа → изменяемые поля» | Разовые демо-значения тарифов доставки (`max_weight_kg`/`base_rate_minor`/`per_km_rate_minor`/`is_active`) по имени, `UPDATE` поверх базового seed; пусто = прежнее поведение (D-053 решение 2). |
| `NOMINATIM_COUNTRY_CODES` | `.env` backend на демо-хосте | `ru` | Фильтр стран поиска адреса (D-032/TASK-265): без него серверный геокодинг ищет только по Беларуси и московские адреса не находит. |

Откат (D-050): перевыпуск демо **без** `VITE_DEMO_PROFILE` возвращает обычный BY-вид; BY-варианты контента остаются дефолтом в коде. Значения демо-контактов в репозиторий не коммитятся (§35). Прод `proxsmax` эти переменные не использует.

## Как пересоздать VM (если понадобится)

```
qm create 170 --name proxsmax --memory 1024 --cores 1 --sockets 1 --cpu kvm64 --numa 0 --ostype l26 \
  --scsihw virtio-scsi-pci --net0 virtio,bridge=vmbr0 --serial0 socket --vga serial0 --agent enabled=1 --onboot 1
qm importdisk 170 /var/lib/vz/template/iso/debian-13-genericcloud-amd64.qcow2 local-lvm
qm set 170 --scsi0 local-lvm:vm-170-disk-0,discard=on,size=10G,ssd=1 --boot order=scsi0 \
  --ide2 local-lvm:cloudinit --ciuser root --ipconfig0 ip=192.168.100.170/24,gw=192.168.100.1
# ВАЖНО: nameserver указывать ОДНИМ значением (список через запятую ломает netplan в этом образе cloud-init):
qm set 170 --nameserver "1.1.1.1"
qm set 170 --sshkeys <файл с id_ed25519_proxsmax.pub>
qm resize 170 scsi0 10G   # resize ОБЯЗАТЕЛЕН: size=10G в --scsi0 на импортированном диске не применяется
qm start 170
```

## CI: `make ci` и workflow (TASK-294, D-056)

- **Локальный прогон (источник истины):** `make ci` в WSL = `make verify` → `make e2e` (`scripts/ci/ci.sh`). Fail-fast: при провале verify e2e не запускается; ретраев нет (флейк — сигнал, а не повод перезапуска). Тайминги и итог — `tmp/ci/ci-summary.txt` (gitignored).
- **Требования:** Go (версия из `backend/go.mod`), Node 24, make, Docker с `docker compose`; для e2e — Chromium (ставит Playwright, `run-e2e.sh`).
- **Workflow:** `.github/workflows/ci.yml` (GitHub Actions, `ubuntu-latest`). Триггеры: push в `master`, pull_request, workflow_dispatch. Шаги: checkout → setup-go/setup-node → `make hooks` (`plan-check` требует git-хуки, D-027) → `playwright install-deps chromium` → `make ci` → отчёт тайминга; при падении — артефакт e2e (`playwright-report`, `test-results`). Права `contents: read`; секреты не используются; `.env` в CI отсутствует (работают dev-дефолты Makefile).
- **Remote:** у репозитория remote `origin` **не настроен** — workflow сейчас **не запускается** (заготовка). Активация: создать репозиторий на GitHub, `git remote add origin <url>`, `git push -u origin master`; первый прогон на GitHub зафиксировать в `docs/CHANGELOG.md`. До этого локальный эквивалент — `make ci`.
- **Не в `verify`:** `make ci` не входит в `make verify` (D-056, решение 4): verify остаётся быстрым и офлайн, без рекурсии.

## Аудит безопасности: инструменты и запуск (D-056, TASK-290…293/297)

- **Установка (один раз, идемпотентно):** `make security-tools` — `scripts/security/install-tools.sh` ставит govulncheck `v1.8.0`, gitleaks `8.30.1`, trivy `0.75.0` (`~/.local/bin`/`~/go/bin`) и `nmap`/`nikto`/`sqlmap` (apt, через `sudo`). Бинарники в репозиторий не попадают.
- **Цели (все вне `make verify`, требуют сеть/Docker/инструменты; D-056 решение 2):** `make security-audit` (SCA: govulncheck + `npm audit`; секреты: gitleaks по дереву и истории), `make image-scan` (trivy по `postgres:17-alpine`, `nginx:1.27-alpine`, `gabbro-prod-backend`), `make dast` (ZAP baseline + nmap + nikto; цель `DAST_TARGET`), `make sqlmap` (read-only SQLi; `SQLMAP_TARGET`/`DAST_TARGET`). Отчёты — gitignored `tmp/security/`.
- **Результаты и waiver:** сводка и разбор находок — `docs/SECURITY.md`; остаточные CRITICAL/HIGH базовых образов приняты waiver'ом **TASK-297** (апстрим-фикса нет), поэтому `make image-scan` осознанно non-zero.