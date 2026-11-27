// Страница «Доставка» — информационный раздел (§13–14, D-041, D-042): собственный транспорт,
// от чего зависит стоимость, классы транспорта, самовывоз (D-030) и контакты.
// Расчёт доставки — в корзине (`/cart`, DeliveryCalculator); CTA ведёт туда:
// на этой странице карты, калькулятора и состава заказа нет.
import { Link } from 'react-router-dom'
import { usePublicSettings } from '../features/contact/usePublicSettings'
import { deliveryContent } from '../shared/content/delivery'
import { SEOTexts } from '../shared/content/seo'
import { siteContent, telHref } from '../shared/content/site'
import { usePageMeta } from '../shared/lib/usePageMeta'
import { PageHero } from '../shared/ui/PageHero'
import { PageLead } from '../shared/ui/PageLead'

export function DeliveryPage() {
  usePageMeta({ title: SEOTexts.delivery.title, description: SEOTexts.delivery.description })
  const settings = usePublicSettings()

  // Контакты и адрес склада — из GET /api/settings/public (§5.9) с fallback на seed (D-005).
  const phone = settings?.contact_phone ?? siteContent.phone
  const email = settings?.contact_email ?? siteContent.email
  const address = settings?.contact_address ?? siteContent.address
  const warehouseAddress = settings?.warehouse.address ?? siteContent.address

  return (
    <>
      <PageHero eyebrow={deliveryContent.eyebrow} title={deliveryContent.title} />
      <div className="container section delivery-page">
        <PageLead>{deliveryContent.lead}</PageLead>

        <div className="delivery-page__grid">
          {deliveryContent.features.map((feature) => (
            <section key={feature.id} className="delivery-page__block">
              <h2>{feature.title}</h2>
              <p>{feature.text}</p>
            </section>
          ))}

          <section className="delivery-page__block">
            <h2>{deliveryContent.transportTitle}</h2>
            <ul className="delivery-page__transport">
              {deliveryContent.transports.map((transport) => (
                <li key={transport.id}>
                  <strong>{transport.label}</strong>
                  <span>{transport.text}</span>
                </li>
              ))}
            </ul>
            <p className="delivery-page__note">{deliveryContent.transportNote}</p>
          </section>
        </div>

        <section className="delivery-page__contacts" aria-label={deliveryContent.contactsTitle}>
          <h2>{deliveryContent.contactsTitle}</h2>
          <p>{deliveryContent.contactsText}</p>
          <dl className="delivery-page__details">
            <div>
              <dt>Телефон</dt>
              <dd>
                <a href={telHref(phone)}>{phone}</a>
              </dd>
            </div>
            <div>
              <dt>Email</dt>
              <dd>
                <a href={`mailto:${email}`}>{email}</a>
              </dd>
            </div>
            <div>
              <dt>Адрес</dt>
              <dd>{address}</dd>
            </div>
            <div>
              <dt>Склад</dt>
              <dd>{warehouseAddress}</dd>
            </div>
            <div>
              <dt>Режим работы</dt>
              <dd>{siteContent.workHours}</dd>
            </div>
          </dl>
        </section>

        <div className="delivery-page__actions">
          <Link className="button button--primary" to="/catalog">
            {deliveryContent.catalogCta}
          </Link>
          <Link className="button button--secondary" to="/cart">
            {deliveryContent.checkoutCta}
          </Link>
        </div>
      </div>
    </>
  )
}
