# TASK-295 — Content-Security-Policy: внедрение или осознанный отказ

- **Статус:** DONE 2026-10-09
- **Этап:** 34
- **Зависимости:** TASK-292 (результаты DAST учитываются при выборе источников CSP)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Настройка `Content-Security-Policy` в backend-middleware (или nginx) без поломки Метрики/Leaflet/API; unit/httpapi-тесты, e2e, смоук; чтение D-048 и D-056.

## Необходимые тесты (§39–40)
- httpapi-тест: ответы содержат `Content-Security-Policy` с ожидаемыми директивами.
- e2e/смоук: публичные страницы (Метрика `mc.yandex.ru`, тайлы OSM, API `self`) и `/admin` работают без нарушений CSP (или нарушения задокументированы).
- Регрессия: `make e2e` зелёный; Метрика по-прежнему загружается на публичных страницах и отсутствует на `/admin` (D-048).

## Цель
Закрыть задокументированный остаточный риск: выставлять `Content-Security-Policy` для публичных и admin-страниц (либо, при доказанной несовместимости, оформить осознанный отказ с расширенным обоснованием) — не сломав Метрику, карту Leaflet и API.

## Контекст (только релевантное!)
- `docs/SECURITY.md` (раздел «Аналитика: Яндекс.Метрика»): `Content-Security-Policy` сейчас **не выставляется**; при введении CSP в `script-src`/`connect-src` обязаны попасть `mc.yandex.ru` и `yandex.ru`, иначе аналитика «отвалится молча».
- Действующие заголовки (`backend/internal/httpapi/middleware.go`): `X-Frame-Options`, `X-Content-Type-Options`, `Referrer-Policy`, `X-Request-Id`. CSP добавляется рядом; контракты не меняются.
- Внешние источники, которые надо учесть: `mc.yandex.ru`/`yandex.ru` (D-048, только публичные страницы), тайлы Leaflet/OSM (`*.tile.openstreetmap.org`), собственные API (self), возможно inline-стили (Leaflet) — для них `style-src`/`img-src`/`frame-src`.
- Решение **D-056**: CSP внедряется в этом этапе; при реальной несовместимости — отказ с обоснованием и отдельной записью.
- Демо-профиль добавляет `noindex`/баннер, но не новые внешние источники (D-050); Метрика на `/admin` не грузится.

## Входные данные
- `backend/internal/httpapi/middleware.go` (+ существующие тесты middleware), `frontend/src/shared/lib/metrica.ts`, `frontend/src/features/delivery/**` (Leaflet), `docker/nginx.conf`, e2e `metrica.spec.ts`, `docs/SECURITY.md`, `docs/TEST_PLAN.md`.

## Разрешено изменять (allowed files)
- `backend/internal/httpapi/middleware.go` и его тесты — заголовок CSP;
- `docker/nginx.conf` — если CSP выставляется на nginx (дополнительно/альтернативно);
- `frontend/**` — только если для совместимости нужны мелкие правки (например nonce/удаление inline-скрипта);
- `e2e/**` — проверки отсутствия ошибок CSP;
- `docs/SECURITY.md`, `docs/TEST_PLAN.md` — результат и политика CSP.

## Запрещено (forbidden)
- Менять `API.md`/`DATABASE.md`, миграции, prod-код вне middleware/frontend-совместимости;
- ослаблять CSP «на всё» (`unsafe-eval`, `*`) без явного обоснования и записи; ломать Метрику/карту молча;
- менять D-048-поведение (счётчик только на публичных страницах, `/admin` вне счётчика).

## Критерии готовности (acceptance criteria)
- [ ] Заголовок `Content-Security-Policy` присутствует в ответах (значение зафиксировано); либо оформлен осознанный отказ с обоснованием в `docs/SECURITY.md`.
- [ ] Публичные страницы работают: Метрика `mc.yandex.ru`/`yandex.ru` разрешена, тайлы Leaflet/OSM грузятся, API/self — ок; `/admin` работает и остаётся вне счётчика.
- [ ] Есть тест(ы) на заголовок; e2e не фиксирует ошибок CSP на ключевых страницах.
- [ ] `make verify`, `make e2e`, `make plan-check`, `make docs-check` — зелёные.
- [ ] Изменение проверено смоуком на локальном (dev/prod-подобном) стеке; при необходимости — прод-смоук.

## Команды проверки
```bash
wsl -d Ubuntu -- bash -lc 'cd /mnt/c/Users/SummerMan/GABBRO && make verify && make e2e'
# локальный смоук заголовка:
curl -sI https://localhost | grep -i content-security-policy
```

## Ожидаемый результат
- CSP выставлен (или зафиксирован обоснованный отказ); `docs/SECURITY.md` синхронизирован (раздел про Метрику/CSP актуализирован); регрессий аналитики/карты нет.

## Отчёт (заполняется после исполнения)
- Статус: DONE 2026-10-09. CSP внедрена (не отказ). Все acceptance criteria выполнены фактически; одно известное нарушение (рекламный DoubleClick-пиксель Метрики) задокументировано в `docs/SECURITY.md`.
- Команды:
  - `go test ./internal/httpapi/ -run TestSecurityHeaders` (WSL) → ok;
  - `bash e2e/scripts/run-e2e.sh tests/csp.spec.ts` → 3/3 PASS; `make e2e` → 24/24 PASS;
  - `make verify` (WSL) → PASS (Go-тесты, frontend vitest 419, typecheck, build, docs/plan/security-check, gofmt, compose config);
  - смоук на реальном `mc.yandex.ru` (временный спек, удалён): главная → каталог → корзина (карта) → контакты → `/admin/login`;
  - прод-подобный: `vite build` + Go-сервер со `STATIC_DIR` → `curl -sI` заголовок на `/`, `/catalog`, `/admin`, `/api/products`, `/api/health`.
- Результаты:
  - Политика: `default-src self`; `script-src self mc.yandex.ru mc.yandex.md` (без unsafe-inline/eval); `style-src self unsafe-inline`; `img-src` — OSM-тайлы + `*.mc.yandex.*`; `connect-src` — Метрика + `wss://` + `adstat.yandex.ru`; `frame-src` — iframe синхронизации Метрики; `object-src none`, `frame-ancestors none`.
  - Реальный счётчик: `tag.js`, `watch`, `clmap`, `tag_phono` — 200; нарушений на каталоге/корзине/контактах/админке — 0.
  - Создано/изменено: `backend/internal/httpapi/middleware.go` (CSP), `backend/internal/httpapi/middleware_test.go` (новый), `frontend/vite.config.ts` (dev CSP + nonce только в serve), `e2e/tests/csp.spec.ts` (новый), `docs/SECURITY.md`, `docs/TEST_PLAN.md`, `docs/DECISIONS.md` (D-056, реализация), `docs/TASKS.md`, `docs/CHANGELOG.md`.
- Известные проблемы:
  - Пиксель синхронизации рекламных ID Метрики (`yandex.ru/an/mapuid` → `cm.g.doubleclick.net`) блокируется CSP — осознанно (рекламный домен не разрешается); вне аналитики; задокументировано в `SECURITY.md`.
  - e2e подменяет `mc.yandex.ru` пустым ответом — реальный трафик проверен только смоуком; при изменении Метрики повторить смоук.
  - Две копии политики (`middleware.go` и `vite.config.ts`); синхронизация — по комментарию и тесту на директивы, не автоматически.
  - Повторный `make dast` для подтверждения CSP — после выката на прод (в этом таске прод не менялся).
