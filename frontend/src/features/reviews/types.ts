// Типы отзывов (docs/API.md §5.6–5.7). Оценка — целое 1…5; статусов на публике нет — только approved.

export interface ReviewPhoto {
  id: number
  url: string
}

export interface ReviewItem {
  id: number
  name: string
  rating: number
  text: string
  photos: ReviewPhoto[]
  created_at: string
}

export interface PublicReviewsResponse {
  items: ReviewItem[]
  total: number
  page: number
  per_page: number
}

/** Поля формы отзыва (API.md §5.7); фотографии передаются отдельно. */
export interface ReviewSubmit {
  name: string
  phone: string
  rating: number
  text: string
}

/** Ответ 201 POST /api/reviews: отзыв ушёл на премодерацию. */
export interface ReviewCreated {
  id: number
  status: 'pending'
}