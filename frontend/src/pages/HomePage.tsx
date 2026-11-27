import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { usePublicSettings } from '../features/contact/usePublicSettings'
import { homeContent } from '../shared/content/home'
import { copyPhoneToClipboard, siteContent, telHref } from '../shared/content/site'
import { SEOTexts, homeJsonLd } from '../shared/content/seo'
import { usePageMeta } from '../shared/lib/usePageMeta'
import { useMediaQuery } from '../shared/lib/useMediaQuery'

/**
 * Телефон в секции «Контакты» (D-025): на мобиле — набор номера,
 * на десктопе — копирование в буфер с тостом (как в шапке).
 */
function PhoneCta({ phone }: { phone: string }) {
  const isMobile = useMediaQuery('(max-width: 760px)')
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    if (!copied) return
    const timer = window.setTimeout(() => setCopied(false), 2000)
    return () => window.clearTimeout(timer)
  }, [copied])

  async function handleClick(): Promise<void> {
    const ok = await copyPhoneToClipboard(phone)
    if (ok) setCopied(true)
  }

  return (
    <span className="phone-cta">
      {isMobile ? (
        <a className="button button--primary" href={telHref(phone)}>
          {phone}
        </a>
      ) : (
        <button
          type="button"
          className="button button--primary"
          title="Нажмите, чтобы скопировать номер"
          onClick={() => void handleClick()}
        >
          {phone}
        </button>
      )}
      {copied && (
        <span className="copy-toast" role="status">
          Номер скопирован
        </span>
      )}
    </span>
  )
}

/** Главная страница (§7): контент — из модуля данных, не зашит в JSX. */
export function HomePage() {
  usePageMeta({ title: SEOTexts.home.title, description: SEOTexts.home.description, jsonLd: homeJsonLd })
  const settings = usePublicSettings()
  const companyName = settings?.company_name ?? siteContent.companyName
  const address = settings?.contact_address ?? siteContent.address
  const phone = settings?.contact_phone ?? siteContent.phone
  const { hero, advantagesTitle, advantages, propertiesTitle, propertiesNote, properties, galleryTitle, gallery, cta } =
    homeContent

  return (
    <>
      <section className="hero">
        <div className="container hero__inner">
          <p className="hero__eyebrow">{hero.eyebrow}</p>
          <h1 className="hero__title">{hero.title}</h1>
          <p className="hero__subtitle">{hero.subtitle}</p>
          <div className="hero__actions">
            {cta.map((action) =>
              action.to.startsWith('#') ? (
                <a key={action.id} className={`button button--${action.variant}`} href={action.to}>
                  {action.label}
                </a>
              ) : (
                <Link key={action.id} className={`button button--${action.variant}`} to={action.to}>
                  {action.label}
                </Link>
              ),
            )}
          </div>
        </div>
      </section>

      <section className="container section">
        <p className="section-chip">Преимущества</p>
        <h2>{advantagesTitle}</h2>
        <ul className="advantage-list">
          {advantages.map((advantage) => (
            <li key={advantage.id} className="advantage-card">
              <h3>{advantage.title}</h3>
              <p>{advantage.description}</p>
            </li>
          ))}
        </ul>
      </section>

      <section className="container section">
        <p className="section-chip">Паспорт камня</p>
        <h2>{propertiesTitle}</h2>
        <p className="lead">{propertiesNote}</p>
        <dl className="property-table">
          {properties.map((property) => (
            <div key={property.id} className="property-table__row">
              <dt>{property.label}</dt>
              <dd>{property.value}</dd>
            </div>
          ))}
        </dl>
      </section>

      <section className="container section">
        <p className="section-chip">Фактура и объекты</p>
        <h2>{galleryTitle}</h2>
        <div className="gallery">
          {gallery.map((item) => (
            <figure key={item.id} className="gallery__item">
              <img src={item.src} alt={item.alt} loading="lazy" width={420} height={300} />
              <figcaption>{item.alt}</figcaption>
            </figure>
          ))}
        </div>
      </section>

      <section className="container section section--center">
        <p className="section-chip">Контакты</p>
        <h2>{companyName}</h2>
        <p className="lead">{siteContent.tagline}.</p>
        <p>Склад — {address}</p>
        <p>{siteContent.workHours}</p>
        <PhoneCta phone={phone} />
      </section>
    </>
  )
}