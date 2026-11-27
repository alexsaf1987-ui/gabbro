# TASK-262 — Справочник населённых пунктов Москвы и МО: параметризация генератора + датасет (scripts/data)

- **Статус:** DONE 2026-09-20
- **Этап:** 28
- **Зависимости:** TASK-260 (использует его `VITE_SETTLEMENTS_URL`)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Node-скрипты (ESM), Overpass API (OSM, ODbL); детерминированная генерация (TASK-153).

## Необходимые тесты (§39–40)
- Unit: параметры `--bbox/--out/--ua` генератора (дефолты прежние), валидация схемы датасета (`regions/districts/settlements`) — существующие тесты addressHints проходят против нового файла.
- Ручная smoke-проверка файла: «Мыти», «Химк», «Балаших» дают подсказки; размер ≤ 400 КБ.

## Цель
Получить локальный справочник населённых пунктов Москвы и Московской области (`frontend/public/data/settlements-ru-moscow.json`, ≤ 400 КБ, детерминированный, коммитится) тем же механизмом, что TASK-153, и параметризовать генератор под произвольный bbox (D-050 решение 4).

## Контекст (только релевантное!)
- TASK-153/D-033: справочник — мгновенные локальные подсказки без обращений из браузера; генератор `scripts/content/build-settlements.mjs` (Overpass, place=city|town|village, name:ru, MAX_BYTES=400КБ, детерминированный выход).
- D-050: демо-профиль Москвы; URL файла подставится через `VITE_SETTLEMENTS_URL` (TASK-260); прод-справочник Беларуси остаётся дефолтом.
- Источник — Overpass API; выгрузка одноразовая, результат коммитится (лицензия ODbL — сохранить упоминание в шапке файла/комментарии).

## Входные данные
- `scripts/content/build-settlements.mjs` (+ `settlementsGenerator.test.ts`, `addressHints.test.ts`).
- `frontend/public/data/settlements-by.json` — образец схемы.

## Разрешено изменять (allowed files)
- `scripts/content/build-settlements.mjs` (+ тесты) — параметры `--bbox=...`, `--out=...`, `--ua=...`, `--places=...` (дефолты — текущие значения Беларуси).
- `frontend/src/features/delivery/lib/settlementsGenerator.test.ts`, `frontend/src/features/delivery/lib/addressHints.test.ts` — тесты параметров и валидация реального файла датасета.
- `frontend/public/data/settlements-ru-moscow.json` (новый, сгенерированный).
- `docs/ENVIRONMENT.md`/`docs/DEPLOY.md` — одна строка про новый файл/параметр (если требуется по структуре доков).

## Запрещено (forbidden)
- `settlements-by.json` (прод-справочник не пересоздаётся), frontend-код подсказок (TASK-260), backend.
- Коммит «сырых» выгрузок Overpass (raw остаётся в `tmp/`, gitignored).

## Критерии готовности (acceptance criteria)
- [ ] Генератор с дефолтами даёт байт-в-байт прежний выход (тест детерминизма зелёный).
- [ ] `node scripts/content/build-settlements.mjs --bbox=<Москва+МО> --out=frontend/public/data/settlements-ru-moscow.json` создаёт валидный файл ≤ 400 КБ (при превышении — ограничить bbox или place=city|town и зафиксировать в отчёте).
- [ ] Файл проходит валидацию схемы addressHints (тест на реальном файле: города «Москва», «Мытищи», «Химки» находятся).
- [ ] `make verify` зелёный.

## Команды проверки
```bash
make verify
node scripts/content/build-settlements.mjs --help 2>&1 | head   # параметры видны
node -e "const d=require('./frontend/public/data/settlements-ru-moscow.json'); console.log(d.settlements.length, Buffer.byteLength(JSON.stringify(d)))"
```

## Ожидаемый результат
- В репо лежит датасет Москвы/МО; TASK-263 подключит его на демо через `VITE_SETTLEMENTS_URL=/data/settlements-ru-moscow.json`. Прод использует прежний BY-файл.

## Отчёт (заполняется после исполнения)
- Статус: **DONE 2026-09-20**
- Команды: `node scripts/content/build-settlements.mjs --help` — параметры видны; выгрузка raw (`tmp/fetch-moscow-settlements.sh`, Overpass `overpass-api.de`, 1 196 896 байт); `node scripts/content/build-settlements.mjs --input=tmp/settlements-ru-moscow-raw.json --out=frontend/public/data/settlements-ru-moscow.json`; `vitest run settlementsGenerator/addressHints`; `make verify` — PASS.
- Результаты:
  - Генератор параметризован: `--bbox=south,west,north,east` (валидация 4 чисел/диапазонов/порядка), `--places=city,town,village`, `--ua=`, `--out=`, `--input=`, `--help`; дефолты прежние (area BY, BY-файл, прежний User-Agent); `buildOverpassQuery`/`parseBbox`/`parseArgs` экспортированы и покрыты тестами; `buildDataset(elements, allowedPlaces)` фильтрует типы НП.
  - Сгенерирован `frontend/public/data/settlements-ru-moscow.json`: **2 373 НП, 99 районов, 10 областей, 111 002 байт** (≤ 400 КБ); bbox `54.2,35.1,56.97,40.2` (Москва + МО; на краях bbox попадают соседние области — для локальных подсказок это допустимо, зафиксировано). В файле есть «Москва», «Мытищи», «Химки», «Балашиха»; BY-справочник не пересоздавался.
  - Тесты: параметры/дефолты генератора, Overpass-запрос area/bbox + `--places`, реальный файл (размер, схема, подсказки «Мыти»→Мытищи, «Химк»→Химки, «Балаших»→Балашиха, «Москв»→Москва).
- Известные проблемы: raw-выгрузка остаётся в `tmp/` (gitignored), в репо не коммитится; при необходимости файл можно перегенерировать той же командой (детерминирован).
