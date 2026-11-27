// Package httpapi — HTTP-слой: маршруты, middleware, DTO (docs/API.md).
package httpapi

import (
	"net/http"
	"time"

	"gabbro/backend/internal/config"
	"gabbro/backend/internal/usecase"
)

// Dependencies — зависимости HTTP-слоя.
type Dependencies struct {
	ProductUC        *usecase.ProductUsecase
	DeliveryUC       *usecase.DeliveryUsecase
	GeocodeUC        *usecase.GeocodeUsecase
	OrderUC          *usecase.OrderUsecase
	ReviewUC         *usecase.ReviewUsecase
	ContactUC        *usecase.ContactUsecase
	AdminAuthUC      *usecase.AdminAuthUsecase
	AdminProductUC   *usecase.AdminProductUsecase
	AdminDashboardUC *usecase.AdminDashboardUsecase
	AdminOrderUC     *usecase.AdminOrderUsecase
	AdminTariffUC    *usecase.AdminTariffUsecase
	AdminSettingsUC  *usecase.AdminSettingsUsecase
	AdminReviewUC    *usecase.AdminReviewUsecase
}

// NewRouter собирает маршруты API и (в prod) отдаёт статику frontend.
func NewRouter(cfg config.Config, deps Dependencies) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("GET /api/products", handleListProducts(deps.ProductUC))
	mux.HandleFunc("GET /api/products/{id}", handleGetProduct(deps.ProductUC))
	if deps.DeliveryUC != nil {
		mux.Handle("POST /api/delivery/quote",
			rateLimit(newRateLimiter(quoteRateLimitPerHour, time.Hour), handleDeliveryQuote(deps.DeliveryUC)))
	}
	if deps.GeocodeUC != nil {
		mux.Handle("GET /api/delivery/geocode",
			rateLimit(newRateLimiter(geocodeRateLimitPerHour, time.Hour), handleGeocode(deps.GeocodeUC)))
		mux.Handle("GET /api/delivery/reverse",
			rateLimit(newRateLimiter(geocodeRateLimitPerHour, time.Hour), handleReverse(deps.GeocodeUC)))
	}
	if deps.OrderUC != nil {
		mux.Handle("POST /api/orders",
			rateLimit(newRateLimiter(orderRateLimitPerHour, time.Hour), handleCreateOrder(deps.OrderUC)))
	}
	if deps.ReviewUC != nil {
		mux.HandleFunc("GET /api/reviews", handleListReviews(deps.ReviewUC))
		mux.Handle("POST /api/reviews",
			rateLimit(newRateLimiter(reviewRateLimitPerHour, time.Hour), handleCreateReview(deps.ReviewUC)))
	}
	if deps.ContactUC != nil {
		mux.Handle("POST /api/contact",
			rateLimit(newRateLimiter(contactRateLimitPerHour, time.Hour), handleCreateContact(deps.ContactUC)))
	}
	if deps.AdminSettingsUC != nil {
		mux.HandleFunc("GET /api/settings/public", handlePublicSettings(deps.AdminSettingsUC))
	}
	registerAdminRoutes(mux, cfg, deps)

	if cfg.UploadsDir != "" {
		mux.Handle("/uploads/", uploadsHandler(cfg.UploadsDir))
	}

	mux.HandleFunc("/api/", handleAPI404)

	if cfg.StaticDir != "" {
		mux.Handle("/", SPAHandler(cfg.StaticDir))
	}

	var handler http.Handler = mux
	handler = Recover(handler)
	handler = RequestLogger(handler)
	handler = SecurityHeaders(handler)
	handler = RequestID(handler)
	if cfg.AppEnv == "development" {
		handler = CORS(handler)
	}
	return handler
}

func handleAPI404(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "NOT_FOUND", "Ресурс не найден", nil)
}
