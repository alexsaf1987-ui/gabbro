// Публичная страница «Отзывы» (§19): список approved + форма отправки (премодерация).
import { useCallback, useEffect, useState } from 'react'
import { fetchReviews } from '../features/reviews/api'
import { ReviewForm } from '../features/reviews/components/ReviewForm'
import { ReviewsList } from '../features/reviews/components/ReviewsList'
import { describeReviewError } from '../features/reviews/lib/errors'
import { pageHeroContent } from '../shared/content/pageHero'
import { SEOTexts } from '../shared/content/seo'
import { usePageMeta } from '../shared/lib/usePageMeta'
import { PageHero } from '../shared/ui/PageHero'
import { PageLead } from '../shared/ui/PageLead'
import type { ReviewItem } from '../features/reviews/types'

export function ReviewsPage() {
  usePageMeta({ title: SEOTexts.reviews.title, description: SEOTexts.reviews.description })
  const [items, setItems] = useState<ReviewItem[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [version, setVersion] = useState(0) // перезагрузка после отправки формы

  const load = useCallback(async (signal?: AbortSignal) => {
    setLoading(true)
    setError('')
    try {
      const response = await fetchReviews({ page: 1, per_page: 50 }, signal)
      setItems(response.items)
    } catch (loadError) {
      if (!signal?.aborted) setError(describeReviewError(loadError))
    } finally {
      if (!signal?.aborted) setLoading(false)
    }
  }, [])

  useEffect(() => {
    const controller = new AbortController()
    void load(controller.signal)
    return () => controller.abort()
  }, [load, version])

  return (
    <>
      <PageHero eyebrow={pageHeroContent.reviews.eyebrow} title={pageHeroContent.reviews.title} />
      <div className="container reviews-page">
        <PageLead>{pageHeroContent.reviews.lead}</PageLead>

        <ReviewsList items={items} loading={loading} error={error} onRetry={() => setVersion((v) => v + 1)} />

        <ReviewForm onSubmitted={() => setVersion((v) => v + 1)} />
      </div>
    </>
  )
}