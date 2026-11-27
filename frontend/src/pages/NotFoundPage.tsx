// Страница 404 (ТЗ §6.8): полный контент + действия (§9 — человекочитаемые URL).
import { Link } from 'react-router-dom'
import { SEOTexts } from '../shared/content/seo'
import { usePageMeta } from '../shared/lib/usePageMeta'

export function NotFoundPage() {
  usePageMeta({ title: SEOTexts.notFound.title, description: SEOTexts.notFound.description })

  return (
    <section className="container section section--center error-page">
      <p className="error-page__code" aria-hidden="true">
        404
      </p>
      <h1>Страница не найдена</h1>
      <p className="lead">Запрошенный адрес не существует или был перемещён.</p>
      <p className="error-page__hint">
        Проверьте адрес или перейдите в каталог — возможно, нужная страница находится там.
      </p>
      <div className="error-page__actions">
        <Link className="button button--primary" to="/">
          На главную
        </Link>
        <Link className="button button--secondary" to="/catalog">
          В каталог
        </Link>
      </div>
    </section>
  )
}