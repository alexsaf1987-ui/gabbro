import { useEffect } from 'react'
import { Outlet, useLocation } from 'react-router-dom'
import { DemoBanner } from '../shared/ui/DemoBanner'
import { Footer } from '../shared/ui/Footer'
import { Header } from '../shared/ui/Header'
import { trackPageView } from '../shared/lib/metrica'

export function Layout() {
  const location = useLocation()

  // D-048: сайт — SPA, поэтому каждый переход — отдельный просмотр страницы. `Layout`
  // оборачивает только публичные маршруты (админка в AppRoutes идёт отдельной ветвой),
  // так что админка сюда структурно не попадает.
  useEffect(() => {
    trackPageView(location.pathname + location.search)
  }, [location.pathname, location.search])

  return (
    <>
      <a className="skip-link" href="#content">
        Перейти к содержанию
      </a>
      {/* D-050: баннер только на публичных страницах (админка идёт отдельной ветвью маршрутов). */}
      <DemoBanner />
      <Header />
      <main className="site-main" id="content" tabIndex={-1}>
        <Outlet />
      </main>
      <Footer />
    </>
  )
}
