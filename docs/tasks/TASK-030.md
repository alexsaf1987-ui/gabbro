# TASK-030 — Каркас Vite+React, Header/Footer, роутинг

- **Статус:** DONE
- **Этап:** 3
- **Зависимости:** TASK-013 (CI/checks), TASK-022 (products API)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Бриф; §3 (стек), §4 (структура), ARCHITECTURE.md §4 (feature-sliced), §2.4 (качество).

## Необходимые тесты (§39–40)
- Unit (frontend): API-клиент разбирает формат ошибок §26; роутинг рендерит нужную страницу; Header/Footer рендерятся.
- Regression: `npm run lint`, `npm run typecheck`, `npm run build`, `npm test` — зелёные.

## Цель
Каркас SPA: feature-sliced структура, роутер (react-router), общий layout (Header/Footer с контентом из данных), типизированный API-клиент с единым парсером ошибок §26; тестовый контур (Vitest + Testing Library).

## Контекст (только релевантное!)
- §3: TypeScript, React, современный CSS, строгая типизация. §6: обязательные страницы (часть — в следующих этапах).
- ARCHITECTURE.md §4: `app` → `pages` → `features` → `shared`; api-клиент — единственный парсер ошибок §26.
- API.md §3 (формат ошибок), §1 (JSON UTF-8, `/api`), §5.2 (продукты).
- Решения: D-001 (TS 7.0.2 / Vite 8.3), D-004 (клиент — только превью), D-007 (оркестрация). Новое — D-012 (Vitest/Testing Library, react-router).

## Входные данные
- `frontend/` (Vite+React+TS скелет, `src/App.tsx`, `vite.config.ts` c proxy `/api`), `docs/API.md`, `docs/ARCHITECTURE.md`.

## Разрешено изменять (allowed files)
- `frontend/**` (структура `src/app|pages|features|shared`, конфиги Vite/Vitest/tsconfig/package.json), `Makefile` (frontend-check: добавить test), `README.md`, `docs/TEST_PLAN.md`, `docs/DECISIONS.md`, `docs/TASKS.md`, `docs/CHANGELOG.md`, `docs/DEVELOPMENT_PLAN.md`, `docs/tasks/TASK-030.md`

## Запрещено (forbidden)
- Менять backend и контракты API/DATABASE; хранить деньги во `float64`; секреты в коде; заглушки/TODO.

## Критерии готовности (acceptance criteria)
- [ ] `react-router-dom` подключён; маршруты `/` и `/catalog` работают, неизвестный путь → 404-страница.
- [ ] `shared/api/client.ts` — типизированный fetch + единый парсер ошибок формата §26 (тест).
- [ ] `Header`/`Footer` рендерятся из layout; навигация — рабочими маршрутами (без битых ссылок).
- [ ] Vitest + Testing Library настроены (`npm test`); есть тесты api-клиента и роутинга.
- [ ] `npm run lint`, `npm run typecheck`, `npm run build`, `npm test` — PASS; `make verify` — PASS.
- [ ] Отчёт заполнен.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO/frontend && npm ci && npm run lint && npm run typecheck && npm run build && npm test -- --run"
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO && make verify"
```

## Ожидаемый результат
- Рабочий каркас SPA с layout и тестовым контуром; TASK-031/032 добавляют страницы в готовую структуру.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `npm install` (react-router-dom 7.18.3, vitest 5.0.0, jsdom 30, @testing-library/react 16.3.3, jest-dom 7.0.1); `npm run lint/typecheck/build/test` (WSL)
- Результаты: PASS — lint clean; tsc -b clean; vite build 273.4 kB; 47 Vitest-тестов зелёные (api-клиент §26, роутинг, layout); структура feature-sliced (`app/pages/features/shared`); NotFound-страница для неизвестных путей.
- Известные проблемы: нет.
