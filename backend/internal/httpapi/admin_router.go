package httpapi

import (
	"net/http"

	"gabbro/backend/internal/config"
)

// registerAdminRoutes собирает /api/admin/* (§6): login — rate limit + same-origin,
// остальные маршруты — за серверной сессией (adminAuth) и CSRF-проверкой (requireSameOrigin).
func registerAdminRoutes(mux *http.ServeMux, cfg config.Config, deps Dependencies) {
	if deps.AdminAuthUC == nil {
		return
	}
	allowLocalhost := cfg.AppEnv != "production"

	adminMux := http.NewServeMux()

	adminMux.Handle("POST /api/admin/login", rateLimit(
		newRateLimiter(adminLoginRateLimitPer15Min, adminLoginWindow),
		requireSameOrigin(allowLocalhost, http.HandlerFunc(handleAdminLogin(deps.AdminAuthUC))),
	))

	protect := func(handler http.HandlerFunc) http.Handler {
		return requireSameOrigin(allowLocalhost, adminAuth(deps.AdminAuthUC, handler))
	}
	adminMux.Handle("POST /api/admin/logout", protect(handleAdminLogout(deps.AdminAuthUC)))
	adminMux.Handle("GET /api/admin/me", protect(handleAdminMe))

	if deps.AdminDashboardUC != nil {
		adminMux.Handle("GET /api/admin/dashboard", protect(handleAdminDashboard(deps.AdminDashboardUC)))
	}
	if deps.AdminProductUC != nil {
		adminMux.Handle("GET /api/admin/products", protect(handleAdminProductsList(deps.AdminProductUC)))
		adminMux.Handle("POST /api/admin/products", protect(handleAdminProductCreate(deps.AdminProductUC)))
		adminMux.Handle("GET /api/admin/products/{id}", protect(handleAdminProductGet(deps.AdminProductUC)))
		adminMux.Handle("PATCH /api/admin/products/{id}", protect(handleAdminProductPatch(deps.AdminProductUC)))
		adminMux.Handle("DELETE /api/admin/products/{id}", protect(handleAdminProductDelete(deps.AdminProductUC)))
		adminMux.Handle("POST /api/admin/products/{id}/images", protect(handleAdminProductImageUpload(deps.AdminProductUC)))
		adminMux.Handle("DELETE /api/admin/products/{id}/images/{imageId}", protect(handleAdminProductImageDelete(deps.AdminProductUC)))
	}
	if deps.AdminOrderUC != nil {
		adminMux.Handle("GET /api/admin/orders", protect(handleAdminOrdersList(deps.AdminOrderUC)))
		adminMux.Handle("GET /api/admin/orders/{id}", protect(handleAdminOrderGet(deps.AdminOrderUC)))
		adminMux.Handle("PATCH /api/admin/orders/{id}/status", protect(handleAdminOrderStatus(deps.AdminOrderUC)))
		adminMux.Handle("POST /api/admin/orders/{id}/restore", protect(handleAdminOrderRestore(deps.AdminOrderUC)))
	}
	if deps.AdminTariffUC != nil {
		adminMux.Handle("GET /api/admin/delivery-tariffs", protect(handleAdminTariffsList(deps.AdminTariffUC)))
		adminMux.Handle("POST /api/admin/delivery-tariffs", protect(handleAdminTariffCreate(deps.AdminTariffUC)))
		adminMux.Handle("PATCH /api/admin/delivery-tariffs/{id}", protect(handleAdminTariffUpdate(deps.AdminTariffUC)))
		adminMux.Handle("DELETE /api/admin/delivery-tariffs/{id}", protect(handleAdminTariffDelete(deps.AdminTariffUC)))
	}
	if deps.AdminSettingsUC != nil {
		adminMux.Handle("GET /api/admin/settings", protect(handleAdminSettingsGet(deps.AdminSettingsUC)))
		adminMux.Handle("PATCH /api/admin/settings", protect(handleAdminSettingsPatch(deps.AdminSettingsUC)))
	}
	if deps.ContactUC != nil {
		adminMux.Handle("GET /api/admin/contact-messages", protect(handleListContactMessages(deps.ContactUC)))
	}
	if deps.AdminReviewUC != nil {
		adminMux.Handle("GET /api/admin/reviews", protect(handleAdminReviewsList(deps.AdminReviewUC)))
		adminMux.Handle("PATCH /api/admin/reviews/{id}", protect(handleAdminReviewModerate(deps.AdminReviewUC)))
		adminMux.Handle("DELETE /api/admin/reviews/{id}", protect(handleAdminReviewDelete(deps.AdminReviewUC)))
	}

	adminMux.Handle("/api/admin/", protect(handleAPI404))

	mux.Handle("/api/admin/", adminMux)
}
