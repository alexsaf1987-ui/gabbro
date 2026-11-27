# TASK-003 — Версии и тулинг: Go 1.27.1 / PostgreSQL 17 / TypeScript 7 (или fallback)

- **Статус:** DONE
- **Этап:** 0
- **Зависимости:** TASK-000, TASK-001
- **Владелец:** текущая сессия (см. AGENTS.md)

## Цель
Фактически проверить зафиксированные версии: Go 1.27.1 в WSL, PostgreSQL 17 (docker-контейнер, smoke-запрос), совместимость TypeScript 7.0.2 с Vite+React (или зафиксировать fallback 5.9.x по D-001). Результаты — в ENVIRONMENT.md и DECISIONS.md, без изменений кода проекта.

## Контекст (только релевантное!)
- D-001: Go 1.27.1, PG 17.x, TS 7.0.2 (проверить совместимость с Vite/тулингом; при фейле — fallback 5.9.x и запись в DECISIONS).
- D-002: PostgreSQL для dev — контейнер `postgres:17` (системный PG16 в WSL не используется).
- ENVIRONMENT.md: Docker только через `wsl -d Ubuntu`; Node 24 на Windows.
- §2.4/§36: к концу проекта обязателен production build; проверка тулинга сейчас предотвращает переделки на этапах 1/3.

## Входные данные
- Факты: Node v24.13.0, npm 11.6.2 (Windows); Go 1.27.1, Docker 29.5.3 / Compose v5.1.4 (WSL) — уже видны, требуется формальная фиксация.

## Разрешено изменять (allowed files)
- `docs/ENVIRONMENT.md`, `docs/DECISIONS.md`
- `docs/TASKS.md`, `docs/tasks/TASK-003.md`
- `README.md` — только строка про стек/версии (при необходимости)

## Запрещено (forbidden)
- Создавать файлы проекта в репозитории (проверка TS — во временном каталоге вне repo); менять контракты; оставлять тестовые контейнеры/каталоги.

## Критерии готовности (acceptance criteria)
- [ ] `wsl -d Ubuntu -- bash -lc "go version"` → `go1.27.1 linux/amd64` (PASS, зафиксировано).
- [ ] `postgres:17-alpine` поднят в контейнере, `SELECT version()` содержит `PostgreSQL 17`; контейнер удалён (PASS).
- [ ] TS-проверка: минимальный Vite+React+TS проект в temp-каталоге вне репозитория устанавливает зависимости и проходит `npm run build` (typecheck + vite build) на **TS 7.0.2**; при несовместимости — на fallback **5.9.x**, с записью причины в DECISIONS.md.
- [ ] ENVIRONMENT.md обновлён фактическими результатами (версии + дата).
- [ ] Решение по TS зафиксировано в DECISIONS.md (обновление D-001 или новое D-011).
- [ ] Отчёт заполнен; временные артефакты удалены.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc "go version"
wsl -d Ubuntu -- bash -lc "docker run --rm -d --name gabbro-pg-check -e POSTGRES_PASSWORD=check postgres:17-alpine && sleep 6 && docker exec gabbro-pg-check psql -U postgres -tAc 'SELECT version()' && docker rm -f gabbro-pg-check"
# TS-проверка (пути задаются на шаге исполнения, вне репозитория):
npm view typescript dist-tags --json
# в temp: npm create vite@latest . -- --template react-ts && npm i && npm run build
```

## Ожидаемый результат
- Версии окончательно зафиксированы; TASK-010/TASK-030 используют проверенный тулинг без сюрпризов.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `wsl -d Ubuntu -- bash -lc "go version"`; `docker pull postgres:17-alpine` + run + `SELECT version()` + rm; temp-проект `npm create vite@latest . -- --template react-ts` → `npm i` → `npm i -D typescript@7.0.2` → `npm run build`; `npx tsc --version`; cleanup temp.
- Результаты: PASS — Go `go1.27.1 linux/amd64`; PostgreSQL `17.11` (containers removed); TS `7.0.2` + Vite 8.3.0 + @vitejs/plugin-react 6.1.1 + React 19.2.8: `tsc -b && vite build` успешно; fallback 5.9.x не потребовался.
- Известные проблемы: нет; временные артефакты удалены.
