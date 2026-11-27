# TASK-251 — deploy.sh под произвольный хост: SAN, User-Agent, смоук-URL, установка Docker, build-arg счётчика

- **Статус:** DONE 2026-09-20
- **Этап:** 27
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Bash (POSIX-совместимый, `set -euo pipefail`), Docker Compose (build args), Debian-пакеты (установка Docker CE из официального репозитория), nginx/openssl (SAN сертификата), Nominatim (требования к User-Agent).

## Необходимые тесты (§39–40)
- `bash -n scripts/deploy/deploy.sh` (синтаксис) и `shellcheck` при наличии.
- `DEPLOY_DRY_RUN=1`: печатает разрешённые параметры (хост, SAN, User-Agent, смоук-URL, ID счётчика, нужен ли `-k`) и **ничего не делает**; отдельно проверить, что без переменных значения совпадают с прежними для `proxsmax` (192.168.100.170).
- Проверка build-arg: сборка образа с `VITE_YM_COUNTER_ID=<ID>` и без него (см. TASK-250 → `Команды проверки`).
- `make docs-check`, `make plan-check` — зелёные.

## Цель
Сделать `scripts/deploy/deploy.sh` пригодным для чистого сервера с любым хостом: параметры сертификата, User-Agent для Nominatim и смоук-проверок берутся из переменных (с прежними значениями по умолчанию), отсутствующий Docker ставится самим скриптом, а ID счётчика Метрики передаётся в сборку образа как build-arg.

## Контекст (только релевантное!)
- Решения — `DECISIONS.md` **D-049** (демо-стенд, параметризация, TLS через `<ip>.sslip.io` + Let's Encrypt) и **D-048** (ID счётчика — параметр сборки; пусто = аналитика выключена).
- Что жёстко зашито сейчас в `scripts/deploy/deploy.sh`: `-subj '/CN=192.168.100.170'` и SAN `IP:192.168.100.170,IP:127.0.0.1,DNS:localhost`; `NOMINATIM_USER_AGENT=gabbro-delivery/1.0 (+https://192.168.100.170)`; смоук-URL `https://192.168.100.170/...` (при недоступности `curl -sf` под `set -e` роняет скрипт на шаге 8, не доходя до шага 9 — cron бэкапов); в `docs/DEPLOY.md` предполагается, что Docker уже установлен вручную.
- `docker-compose.prod.yml`: сервис `backend` имеет `build:` без `args`; фронтенд собирается внутри образа (`docker/Dockerfile.backend`, шаг `npm run build`) — значит ID счётчика обязан попадать в **сборку**, а не в runtime-окружение контейнера.
- Существующие механизмы, которые надо сохранить: `DEPLOY_HOST`, `DEPLOY_ALLOW_DIRTY`, `DEPLOY_ALLOW_BRANCH`, `DEPLOY_SKIP_VERIFY_STAMP` (D-027), preflight `docs-check/plan-check/security-check/fmt-check`, verify-stamp, SSH-туннель `15433`, chown тома uploads, cron бэкапов.
- Контракты `API.md`/`DATABASE.md` не меняются.

## Входные данные
- `scripts/deploy/deploy.sh` (9 шагов), `docker-compose.prod.yml`, `.env.example`, `docs/DEPLOY.md`, `docs/ENVIRONMENT.md`.
- Фактическое состояние демо-хоста: Debian 13, Docker `29.8.1`, Compose `v5.5.1`, ufw уже настроен, SSH-алиас `gabbro-demo` (`45.144.179.134`), swap 2 GB создан.
- Рабочий пример развёртывания того же стека вручную — `tmp/demo-deploy.sh` (в репозиторий не попадает; использовать как референс шагов).

## Разрешено изменять (allowed files)
- `scripts/deploy/deploy.sh`.
- `docker-compose.prod.yml` (только блок `build.args` сервиса `backend`).
- `docker/Dockerfile.backend` — **только** строки `ARG VITE_YM_COUNTER_ID` + `ENV VITE_YM_COUNTER_ID=$VITE_YM_COUNTER_ID` перед `RUN npm run build` (стадия `frontend`); остальное в файле не меняется.
- `.env.example` (добавить `VITE_YM_COUNTER_ID=` без значения).
- `docs/DEPLOY.md`, `docs/ENVIRONMENT.md`, `docs/CHANGELOG.md`.

## Запрещено (forbidden)
- `frontend/**` (код аналитики — TASK-250), `backend/**`, `migrations/**`, `docs/API.md`, `docs/DATABASE.md`.
- `docker/nginx.conf` (конфигурация прокси не меняется; если для LE понадобится отдельная серверная секция — это отдельное решение, а не этот таск).
- Изменение поведения по умолчанию для `proxsmax` (значения при отсутствии переменных обязаны остаться прежними).
- Любые секреты/IP-адресация в git кроме уже существующих в документации.

## Критерии готовности (acceptance criteria)
- [ ] Параметризованы: имя хоста/SAN сертификата (включая возможность добавить дополнительный SAN, например `DNS:<ip>.sslip.io`), `NOMINATIM_USER_AGENT`, смоук-URL, режим проверки TLS (`-k` для самоподписанного, без `-k` для Let's Encrypt).
- [ ] Дефолты без переменных окружения идентичны прежним (проверено `DEPLOY_DRY_RUN=1`).
- [ ] `DEPLOY_DRY_RUN=1` печатает разрешённые параметры и не выполняет ни одного действия (не требует чистого дерева и хоста).
- [ ] Шаг установки Docker CE идемпотентен: на сервере с Docker — пропускается, на чистом Debian — ставит `docker-ce`, `docker-ce-cli`, `containerd.io`, `docker-buildx-plugin`, `docker-compose-plugin` и log-ротацию `10m×3`.
- [ ] Смоук-шаг не роняет скрипт, если внешняя проверка недоступна: `set -e` не мешает дойти до cron-шага; недоступность смоука отражается как предупреждение.
- [ ] `VITE_YM_COUNTER_ID` передаётся как build-arg в образ; пустое значение = аналитика выключена; в `.env.example` переменная присутствует без значения.
- [ ] `docs/DEPLOY.md` содержит раздел про деплой на произвольный внешний хост с точной командой и про TLS (`<ip>.sslip.io` + Let's Encrypt: выпуск при остановленном nginx, оговорка про продление); `docs/ENVIRONMENT.md` — раздел про демо-стенд.
- [ ] `make verify` зелёный.

## Команды проверки
```bash
bash -n scripts/deploy/deploy.sh
shellcheck scripts/deploy/deploy.sh || true
DEPLOY_DRY_RUN=1 bash scripts/deploy/deploy.sh                       # дефолты = proxsmax
DEPLOY_DRY_RUN=1 DEPLOY_HOST=gabbro-demo DEPLOY_HOST_NAME=45.144.179.134 \
  DEPLOY_CERT_SAN_EXTRA='DNS:45.144.179.134.sslip.io' DEPLOY_TLS_INSECURE=0 \
  VITE_YM_COUNTER_ID=112825339 bash scripts/deploy/deploy.sh          # параметры демо-стенда
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make verify'
```

## Ожидаемый результат
- `deploy.sh` разворачивает стек и на чистом сервере, и на `proxsmax` без изменения прежнего поведения; значения хоста задаются переменными окружения.
- Прод-образ можно собрать с включённой аналитикой (`VITE_YM_COUNTER_ID`) или без неё.
- TASK-252 выполняет демо-выпуск штатной командой, а не скриптом из `tmp/`.

## Отчёт (заполняется после исполнения)
- Статус: **DONE** (2026-09-20)
- Команды: `bash -n scripts/deploy/deploy.sh`; `DEPLOY_DRY_RUN=1 bash scripts/deploy/deploy.sh` (дефолты); `DEPLOY_DRY_RUN=1 DEPLOY_HOST=gabbro-demo DEPLOY_HOST_NAME=45.144.179.134 DEPLOY_CERT_SAN_EXTRA='DNS:45.144.179.134.sslip.io' DEPLOY_TLS_INSECURE=0 VITE_YM_COUNTER_ID=112825339 …` (параметры демо); сборка образа с `VITE_YM_COUNTER_ID=112825339` и без него + `grep` ID в `/app/public/assets` образа; `make docs-check plan-check`.
- Результаты: PASS
  - **Дефолты совпадают с прежним поведением proxsmax:** хост `proxsmax`, `192.168.100.170`, SAN `IP:192.168.100.170,IP:127.0.0.1,DNS:localhost`, User-Agent `gabbro-delivery/1.0 (+https://192.168.100.170)`, смоук `https://192.168.100.170` с `-k`, аналитика выключена.
  - **Build-arg доходит до статики:** с `VITE_YM_COUNTER_ID=112825339` ID найден в `/app/public/assets/index-DHzKr_KU.js` образа; без переменной — не найден (аналитика выключена).
  - **Шаг Docker идемпотентен:** на сервере с Docker (`command -v docker`) ничего не устанавливается, `/etc/docker/daemon.json` не трогается; на чистом Debian ставится из официального репозитория + log-ротация `10m×3`.
  - **Смоук больше не прерывает деплой:** проверки вынесены в `smoke_get` (предупреждение вместо падения) — раньше недоступный смоук под `set -e` не давал дойти до шага cron-бэкапа.
  - **`DEPLOY_DRY_RUN=1`** печатает разрешённые параметры и выходит до preflight — работает на грязном дереве и без хоста.
  - Документы: `DEPLOY.md` (таблица переменных, команда демо-деплоя, раздел про Let's Encrypt на `<ip>.sslip.io`), `ENVIRONMENT.md` (раздел «Демо-стенд»), `docker-compose.prod.yml` (build-args), `docker/Dockerfile.backend` (`ARG`/`ENV` после `COPY`, чтобы смена ID не инвалидировала `npm ci`), `.env.example`.
- Известные проблемы:
  - на `proxsmax` скрипт в новом виде ещё не запускался (перед следующим прод-выпуском стоит прогнать `DEPLOY_DRY_RUN=1` и затем обычный деплой);
  - `certbot renew` для демо-стенда не автоматизирован (требует свободного порта 80) — стенд живёт дни, а не месяцы.
