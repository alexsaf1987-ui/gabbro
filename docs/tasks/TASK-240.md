# TASK-240 — Реальные фото вместо SVG-заглушек: галерея главной + фото-заглушки каталога (frontend)

- **Статус:** DONE 2026-09-19
- **Этап:** 26
- **Зависимости:** none
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Frontend-контент: `shared/content/*` (§7 — тексты/картинки как данные, не в JSX), Vitest + Testing Library.
- Подготовка статических ассетов Vite (`frontend/public/images/`), сжатие изображений (ImageMagick в WSL), проверка размеров/веса.
- Понимание §44 (seed-иллюстрации, легко заменяемые) и D-018 (загруженные в админке фото товара — всегда приоритетнее фолбэка).

## Необходимые тесты (§39–40)
- **unit (Vitest):**
  - новый `shared/content/productImages.test.ts`: маппинг по типоразмеру возвращает ожидаемые пути для 4 seed-размеров; неизвестный/пустой размер → `/images/texture.svg`.
  - существующий `HomePage.test.tsx` («галерея из данных») — остаётся зелёным без правок (контент по-прежнему из данных).
  - существующие `CatalogPage`/`CartPage`/`AreaCalculator` — без регрессий (фолбэк изображения не влияет на расчёты).
- **e2e (Playwright):** все `img` в блоке `.gallery` и в карточках каталога имеют `src`, начинающийся с `/images/` и оканчивающийся `.jpg`; запросы к этим файлам — `200`; SVG-заглушки `object-paving.svg`/`object-facade.svg` в DOM отсутствуют.
- **Перед коммитом:** `make verify` (lint/typecheck/Vitest/build) — зелёный.

## Цель
Заменить SVG-иллюстрации-заглушки на реальные фотографии габбро-диабаза, присланные владельцем: 3 карточки блока «Фактура и применение» на главной и фолбэк изображения карточки товара в каталоге (сейчас все 4 товара показывают `texture.svg`).

## Контекст (только релевантное!)
- Решение **D-047** (Этап 26): фото — статические ассеты `frontend/public/images/*.jpg` (D-002), сжатые (~880–1000 px, JPEG q≈82); галерея — 3 реальных фото, пункт «Облицовка фасада» удаляется (реального фото фасада нет); фолбэк каталога — по типоразмеру из `shared/content/productImages.ts`; окончательный фолбэк — `/images/texture.svg`; `object-paving.svg`/`object-facade.svg` удаляются.
- §7: «текст и изображения не должны быть зашиты в компоненты так, чтобы их нельзя было изменить без изменения бизнес-логики» — список галереи и маппинг фолбэка живут в модулях данных.
- §44: отсутствующие реальные данные (фото) — явно обозначенные seed-значения, легко заменяемые. Загруженные через админку фото (D-018) имеют приоритет: `ProductCard` использует `product.images[0]`, если он есть.
- Текущие заглушки: `frontend/public/images/{texture,object-paving,object-facade}.svg`; используются в `shared/content/home.ts` (галерея) и `features/catalog/components/ProductCard.tsx` (`src={image ? image.url : '/images/texture.svg'}`).
- Присланные владельцем фото (источник, вне репозитория):
  - `C:/Users/SummerMan/Downloads/Привер 3.jpg` (1280×853) — фактура колотой брусчатки; **дубликат** `пример4.jpg` (md5 `5b350a164b71b7586b673638e9be0992`).
  - `C:/Users/SummerMan/Downloads/Пример5.jpeg` (680×680) — плитка/мощение сверху.
  - `C:/Users/SummerMan/Downloads/пример6.jpg` (1500×650) — мощение брусчаткой (свободные кубы).
- Контракты `API.md`/`DATABASE.md`, backend, миграции, админка, корзина/checkout/расчёты — **не меняются**; CSS-вёрстка галереи/карточек (`index.css`) — не меняется.

## Входные данные
- Ветка с планированием Этапа 26 (D-047, брифы), `master` с Этапом 25.
- Файлы фото владельца (см. выше); ImageMagick (`convert`) в WSL — для сжатия.
- Существующие `shared/content/home.ts` (интерфейс `GalleryItem`), `features/catalog/components/ProductCard.tsx`, `shared/lib/size.ts` (`size_mm` — строка вида `80x80x50`).

## Разрешено изменять (allowed files)
- `frontend/public/images/*.jpg` (новые сжатые ассеты), удаление `frontend/public/images/object-paving.svg`, `frontend/public/images/object-facade.svg`
- `frontend/src/shared/content/home.ts`
- `frontend/src/shared/content/productImages.ts` (новый) и `frontend/src/shared/content/productImages.test.ts` (новый)
- `frontend/src/features/catalog/components/ProductCard.tsx`
- `e2e/tests/*.ts` (проверки изображений галереи/каталога)
- `docs/ARCHITECTURE.md` (§4: модуль фото-заглушек), `docs/TEST_PLAN.md` (новый unit-тест), `docs/tasks/TASK-240.md` (отчёт), `docs/TASKS.md` (статус), `docs/DEVELOPMENT_PLAN.md` (при закрытии), `docs/CHANGELOG.md`
- `tmp/` (gitignored: скрипты сжатия, снимки) — в коммит не попадает

## Запрещено (forbidden)
- `docs/API.md`, `docs/DATABASE.md`, `docs/DECISIONS.md`, `docs/archive/**`, `migrations/**`
- `backend/**` (включая seed: ассеты — frontend-статика, не uploads-БД)
- `frontend/src/index.css` и вёрстка/токены D-024/D-025; `frontend/src/features/{cart,checkout,delivery,reviews,admin}/**`; `shared/lib/**` (расчёты), кроме отсутствия правок
- Секреты/реальные значения в репозиторий (§27/§35); новые зависимости/CDN; чтение файлов из `Downloads` во время сборки (фото копируются в репозиторий один раз)

## Критерии готовности (acceptance criteria)
- [ ] В `frontend/public/images/` добавлены сжатые JPEG-фото (осмысленные имена), каждый файл ≤ ~250 КБ; исходные фото не коммитятся как есть.
- [ ] `homeContent.gallery` — 3 элемента с реальными фото (`.jpg`) и корректными подписями; пункт «Облицовка фасада» отсутствует; `object-paving.svg`/`object-facade.svg` удалены и нигде не используются.
- [ ] `ProductCard` берёт фолбэк из `shared/content/productImages.ts` по `product.size_mm`; при наличии загруженного фото — по-прежнему `product.images[0].url`; неизвестный размер → `/images/texture.svg`.
- [ ] `productImages.test.ts` — зелёный; `HomePage.test.tsx` — без правок и зелёный; e2e-проверки изображений — PASS.
- [ ] `make verify` — PASS; `make e2e` — PASS.

## Команды проверки
```bash
# в WSL, login-shell
cd frontend && npm run lint && npm run typecheck && npm test -- --run
make verify
make e2e
# точечно: сборка и наличие ассетов
ls -la frontend/public/images/*.jpg
```

## Ожидаемый результат
- Главная: блок «Фактура и применение» показывает 3 реальных фото габбро-диабаза; каталог: карточки товаров показывают фото-фолбэк по типоразмеру вместо нарисованной текстуры.
- SVG-заглушки `object-paving.svg`/`object-facade.svg` удалены; `texture.svg` остаётся последним фолбэком.
- Готово к TASK-241 (прод-выпуск и смоук); контракты и backend не тронуты.

## Отчёт (заполняется после исполнения)
- Статус: **DONE 2026-09-19**
- Команды:
  - `npm run lint && npm run typecheck && npm test -- --run` — PASS (Vitest 365, 52 файла).
  - `make verify` — **PASS** (verify-stamp `f2478e1`; gofmt/vet/go test + Vitest 365 + build + compose config).
  - `make e2e` — **19 passed**, включая новый `public-pages.spec.ts::TASK-240/D-047`.
- Результаты:
  - **Ассеты:** `gabbro-setts.jpg` 880×586 / 206 КБ, `gabbro-tiles.jpg` 880×880 / 193 КБ, `gabbro-paving.jpg` 1000×433 / 116 КБ; исходные фото владельца не коммитились.
  - **Главная:** `.gallery__item img` — 3 шт, `src` = `/images/gabbro-*.jpg`, каждый `200 image/jpeg`; SVG-заглушек нет.
  - **Каталог:** `.product-card__image` — 4 шт, `src` по типоразмеру (`.jpg`), не `texture.svg`; каждый `200`; при этом поле fallback-а не влияет на расчёты/цены.
  - **Удалены:** `object-paving.svg`, `object-facade.svg`; `texture.svg` — последний фолбэк для неизвестного размера.
- Известные проблемы: нет. Загруженные через админку фото товара (D-018) сохраняют приоритет; после загрузки реальных фото товаров статические фолбэки перестанут отображаться без правок кода.
