# TASK-272 — Демо-фото каталога: единый снимок для всех карточек (frontend)

- **Статус:** DONE
- **Этап:** 30
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Статические ассеты frontend (`public/images`), `shared/content/productImages.ts`, рыночный модуль `market.ts` (D-050).

## Необходимые тесты (§39–40)
- Vitest (unit): в `moscow`-профиле `productImagePlaceholder` для всех 4 seed-размеров и для неизвестного/пустого возвращает `/images/gabbro-demo.jpg`; вне профиля — прежние фото по типоразмерам/фолбэк (регресс D-047).
- Проверка ассета: файл существует, `image/jpeg`, разумный размер (сжат), отвечает 200 после сборки (финально в TASK-273 на демо).

## Цель
Заменить на демо-стенде все фото карточек каталога на один присланный владельцем снимок габбро (`C:\Users\SummerMan\Downloads\image (2).jpg`): в демо-профиле «Москва» любой товар показывает этот ассет. Вне профиля (прод/локально) фото по типоразмерам D-047 остаются.

## Контекст (только релевантное!)
- Запрос владельца (2026-09-21): «Картинки замени все на эту `image (2).jpg` — касается только сайта на `https://45.144.179.134.sslip.io/catalog`».
- Решения: **D-047** (реальные фото по типоразмеру — BY-дефолт), **D-050** (демо-профиль `VITE_DEMO_PROFILE`), **D-053** решение 3 (в moscow-профиле единый ассет `gabbro-demo.jpg`; галерея главной — вне объёма). Область — карточки `/catalog`; условие выбора фото: `product.images` пуст в демо-БД (проверено: `product_images` пуста), иначе приоритет у загруженного админом фото (D-018) сохраняется.
- Контракты: `API.md`/`DATABASE.md` не меняются.

## Входные данные
- Исходник: `C:\Users\SummerMan\Downloads\image (2).jpg` (JPEG 1248×832, ~612 КБ, EXIF).
- `frontend/src/shared/content/productImages.ts` (`placeholderBySize`, `fallbackProductImage`, `productImagePlaceholder`), `productImages.test.ts`.
- `frontend/src/features/catalog/components/ProductCard.tsx` — уже использует `productImagePlaceholder` при пустом `product.images` (менять не нужно).
- Существующие ассеты-образцы: `frontend/public/images/gabbro-tiles.jpg` и др. (только как ориентир по весу/размеру; не удалять/не менять).

## Разрешено изменять (allowed files)
- `frontend/public/images/gabbro-demo.jpg` (новый ассет; сжатая копия исходника)
- `frontend/src/shared/content/productImages.ts`
- `frontend/src/shared/content/productImages.test.ts`
- `docs/TEST_PLAN.md` (попутно — новые unit-кейсы)

## Запрещено (forbidden)
- Галерея главной (`shared/content/home.ts`) и её ассеты — не трогать (вне запроса).
- Удалять/заменять существующие `gabbro-*.jpg`/`texture.svg`, менять BY-маппинг типоразмеров.
- Backend, админка, `API.md`/`DATABASE.md`, e2e-сценарии, prod-деплой.

## Критерии готовности (acceptance criteria)
- [ ] `frontend/public/images/gabbro-demo.jpg` — валидный JPEG (без EXIF/метаданных), размер ≤ 300 КБ, визуально — тот же снимок.
- [ ] При `VITE_DEMO_PROFILE=moscow`: все 4 seed-размера → `/images/gabbro-demo.jpg`; `null`/пустой/неизвестный размер → тоже `/images/gabbro-demo.jpg`.
- [ ] Без профиля поведение прежнее (тесты D-047 зелёные: `gabbro-tiles/setts/paving` и `texture.svg`).
- [ ] `npm run lint`, `npm run typecheck`, `npm test -- --run`, `npm run build` (ассет попадает в `dist/images/`) — PASS; `make verify` — PASS.

## Команды проверки
```bash
cd frontend && npm test -- --run src/shared/content/productImages.test.ts
file frontend/public/images/gabbro-demo.jpg
cd frontend && npm run lint && npm run typecheck && npm run build
ls -la frontend/dist/images/gabbro-demo.jpg
make verify   # WSL: make verify
```

## Ожидаемый результат
- Демо-каталог показывает единый снимок владельца; прод/локальный BY-вид — без изменений; откат = перевыпуск без профиля.
- TASK-273 проверяет на демо-стенде: все `<img>` карточек `/catalog` → `gabbro-demo.jpg` (200 `image/jpeg`).

## Отчёт (заполняется после исполнения)
- Статус: DONE 2026-09-21
- Команды: `ffmpeg -bitexact` (сжатие/очистка метаданных), `file`/`ls -la`; `npm test -- --run src/shared/content/productImages.test.ts`; полный Vitest (413/56), `npm run lint`, `npm run typecheck`, `npm run build`; демо-смоук — TASK-273.
- Результаты: PASS. Ассет — JPEG 1248×832, 277 606 байт, без EXIF/комментария кодера; в профиле `moscow` `productImagePlaceholder` возвращает `/images/gabbro-demo.jpg` для всех 4 размеров и для неизвестного/пустого; BY-фото D-047 и `texture.svg` не изменены. На демо: 4 карточки `/catalog` — единый ассет, файл отвечает 200 `image/jpeg`.
- Известные проблемы: нет.
