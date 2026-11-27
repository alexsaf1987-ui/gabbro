// usePageMeta — SEO-базис публичных страниц (§28): уникальный title, meta description,
// canonical, OpenGraph. Задаётся на клиенте при монтировании страницы (SPA без SSR, D-019)
// и аккуратно восстанавливается при размонтировании/повторном монтировании.
import { useEffect } from 'react'
import { robotsContent } from '../content/market'

export interface PageMeta {
  title: string
  description: string
  /** Канонический путь от корня (например, '/catalog'); default — текущий pathname. */
  path?: string
  ogType?: 'website' | 'article'
  /** schema.org JSON-LD (§28): один блок на страницу, живёт вместе с ней. */
  jsonLd?: Record<string, unknown>
}

const JSON_LD_ATTR = 'data-page-meta'

function upsertMeta(attr: 'name' | 'property', key: string, content: string): void {
  let element = document.head.querySelector<HTMLMetaElement>(`meta[${attr}="${key}"]`)
  if (!element) {
    element = document.createElement('meta')
    element.setAttribute(attr, key)
    document.head.appendChild(element)
  }
  element.setAttribute('content', content)
}

function removeMeta(attr: 'name' | 'property', key: string): void {
  document.head.querySelectorAll<HTMLMetaElement>(`meta[${attr}="${key}"]`).forEach((element) => element.remove())
}

const SITE_ORIGIN = (typeof window !== 'undefined' && window.location.origin) || 'http://localhost:5173'

/** Устанавливает title + description + canonical + OG на время жизни страницы. */
export function usePageMeta(meta: PageMeta): void {
  useEffect(() => {
    const previousTitle = document.title
    const canonicalPath = meta.path ?? window.location.pathname

    document.title = meta.title
    upsertMeta('name', 'description', meta.description)
    // Демо-профиль «Москва» (D-050): публичные страницы закрыты от индексации (noindex).
    upsertMeta('name', 'robots', robotsContent())
    upsertMeta('property', 'og:title', meta.title)
    upsertMeta('property', 'og:description', meta.description)
    upsertMeta('property', 'og:type', meta.ogType ?? 'website')
    upsertMeta('property', 'og:url', `${SITE_ORIGIN}${canonicalPath}`)
    upsertMeta('property', 'og:locale', 'ru_RU')
    upsertMeta('name', 'twitter:card', 'summary')

    // canonical — единственный (дубликаты недопустимы §28).
    const canonical = document.head.querySelector<HTMLLinkElement>('link[rel="canonical"]')
    if (canonical) canonical.setAttribute('href', `${SITE_ORIGIN}${canonicalPath}`)

    // JSON-LD schema.org (§28): только если задан; старый блок удаляется, чтобы не дублировать.
    let script: HTMLScriptElement | null = null
    if (meta.jsonLd) {
      document.head.querySelectorAll(`script[${JSON_LD_ATTR}]`).forEach((element) => element.remove())
      script = document.createElement('script')
      script.type = 'application/ld+json'
      script.setAttribute(JSON_LD_ATTR, '')
      script.textContent = JSON.stringify(meta.jsonLd)
      document.head.appendChild(script)
    }

    return () => {
      document.title = previousTitle
      removeMeta('name', 'description')
      removeMeta('name', 'robots')
      removeMeta('property', 'og:title')
      removeMeta('property', 'og:description')
      removeMeta('property', 'og:type')
      removeMeta('property', 'og:url')
      removeMeta('property', 'og:locale')
      removeMeta('name', 'twitter:card')
      script?.remove()
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [meta.title, meta.description, meta.path, meta.ogType, meta.jsonLd])
}