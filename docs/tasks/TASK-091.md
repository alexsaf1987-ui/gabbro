# TASK-091 — SEO (title/meta/canonical/OG/sitemap/robots/schema.org)

- **Статус:** DONE
- **Этап:** 9
- **Зависимости:** TASK-090 (страницы /about, /contacts), TASK-030 (роутинг)
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- SEO-базис SPA: уникальные title/meta description/canonical/OG на маршрут, JSON-LD schema.org, sitemap.xml + robots.txt для статики, alt у изображений, корректные headings.

## Необходимые тесты (§39–40)
- unit/Vitest: `usePageMeta` — title/meta/canonical/OG проставляются в document и восстанавливаются при размонтировании.
- Validator-проверки (скрипт): title/desc/canonical/OG на каждой публичной странице, sitemap.xml и robots.txt доступны через dev-сервер/статику, JSON-LD на главной валиден (JSON.parse + тип).

## Цель
SEO-базис §28 на всех публичных страницах: уникальный title + meta description, canonical, OpenGraph, корректные headings, alt для изображений, sitemap.xml, robots.txt, микроразметка schema.org (LocalBusiness) на главной.

## Контекст (только релевантное!)
- ТЗ §28 (title/meta description/canonical/OG/headings/alt/sitemap/robots/человекочитаемые URL/schema.org), §31, §42 (чек-лист SEO: PASS), §44 (компания-заглушка — значения из site-content/settings).
- Frontend — Vite SPA без SSR: meta задаётся на клиенте при монтировании страницы (usePageMeta), статические файлы — в `frontend/public/` (копируются в dist, отдаются dev-сервером и prod-статикой backend D-002).
- Человекочитаемые URL уже есть: /, /catalog, /cart, /delivery, /checkout, /reviews, /about, /contacts.

## Входные данные
- `frontend/index.html` (базовые meta), `frontend/src/shared/content/site.ts` (companyName/phone/email/address — seed-заглушки §44), страницы этапов 0–8.

## Разрешено изменять (allowed files)
- `frontend/src/shared/lib/usePageMeta.ts` (+test), `frontend/src/app/App.tsx` (обёртка), все публичные страницы (вызовы usePageMeta), `frontend/src/shared/content/seo.ts` (тексты SEO-блоков), `frontend/public/robots.txt`, `frontend/public/sitemap.xml` (новые), `frontend/index.html`, `frontend/src/shared/ui/Header.tsx`/`Footer.tsx` (aria-label для ссылок, если нужно).

## Запрещено (forbidden)
- SSR/пререндеринг и новые зависимости (react-helmet и пр.) — стратегия выбрана без них (D-019); менять контракты API.

## Критерии готовности (acceptance criteria)
- [x] Каждая публичная страница: уникальный title (≤60 символов практика), meta description, canonical (URL текущего маршрута), OG (title/description/type/locale).
- [x] Главная: JSON-LD `LocalBusiness` + `OfferCatalog`-якоря (валидный JSON, без дублей при повторном монтировании).
- [x] sitemap.xml (5+ URL, lastmod) + robots.txt (Allow, Sitemap) доступны по HTTP.
- [x] alt у всех значимых изображений (карточки товара, фото отзывов, текстуры на главной), headings иерархичны (один h1 на страницу).
- [x] Vitest для usePageMeta; проверка файлов sitemap/robots.

## Команды проверки
```bash
cd frontend && npm test -- --run && npm run lint && npm run typecheck && npm run build
# после подъёма стека: curl /robots.txt, /sitemap.xml, title/OG на /, /catalog, /about, /contacts
```

## Ожидаемый результат
- Любая публичная страница имеет полный SEO-набор §28; поисковик видит sitemap/robots/разметку; чек-лист §42 «SEO: PASS» подтверждаем curl-смоуком.

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: vitest/lint/typecheck/build; curl-смоук tmp/smoke-seo.sh.
- Результаты: PASS (детали — CHANGELOG.md этапа 9).
- Известные проблемы: нет.