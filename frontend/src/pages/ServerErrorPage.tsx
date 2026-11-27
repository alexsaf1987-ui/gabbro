// Страница 500 (ТЗ §6.9): показывается по маршруту /error и через ErrorBoundary
// при необработанной ошибке рендера — пользователь не видит белый экран.
import { Link } from 'react-router-dom'
import { SEOTexts } from '../shared/content/seo'
import { usePageMeta } from '../shared/lib/usePageMeta'

export function ServerErrorPage() {
  usePageMeta({ title: SEOTexts.serverError.title, description: SEOTexts.serverError.description })

  return (
    <section className="container section section--center error-page">
      <p className="error-page__code" aria-hidden="true">
        500
      </p>
      <h1>Что-то пошло не так</h1>
      <p className="lead">На сайте произошла внутренняя ошибка. Мы уже знаем о ней и работаем над исправлением.</p>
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