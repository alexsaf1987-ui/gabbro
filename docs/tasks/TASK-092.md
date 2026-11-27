# TASK-092 — Адаптив + доступность (a11y)

- **Статус:** DONE
- **Этап:** 9
- **Зависимости:** TASK-090 (новые страницы), все страницы этапов 3–8
- **Владелец:** текущая сессия (см. AGENTS.md)

## Необходимые skills (§48.4)
- Responsive CSS (desktop/laptop/tablet/mobile без «простого уменьшения» §29), a11y-минимум §33: semantic HTML, keyboard navigation, visible focus, labels, aria, отсутствие критической зависимости от hover, достаточная область нажатия.

## Необходимые тесты (§39–40)
- Vitest: мобильное меню — кнопка-бургер видима на mobile (matchMedia), открытие/закрытие, Esc/клик по ссылке закрывает, `aria-expanded`, фокус остаётся управляемым; skip-link первым в DOM.
- Линт/typecheck/build; ручной/скриптовый смоук: viewport 375×667 — меню, корзина, формы и карта не ломают layout.

## Цель
Полный адаптив §29 (включая бургер-меню для навигации §31 на mobile, удобные формы и карту) и a11y-минимум §33 на всех публичных страницах.

## Контекст (только релевантное!)
- ТЗ §29 (desktop/laptop/tablet/mobile; меню удобно; кнопки ≥ достаточная площадь нажатия; карта не ломает layout; корзина полностью доступна; формы удобны для телефона), §31 (Header адаптивный), §33 (семантика, клавиатура, visible focus, labels, aria, читаемость), §30 (footer flexbox, без fixed).
- Существующий CSS: media query только ≤760px (nav переносится строкой) — на mobile с 5+ пунктами + телефон это тесный ряд; нужен бургер.
- `prefers-reduced-motion` уже учтён (index.css:1035).

## Входные данные
- `frontend/src/shared/ui/Header.tsx` + CSS `.site-nav`, `frontend/src/index.css` (Media ≤760px), страницы с формами (checkout/reviews/contact) и Leaflet-карта (delivery).

## Разрешено изменять (allowed files)
- `frontend/src/shared/ui/Header.tsx` (+test), `frontend/src/shared/ui/Footer.tsx` (только при необходимости), `frontend/src/index.css`, `frontend/src/app/Layout.tsx` (skip-link), публичные страницы — только точечные a11y-правки (labels/aria/alt), `frontend/src/pages/DeliveryPage.tsx` (высота карты на mobile).

## Запрещено (forbidden)
- `position: fixed` для Footer (§30); ломать существующие тесты (206 Vitest этапа 8); менять поведение админки.

## Критерии готовности (acceptance criteria)
- [x] Навигация §31 на ≤760px — бургер-кнопка (aria-label/aria-expanded/aria-controls), меню раскрывается/закрывается (кнопка, Esc, выбор ссылки), на ≥761px — обычный ряд.
- [x] Skip-link «К содержанию» первым фокус-элементом; `:focus-visible` у всех интерактивных элементов (кнопки/ссылки/инпуты).
- [x] Минимальная площадь нажатия ~44px для навигации и основных кнопок на mobile; карта Leaflet на mobile помещается (высота через media, без горизонтального скролла).
- [x] Формы (checkout/reviews/contact) на mobile: поля во всю ширину, крупные инпуты; корзина полностью доступна.
- [x] Vitest мобильного меню; lint/typecheck/build PASS.

## Команды проверки
```bash
cd frontend && npm test -- --run && npm run lint && npm run typecheck && npm run build
# смоук: dev-стек, Playwright viewport mobile — меню/cart/checkout/delivery
```

## Ожидаемый результат
- Сайт комфортен на телефоне (меню, формы, карта, корзина), клавиатурная навигация и фокус корректны; §42 «Mobile: PASS».

## Отчёт (заполняется после исполнения)
- Статус: DONE
- Команды: vitest/lint/typecheck/build; Playwright mobile-смоук.
- Результаты: PASS (детали — CHANGELOG.md этапа 9).
- Известные проблемы: нет.