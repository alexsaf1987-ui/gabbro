// Единый список навигации (§31, D-025): один источник для шапки и подвала,
// чтобы меню не расходилось. «Корзина» показывается только в шапке (с бейджем).

export interface NavItem {
  to: string
  label: string
  /** true — ссылка активна только на точном совпадении маршрута (главная). */
  end?: boolean
}

export const navItems: NavItem[] = [
  { to: '/', label: 'Главная', end: true },
  { to: '/catalog', label: 'Каталог' },
  { to: '/reviews', label: 'Отзывы' },
  { to: '/about', label: 'О нас' },
  { to: '/contacts', label: 'Контакты' },
  { to: '/delivery', label: 'Доставка' },
  { to: '/cart', label: 'Корзина' },
]

/** Пункты подвала: все разделы, кроме «Корзины» (D-025). */
export const footerNavItems: NavItem[] = navItems.filter((item) => item.to !== '/cart')
