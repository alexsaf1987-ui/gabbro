// Публичная страница «Контакты» (§6.5): контакты из GET /api/settings/public (§5.9)
// с fallback на site-content (D-005) + форма обратной связи (§5.8).
import { useEffect, useState } from 'react'
import { fetchPublicSettings } from '../features/contact/api'
import { ContactForm } from '../features/contact/components/ContactForm'
import { messengerLabel } from '../features/contact/lib/messenger'
import { pageHeroContent } from '../shared/content/pageHero'
import { SEOTexts } from '../shared/content/seo'
import { siteContent, telHref } from '../shared/content/site'
import { usePageMeta } from '../shared/lib/usePageMeta'
import { PageHero } from '../shared/ui/PageHero'
import { PageLead } from '../shared/ui/PageLead'
import type { PublicSettings } from '../features/contact/types'

export function ContactsPage() {
  usePageMeta({ title: SEOTexts.contacts.title, description: SEOTexts.contacts.description })
  const [settings, setSettings] = useState<PublicSettings | null>(null)

  useEffect(() => {
    const controller = new AbortController()
    fetchPublicSettings(controller.signal)
      .then(setSettings)
      .catch(() => {
        // Fallback на seed-контакты (D-005): сайт не ломается без API/settings.
      })
    return () => controller.abort()
  }, [])

  const phone = settings?.contact_phone ?? siteContent.phone
  const email = settings?.contact_email ?? siteContent.email
  const address = settings?.contact_address ?? siteContent.address

  return (
    <>
      <PageHero eyebrow={pageHeroContent.contacts.eyebrow} title={pageHeroContent.contacts.title} />
      <div className="container section contacts-page">
        <PageLead>{pageHeroContent.contacts.lead}</PageLead>

        <div className="contacts-page__grid">
          <section className="contacts-page__info" aria-label="Контактная информация">
            <h2>Контактная информация</h2>
            <dl className="contacts-page__list">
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
                <dt>Режим работы</dt>
                <dd>{siteContent.workHours}</dd>
              </div>
            </dl>

            {settings && settings.messengers.length > 0 && (
              <div>
                <h3>Мессенджеры</h3>
                <ul className="contacts-page__messengers">
                  {settings.messengers.map((messenger) => (
                    <li key={`${messenger.type}-${messenger.url}`}>
                      {messengerLabel(messenger.type)}: <a href={messenger.url}>{messenger.url}</a>
                    </li>
                  ))}
                </ul>
              </div>
            )}

            {settings && (
              <p className="contacts-page__warehouse">
                <strong>Склад:</strong> {settings.warehouse.address}
              </p>
            )}
          </section>

          <ContactForm />
        </div>
      </div>
    </>
  )
}