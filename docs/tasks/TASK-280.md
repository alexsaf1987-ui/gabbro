# TASK-280 — Демо-фото на всех страницах: галерея главной — единый снимок (frontend)

- **Статус:** DONE
- **Этап:** 31
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Контентные модули frontend (§7) + рыночный профиль `shared/content/market.ts` (D-050) + ассеты `shared/content/productImages.ts` (D-053).

## Необходимые тесты (§39–40)
- Vitest (unit): в `moscow`-профиле все `src` галереи главной — `/images/gabbro-demo.jpg`; без профиля — прежние `gabbro-setts/tiles/paving` (регресс D-047).

## Цель
Уточнение D-053 по замечанию владельца («Ты в каталоге только картинки поменял!»): в демо-профиле «Москва» единый снимок `gabbro-demo.jpg` показывается не только в карточках каталога, но и в галерее главной страницы. Вне профиля всё прежнее.

## Контекст (только релевантное!)
- Запрос владельца (2026-09-21): фото-замена должна охватывать все изображения демо-сайта, а не только `/catalog`.
- Решения: **D-047** (реальные фото по типоразмерам — BY-дефолт), **D-053** (карточки каталога → `gabbro-demo.jpg`), **D-054** решение 1 (галерея главной → тот же снимок; favicon/логотип — не фотографии, не трогаются).
- Контракты: `API.md`/`DATABASE.md` не меняются; backend/админка не затрагиваются.

## Входные данные
- `frontend/src/shared/content/home.ts` — `gallery: [setts, tiles, paving]` (src — `gabbro-setts/tiles/paving.jpg`), объект собирается через `marketDeep` при импорте.
- `frontend/src/shared/content/productImages.ts` — `demoCatalogImage = '/images/gabbro-demo.jpg'` (D-053).
- `frontend/src/shared/content/contentMoscow.test.ts` — образец тестов профиля (stubEnv + resetModules).
- `frontend/src/pages/HomePage.test.tsx` — проверяет галерею в BY-режиме (не должен меняться).

## Разрешено изменять (allowed files)
- `frontend/src/shared/content/home.ts`
- `frontend/src/shared/content/contentMoscow.test.ts`
- `docs/TEST_PLAN.md` (попутно)

## Запрещено (forbidden)
- `productImages.ts` (карточки каталога уже сделаны в D-053), `HomePage.tsx`/стили, другие контентные модули.
- Backend, админка, `API.md`/`DATABASE.md`, миграции, e2e-сценарии, прод-деплой.
- Удалять/переименовывать существующие ассеты `gabbro-*.jpg` (BY-вариант должен сохраниться).

## Критерии готовности (acceptance criteria)
- [ ] При `VITE_DEMO_PROFILE=moscow` все 3 `src` галереи главной — `/images/gabbro-demo.jpg`; alt-тексты не обязаны меняться.
- [ ] Без профиля галерея — прежние `/images/gabbro-setts.jpg`, `/images/gabbro-tiles.jpg`, `/images/gabbro-paving.jpg` (тесты D-047/HomePage зелёные).
- [ ] `npm run lint`, `npm run typecheck`, `npm test -- --run`, `npm run build` — PASS; `make verify` — PASS.
- [ ] `API.md`/`DATABASE.md` не изменялись; e2e-сценарии без правок.

## Команды проверки
```bash
cd frontend && npm test -- --run src/shared/content/contentMoscow.test.ts src/pages/HomePage.test.tsx
cd frontend && npm run lint && npm run typecheck && npm run build
make verify
```

## Ожидаемый результат
- Демо-главная показывает единый снимок во всех трёх плитках «Текстура и применение»; BY-вид не меняется; TASK-282 проверяет на демо-стенде.

## Отчёт (заполняется после исполнения)
- Статус: DONE 2026-09-21
- Команды: `npm test -- --run` (contentMoscow/HomePage/productImages), полный Vitest (415/56), `npm run lint`, `npm run typecheck`, `npm run build`, `make verify`; демо-смоук TASK-282.
- Результаты: PASS. В профиле `moscow` все 3 `src` галереи главной — `/images/gabbro-demo.jpg`; без профиля — прежние `gabbro-setts/tiles/paving` (D-047). На демо-стенде: 3 из 3 изображений галереи — единый снимок.
- Известные проблемы: нет.
