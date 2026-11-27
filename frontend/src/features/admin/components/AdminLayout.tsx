import { Link, NavLink, Outlet } from 'react-router-dom'
import { useAdminSession } from '../session'

const navItems = [
  { to: '/admin', label: 'Dashboard', end: true },
  { to: '/admin/products', label: 'Товары', end: false },
  { to: '/admin/orders', label: 'Заказы', end: false },
  { to: '/admin/reviews', label: 'Отзывы', end: false },
  { to: '/admin/tariffs', label: 'Тарифы', end: false },
  { to: '/admin/settings', label: 'Настройки', end: false },
  { to: '/admin/contacts', label: 'Сообщения', end: false },
]

/** Каркас админки: навигация §21 + выход (§6.2). */
export function AdminLayout() {
  const { admin, logout } = useAdminSession()

  return (
    <div className="admin">
      <header className="admin-header">
        <Link className="admin-header__brand" to="/admin">
          Габбро · админка
        </Link>
        <nav className="admin-nav" aria-label="Разделы админки">
          {navItems.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.end}
              className={({ isActive }) => (isActive ? 'admin-nav__link admin-nav__link--active' : 'admin-nav__link')}
            >
              {item.label}
            </NavLink>
          ))}
        </nav>
        <div className="admin-header__user">
          <span className="admin-header__username">{admin?.username}</span>
          <Link className="admin-header__site" to="/">
            На сайт
          </Link>
          <button type="button" className="button" onClick={() => void logout()}>
            Выйти
          </button>
        </div>
      </header>
      <main className="admin-main">
        <Outlet />
      </main>
    </div>
  )
}