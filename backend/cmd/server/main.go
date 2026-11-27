// Command server — HTTP-сервер Gabbro: API + статика frontend (D-002).
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gabbro/backend/internal/config"
	"gabbro/backend/internal/domain"
	"gabbro/backend/internal/httpapi"
	"gabbro/backend/internal/platform/filestore"
	"gabbro/backend/internal/platform/mailer"
	"gabbro/backend/internal/platform/nominatim"
	"gabbro/backend/internal/platform/osrm"
	"gabbro/backend/internal/postgres"
	"gabbro/backend/internal/usecase"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("некорректная конфигурация", "error", err)
		os.Exit(1)
	}
	setupLogger(cfg)

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("подключение к PostgreSQL", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		slog.Error("ping PostgreSQL", "error", err)
		os.Exit(1)
	}

	adminSettingsUC := usecase.NewAdminSettingsUsecase(postgres.NewSettingsRepository(pool))

	productRepo := postgres.NewProductRepository(pool)
	productUC := usecase.NewProductUsecase(productRepo, adminSettingsUC) // цена с НДС от ставки (D-039)

	cartUC := usecase.NewCartUsecase(productRepo, adminSettingsUC) // позиции по цене с НДС (D-039)
	tariffRepo := postgres.NewDeliveryTariffRepository(pool)
	osrmClient := osrm.New(cfg.OSRMURL, time.Duration(cfg.OSRMTimeoutSec)*time.Second)
	deliveryUC := usecase.NewDeliveryUsecase(
		cartUC,
		tariffRepo,
		osrmClient,
		domain.Coordinates{Lat: cfg.WarehouseLat, Lon: cfg.WarehouseLon},
	).WithWarehouseSettings(adminSettingsUC) // точка А — настройки §5.9, env — fallback (D-052)

	nominatimClient := nominatim.New(cfg.NominatimURL, cfg.NominatimUserAgent, time.Duration(cfg.NominatimTimeoutSec)*time.Second).
		WithViewbox(cfg.WarehouseLat, cfg.WarehouseLon). // координаты склада (настройки §5.9, D-033)
		WithCountryCodes(cfg.NominatimCountryCodes)      // by — дефолт, ru — демо (D-032, TASK-265)
	geocodeUC := usecase.NewGeocodeUsecase(nominatimClient)

	orderRepo := postgres.NewOrderRepository(pool)
	// Самовывоз (D-030): адрес/координаты склада берутся из настроек §5.9.
	orderUC := usecase.NewOrderUsecase(deliveryUC, orderRepo, mailer.New(cfg)).WithWarehouseSettings(adminSettingsUC)

	fileStore := filestore.New(cfg.UploadsDir)

	reviewRepo := postgres.NewReviewRepository(pool)
	reviewUC := usecase.NewReviewUsecase(reviewRepo, fileStore)
	adminReviewUC := usecase.NewAdminReviewUsecase(reviewRepo, fileStore)

	adminRepo := postgres.NewAdminRepository(pool)
	adminAuthUC := usecase.NewAdminAuthUsecase(adminRepo)

	adminProductRepo := postgres.NewAdminProductRepository(pool)
	adminProductUC := usecase.NewAdminProductUsecase(adminProductRepo, productRepo, fileStore, adminSettingsUC)

	adminDashboardUC := usecase.NewAdminDashboardUsecase(postgres.NewDashboardRepository(pool))

	adminOrderUC := usecase.NewAdminOrderUsecase(postgres.NewAdminOrderRepository(pool), orderRepo)

	adminTariffUC := usecase.NewAdminTariffUsecase(postgres.NewAdminDeliveryTariffRepository(pool))

	contactUC := usecase.NewContactUsecase(postgres.NewContactRepository(pool))

	srv := &http.Server{
		Addr: ":" + cfg.ServerPort,
		Handler: httpapi.NewRouter(cfg, httpapi.Dependencies{
			ProductUC: productUC, DeliveryUC: deliveryUC, GeocodeUC: geocodeUC, OrderUC: orderUC,
			ReviewUC: reviewUC, AdminAuthUC: adminAuthUC, AdminProductUC: adminProductUC,
			AdminDashboardUC: adminDashboardUC, AdminOrderUC: adminOrderUC, AdminTariffUC: adminTariffUC,
			AdminSettingsUC: adminSettingsUC, AdminReviewUC: adminReviewUC, ContactUC: contactUC,
		}),
		// Таймауты http.Server (TASK-122, anti-slowloris):
		// - ReadHeaderTimeout 5s: заголовки обязаны прийти быстро (было и до TASK-122);
		// - ReadTimeout 15s: тело запроса — загрузка до 5 MiB (§32) на медленном канале;
		// - WriteTimeout 15s: ответы с внешними вызовами OSRM/Nominatim до 5s (D-006) +
		//   обработка → 15s с запасом (должно быть > 10s, чтобы не резать delivery/quote);
		// - IdleTimeout 60s: простаивающий keep-alive не живёт вечно (slowloris-вектор).
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		slog.Info("сервер запущен", "port", cfg.ServerPort, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("ошибка прослушивания", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("ошибка остановки сервера", "error", err)
	}
}

func setupLogger(cfg config.Config) {
	level := slog.LevelInfo
	switch cfg.LogLevel {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	var handler slog.Handler
	if cfg.AppEnv == "production" {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	}
	slog.SetDefault(slog.New(handler))
}
