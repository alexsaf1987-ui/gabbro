// Публичный API отзывов (docs/API.md §5.6–5.7): список approved + отправка на премодерацию.
// Форма — multipart (photos[]), единый парсер ошибок §26.

import { apiGet, apiUploadFiles } from '../../shared/api/client'
import type { PublicReviewsResponse, ReviewCreated, ReviewSubmit } from './types'

const PHOTO_FIELD = 'photos[]'

export interface ReviewsListParams {
  page?: number
  per_page?: number
}

export function fetchReviews(params: ReviewsListParams = {}, signal?: AbortSignal): Promise<PublicReviewsResponse> {
  const search = new URLSearchParams()
  if (params.page !== undefined) search.set('page', String(params.page))
  if (params.per_page !== undefined) search.set('per_page', String(params.per_page))
  const query = search.toString()
  return apiGet<PublicReviewsResponse>(`/api/reviews${query === '' ? '' : `?${query}`}`, signal)
}

/** POST /api/reviews: multipart (name, phone, rating, text + photos[]). */
export function submitReview(input: ReviewSubmit, photos: File[], signal?: AbortSignal): Promise<ReviewCreated> {
  return apiUploadFiles<ReviewCreated>(
    '/api/reviews',
    PHOTO_FIELD,
    photos,
    {
      name: input.name,
      phone: input.phone,
      rating: String(input.rating),
      text: input.text,
    },
    signal,
  )
}