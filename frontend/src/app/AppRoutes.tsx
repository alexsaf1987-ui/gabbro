import { Outlet, Route, Routes } from 'react-router-dom'
import { Layout } from './Layout'
import { CartPage } from '../pages/CartPage'
import { CatalogPage } from '../pages/CatalogPage'
import { CheckoutPage } from '../pages/CheckoutPage'
import { DeliveryPage } from '../pages/DeliveryPage'
import { HomePage } from '../pages/HomePage'
import { AboutPage } from '../pages/AboutPage'
import { ContactsPage } from '../pages/ContactsPage'
import { NotFoundPage } from '../pages/NotFoundPage'
import { AdminDashboardPage } from '../pages/admin/AdminDashboardPage'
import { AdminContactsPage } from '../pages/admin/AdminContactsPage'
import { AdminLoginPage } from '../pages/admin/AdminLoginPage'
import { AdminOrderDetailPage } from '../pages/admin/AdminOrderDetailPage'
import { AdminOrdersPage } from '../pages/admin/AdminOrdersPage'
import { AdminProductEditPage } from '../pages/admin/AdminProductEditPage'
import { AdminProductsPage } from '../pages/admin/AdminProductsPage'
import { AdminReviewsPage } from '../pages/admin/AdminReviewsPage'
import { AdminSettingsPage } from '../pages/admin/AdminSettingsPage'
import { ServerErrorPage } from '../pages/ServerErrorPage'
import { AdminTariffsPage } from '../pages/admin/AdminTariffsPage'
import { AdminLayout } from '../features/admin/components/AdminLayout'
import { AdminGuard, AdminSessionProvider } from '../features/admin/session'
import { ReviewsPage } from '../pages/ReviewsPage'

/** /admin/* — админка под cookie-сессией (провайдер общий для login и защищённых страниц). */
function AdminRoot() {
  return (
    <AdminSessionProvider>
      <Outlet />
    </AdminSessionProvider>
  )
}

export function AppRoutes() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<HomePage />} />
        <Route path="catalog" element={<CatalogPage />} />
        <Route path="cart" element={<CartPage />} />
        <Route path="delivery" element={<DeliveryPage />} />
        <Route path="checkout" element={<CheckoutPage />} />
        <Route path="reviews" element={<ReviewsPage />} />
        <Route path="about" element={<AboutPage />} />
        <Route path="contacts" element={<ContactsPage />} />
        <Route path="error" element={<ServerErrorPage />} />
        <Route path="*" element={<NotFoundPage />} />
      </Route>

      <Route path="/admin" element={<AdminRoot />}>
        <Route path="login" element={<AdminLoginPage />} />
        <Route
          element={
            <AdminGuard>
              <AdminLayout />
            </AdminGuard>
          }
        >
          <Route index element={<AdminDashboardPage />} />
          <Route path="products" element={<AdminProductsPage />} />
          <Route path="products/new" element={<AdminProductEditPage />} />
          <Route path="products/:id" element={<AdminProductEditPage />} />
          <Route path="orders" element={<AdminOrdersPage />} />
          <Route path="orders/:id" element={<AdminOrderDetailPage />} />
          <Route path="reviews" element={<AdminReviewsPage />} />
          <Route path="tariffs" element={<AdminTariffsPage />} />
          <Route path="settings" element={<AdminSettingsPage />} />
          <Route path="contacts" element={<AdminContactsPage />} />
        </Route>
      </Route>
    </Routes>
  )
}