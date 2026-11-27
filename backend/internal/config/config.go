// Package config загружает конфигурацию сервиса из переменных окружения (§35).
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config — конфигурация backend. Секреты приходят только из env (§27).
type Config struct {
	AppEnv      string
	ServerPort  string
	DatabaseURL string
	StaticDir   string

	UploadsDir string

	SessionSecret string
	LogLevel      string

	OSRMURL      string
	NominatimURL string

	// Таймауты/идентификация внешних сервисов (§15, D-006).
	OSRMTimeoutSec      int
	NominatimTimeoutSec int
	NominatimUserAgent  string
	// NominatimCountryCodes — фильтр стран поиска (D-032, TASK-265): дефолт by (Беларусь),
	// демо-профиль «Москва» задаёт ru; пусто — без фильтра.
	NominatimCountryCodes string

	WarehouseLat float64
	WarehouseLon float64

	SMTPHost     string
	SMTPPort     string
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string
}

// Load читает env с безопасными значениями по умолчанию и валидирует обязательные поля.
func Load() (Config, error) {
	// NOMINATIM_COUNTRY_CODES: не задана — прежний фильтр by (D-032); задана пустой —
	// фильтр отключён (os.LookupEnv отличает «не задана» от «пустая», TASK-265).
	nominatimCountryCodes := "by"
	if value, ok := os.LookupEnv("NOMINATIM_COUNTRY_CODES"); ok {
		nominatimCountryCodes = value
	}

	cfg := Config{
		AppEnv:        getenv("APP_ENV", "development"),
		ServerPort:    getenv("SERVER_PORT", "8080"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		StaticDir:     os.Getenv("STATIC_DIR"),
		UploadsDir:    getenv("UPLOADS_DIR", "./uploads"),
		SessionSecret: os.Getenv("SESSION_SECRET"),
		LogLevel:      getenv("LOG_LEVEL", "info"),
		OSRMURL:       getenv("OSRM_URL", "https://router.project-osrm.org"),
		NominatimURL:  getenv("NOMINATIM_URL", "https://nominatim.openstreetmap.org"),

		OSRMTimeoutSec:        getenvInt("OSRM_TIMEOUT_SEC", 5),
		NominatimTimeoutSec:   getenvInt("NOMINATIM_TIMEOUT_SEC", 5),
		NominatimUserAgent:    getenv("NOMINATIM_USER_AGENT", "gabbro-delivery/1.0 (+https://example.by)"),
		NominatimCountryCodes: nominatimCountryCodes,
		SMTPHost:              os.Getenv("SMTP_HOST"),
		SMTPPort:              getenv("SMTP_PORT", "587"),
		SMTPUser:              os.Getenv("SMTP_USER"),
		SMTPPassword:          os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:              os.Getenv("SMTP_FROM"),
	}

	lat, err := getenvFloat("WAREHOUSE_LAT", 54.2279)
	if err != nil {
		return Config{}, err
	}
	lon, err := getenvFloat("WAREHOUSE_LON", 28.5050)
	if err != nil {
		return Config{}, err
	}
	cfg.WarehouseLat, cfg.WarehouseLon = lat, lon

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("переменная DATABASE_URL обязательна")
	}
	if cfg.AppEnv == "production" && cfg.SessionSecret == "" {
		return Config{}, fmt.Errorf("переменная SESSION_SECRET обязательна в production")
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvFloat(key string, fallback float64) (float64, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0, fmt.Errorf("переменная %s: %w", key, err)
	}
	return f, nil
}

func getenvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}
