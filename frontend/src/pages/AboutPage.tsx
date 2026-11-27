// Публичная страница «О нас» (§6.4): контент из модуля данных (§7) —
// текст меняется без правки бизнес-логики.
import { Link } from 'react-router-dom'
import { aboutContent } from '../shared/content/about'
import { SEOTexts } from '../shared/content/seo'
import { usePageMeta } from '../shared/lib/usePageMeta'
import { PageHero } from '../shared/ui/PageHero'
import { PageLead } from '../shared/ui/PageLead'

export function AboutPage() {
  usePageMeta({ title: SEOTexts.about.title, description: SEOTexts.about.description })
  return (
    <>
      <PageHero eyebrow={aboutContent.eyebrow} title={aboutContent.title} />
      <div className="container section about-page">
        <PageLead>{aboutContent.intro}</PageLead>

        {aboutContent.paragraphs.map((paragraph) => (
          <section key={paragraph.id} className="about-page__block" aria-labelledby={`about-${paragraph.id}`}>
            <h2 id={`about-${paragraph.id}`}>{paragraph.title}</h2>
            <p>{paragraph.text}</p>
          </section>
        ))}

        <section className="about-page__block" aria-labelledby="about-facts">
          <h2 id="about-facts">{aboutContent.factsTitle}</h2>
          <ul className="about-page__facts">
            {aboutContent.facts.map((fact) => (
              <li key={fact.id}>
                <strong>{fact.label}:</strong> {fact.value}
              </li>
            ))}
          </ul>
        </section>

        <p className="about-page__cta">
          <Link className="button button--primary" to="/catalog">
            Перейти в каталог
          </Link>
        </p>
      </div>
    </>
  )
}