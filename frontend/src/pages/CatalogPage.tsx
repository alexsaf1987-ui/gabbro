import { useEffect, useState } from 'react'
import { ApiError } from '../shared/api/client'
import { ProductGrid } from '../features/catalog/components/ProductGrid'
import { fetchProducts } from '../features/catalog/api'
import { pageHeroContent } from '../shared/content/pageHero'
import { SEOTexts } from '../shared/content/seo'
import { usePageMeta } from '../shared/lib/usePageMeta'
import { PageHero } from '../shared/ui/PageHero'
import { PageLead } from '../shared/ui/PageLead'
import type { Product } from '../shared/api/types'

type CatalogStatus = 'loading' | 'error' | 'ready'

export function CatalogPage() {
  usePageMeta({ title: SEOTexts.catalog.title, description: SEOTexts.catalog.description })
  const [status, setStatus] = useState<CatalogStatus>('loading')
  const [products, setProducts] = useState<Product[]>([])
  const [errorMessage, setErrorMessage] = useState('')

  useEffect(() => {
    const controller = new AbortController()

    fetchProducts(controller.signal)
      .then((items) => {
        setProducts(items)
        setStatus('ready')
      })
      .catch((error: unknown) => {
        if (error instanceof DOMException && error.name === 'AbortError') return
        setErrorMessage(error instanceof ApiError ? error.message : 'Не удалось получить каталог')
        setStatus('error')
      })

    return () => controller.abort()
  }, [])

  return (
    <>
      <PageHero eyebrow={pageHeroContent.catalog.eyebrow} title={pageHeroContent.catalog.title} />
      <section className="container catalog">
        <PageLead>{pageHeroContent.catalog.lead}</PageLead>

        {status === 'loading' && (
          <p className="catalog__status" role="status">
            Загрузка каталога…
          </p>
        )}

        {status === 'error' && (
          <div className="catalog__error" role="alert">
            <p>{errorMessage}</p>
            <button type="button" className="button" onClick={() => window.location.reload()}>
              Повторить
            </button>
          </div>
        )}

        {status === 'ready' && products.length === 0 && (
          <p className="catalog__status">Товары пока не добавлены.</p>
        )}

        {status === 'ready' && products.length > 0 && <ProductGrid items={products} />}
      </section>
    </>
  )
}