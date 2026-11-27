export interface PaginationProps {
  page: number
  perPage: number
  total: number
  onPage: (page: number) => void
}

/** Простая пагинация admin-списков (API.md §1). */
export function Pagination({ page, perPage, total, onPage }: PaginationProps) {
  const pages = Math.max(1, Math.ceil(total / perPage))
  if (pages <= 1) return null

  return (
    <nav className="admin-pagination" aria-label="Постраничная навигация">
      <button type="button" className="button" disabled={page <= 1} onClick={() => onPage(page - 1)}>
        ← Назад
      </button>
      <span className="admin-pagination__info">
        Страница {page} из {pages} (всего: {total})
      </span>
      <button type="button" className="button" disabled={page >= pages} onClick={() => onPage(page + 1)}>
        Вперёд →
      </button>
    </nav>
  )
}