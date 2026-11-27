import { useEffect, useState } from 'react'
import { Link, NavLink, useLocation } from 'react-router-dom'
import { usePublicSettings } from '../../features/contact/usePublicSettings'
import { navItems } from '../../shared/content/nav'
import { copyPhoneToClipboard, siteContent, telHref } from '../../shared/content/site'
import { useCartItems } from '../../shared/lib/cartStore'
import { useMediaQuery } from '../../shared/lib/useMediaQuery'

const MOBILE_QUERY = '(max-width: 760px)'

/**
 * Header §31: логотип, навигация (единый список nav.ts), телефон, корзина.
 * На ≤760px навигация сворачивается в бургер (§29): aria-expanded/aria-controls,
 * закрытие по Esc, выбору ссылки и смене маршрута.
 * Телефон (D-025): на мобиле — tel:-ссылка, на десктопе — копирование в буфер + тост.
 * Название компании и телефон — из настроек админки (§5.9, TASK-143) с fallback D-005.
 */
export function Header() {
  const cartItems = useCartItems()
  const location = useLocation()
  const isMobile = useMediaQuery(MOBILE_QUERY)
  const settings = usePublicSettings()
  const [menuOpen, setMenuOpen] = useState(false)
  const [phoneCopied, setPhoneCopied] = useState(false)

  const companyName = settings?.company_name ?? siteContent.companyName
  const phone = settings?.contact_phone ?? siteContent.phone

  // Смена маршрута закрывает меню (в т.ч. при переходе по ссылке).
  useEffect(() => {
    setMenuOpen(false)
  }, [location.pathname])

  // Esc закрывает открытое меню (§33: keyboard navigation).
  useEffect(() => {
    if (!menuOpen) return
    function onKeyDown(event: KeyboardEvent): void {
      if (event.key === 'Escape') setMenuOpen(false)
    }
    document.addEventListener('keydown', onKeyDown)
    return () => document.removeEventListener('keydown', onKeyDown)
  }, [menuOpen])

  // Тост «Номер скопирован» показывается 2 секунды.
  useEffect(() => {
    if (!phoneCopied) return
    const timer = window.setTimeout(() => setPhoneCopied(false), 2000)
    return () => window.clearTimeout(timer)
  }, [phoneCopied])

  async function handlePhoneClick(): Promise<void> {
    const copied = await copyPhoneToClipboard(phone)
    if (copied) setPhoneCopied(true)
  }

  const navOpen = !isMobile || menuOpen

  return (
    <header className="site-header">
      <div className="container site-header__inner">
        <Link className="site-header__brand" to="/">
          <span className="site-header__brand-mark" aria-hidden="true" />
          {companyName}
        </Link>

        <button
          type="button"
          className="site-burger"
          aria-label={menuOpen ? 'Закрыть меню' : 'Открыть меню'}
          aria-expanded={isMobile ? menuOpen : undefined}
          aria-controls="site-navigation"
          onClick={() => setMenuOpen((open) => !open)}
        >
          <span className="site-burger__line" aria-hidden="true" />
          <span className="site-burger__line" aria-hidden="true" />
          <span className="site-burger__line" aria-hidden="true" />
        </button>

        <nav
          id="site-navigation"
          className={navOpen ? 'site-nav site-nav--open' : 'site-nav'}
          aria-label="Основная навигация"
        >
          {navItems.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.end}
              className={({ isActive }) => (isActive ? 'site-nav__link site-nav__link--active' : 'site-nav__link')}
            >
              {item.label}
              {item.to === '/cart' && cartItems.length > 0 && (
                <span className="site-nav__badge" aria-label={`позиций: ${cartItems.length}`}>
                  {cartItems.length}
                </span>
              )}
            </NavLink>
          ))}
        </nav>

        <div className="site-header__phone-wrap">
          {isMobile ? (
            <a className="site-header__phone" href={telHref(phone)}>
              {phone}
            </a>
          ) : (
            <button
              type="button"
              className="site-header__phone site-header__phone--copy"
              title="Нажмите, чтобы скопировать номер"
              onClick={() => void handlePhoneClick()}
            >
              {phone}
            </button>
          )}
          {phoneCopied && (
            <span className="copy-toast" role="status">
              Номер скопирован
            </span>
          )}
        </div>
      </div>
    </header>
  )
}
