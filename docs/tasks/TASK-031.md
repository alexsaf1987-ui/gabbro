# TASK-031 — Каталог + калькулятор площади

- **Статус:** DONE
- **Этап:** 3
- **Зависимости:** TASK-030 (каркас), TASK-022 (GET /api/products)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Бриф; §8 (каталог), §10 (расчёт), §40 (инварианты), API.md §4 (формулы), §5.2/5.3.

## Необходимые тесты (§39–40)
- Unit (frontend): превью-расчёты `quantity=ceil(area×pcs)`, `weight=area×weight`, `line_total=round_half_up(area×price_minor)`; инварианты: отрицательная/нулевая площадь, NaN/Infinity, границы (≤100000, ≤3 знаков).
- Component: карточка товара; калькулятор (ввод площади → кол-во/вес/стоимость); каталог (loading/error/empty + успешный рендер по мокапу API).
- Regression: lint/typecheck/build/test — зелёные.

## Цель
Страница каталога тянет товары из `GET /api/products`, показывает характеристики §8 (название, размер, толщина, шт/м², кг/м², цена BYN, описание, фото/заглушка), и калькулятор площади с превью количества/веса/стоимости (§10) — под тестами.

## Контекст (только релевантное!)
- §8 перечень полей карточки; §10 формулы; §11 — только BYN, цена за 1 м² (D-003, D-009); §40 — инварианты площади.
- API.md §4: `quantity = ceil(area × pcs_per_m2)`, `weight_kg = round_half_up(area × weight_per_m2, 3)`, `line_total_minor = round_half_up(area × price_byn_minor)`. Формат ответа §5.2.
- D-004: клиент считает **только превью**, финальные суммы — сервер (этап checkout).

## Входные данные
- `frontend/src/shared/api/client.ts`, `frontend/src/shared/lib/*`, `frontend/src/features/catalog/*` (из TASK-030), `docs/API.md` §4–5.

## Разрешено изменять (allowed files)
- `frontend/**` (catalog feature, shared/lib, shared/api/types, страница каталога, CSS), `frontend/package.json` (+lock), `docs/TEST_PLAN.md`, `docs/TASKS.md`, `docs/CHANGELOG.md`, `docs/DEVELOPMENT_PLAN.md`, `docs/tasks/TASK-031.md`

## Запрещено (forbidden)
- Менять backend/контракты; считать деньги `float64`; определять финальную стоимость заказа на клиенте; заглушки/TODO.

## Критерии готовности (acceptance criteria)
- [ ] Каталог: `GET /api/products` через api-клиент; состояния loading/error/empty/данные; сортировка id asc (как отдаёт API).
- [ ] Карточка показывает §8-поля; цена — из `price_byn_minor` в BYN (без float-арифметики по деньгам).
- [ ] Калькулятор площади: превью количества/веса/стоимости по формулам §4; невалидный ввод (пусто/≤0/>100000/NaN) не даёт значение.
- [ ] Unit-тесты расчётов и компонентов — PASS; покрыты инварианты §40.
- [ ] `npm run lint/typecheck/build/test` и `make verify` — PASS.
- [ ] Отчёт заполнен.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO/frontend && npm test -- --run && npm run lint && npm run build"
wsl -d Ubuntu -- bash -lc "cd /mnt/c/Users/SummerMan/GABBRO && make verify"
```

## Ожидаемый результат
- Каталог с рабочими превью-расчётами под тестами; TASK-032 добавляет главную, этап 4 — корзину.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: `npm test -- --run`, `npm run lint/typecheck/build`; smoke-скрипт: postgres+migrate+seed → backend → `curl /api/products` (4 товара, поля DTO совпадают с типами frontend)
- Результаты: PASS — каталог с состояниями loading/error/empty/ready; карточка §8 (размер/толщина/шт·кг/цена BYN/описание/фото-фолбэк); калькулятор превью (quantity/weight/line_total по §4, целочисленная арифметика, half-up); unit+component-тесты (включая инварианты §40: отрицательная/нулевая/NaN/Infinity/границы) — зелёные.
- Известные проблемы: нет.
