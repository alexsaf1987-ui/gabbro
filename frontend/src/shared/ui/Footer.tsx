import { Link } from 'react-router-dom'
import { usePublicSettings } from '../../features/contact/usePublicSettings'
import { footerNavItems } from '../../shared/content/nav'
import { siteContent, telHref } from '../../shared/content/site'

/**
 * Подвал: контакты из GET /api/settings/public (§5.9, TASK-141/143) с fallback
 * на seed-контент (D-005) + полное меню разделов из единого списка nav.ts (D-025).
 */
export function Footer() {
  const settings = usePublicSettings()

  const companyName = settings?.company_name ?? siteContent.companyName
  const phone = settings?.contact_phone ?? siteContent.phone
  const email = settings?.contact_email ?? siteContent.email
  const address = settings?.contact_address ?? siteContent.address

  return (
    <footer className="site-footer">
      <div className="container site-footer__inner">
        <div className="site-footer__brand">
          <p className="site-footer__name">{companyName}</p>
          <p className="site-footer__tagline">{siteContent.tagline}</p>
        </div>
        <div className="site-footer__contacts" id="contact">
          <a href={telHref(phone)}>{phone}</a>
          <a href={`mailto:${email}`}>{email}</a>
          <span>{address}</span>
          <span>{siteContent.workHours}</span>
        </div>
        <nav className="site-footer__nav" aria-label="Меню подвала">
          {footerNavItems.map((item) => (
            <Link key={item.to} to={item.to}>
              {item.label}
            </Link>
          ))}
        </nav>
      </div>
    </footer>
  )
}
