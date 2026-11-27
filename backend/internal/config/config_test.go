package config

import (
	"os"
	"strings"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://test")
	defer os.Unsetenv("DATABASE_URL")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.AppEnv != "development" {
		t.Fatalf("AppEnv=%q, ожидается development", cfg.AppEnv)
	}
	if cfg.ServerPort != "8080" {
		t.Fatalf("ServerPort=%q, ожидается 8080", cfg.ServerPort)
	}
	if cfg.LogLevel != "info" {
		t.Fatalf("LogLevel=%q, ожидается info", cfg.LogLevel)
	}
}

// TestLoadNominatimCountryCodes — фильтр стран геокодинга (TASK-265, D-032/D-050):
// не задана — прежний by; задана — значение; задана пустой — фильтр отключён.
func TestLoadNominatimCountryCodes(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://test")
	defer os.Unsetenv("DATABASE_URL")
	defer os.Unsetenv("NOMINATIM_COUNTRY_CODES")

	os.Unsetenv("NOMINATIM_COUNTRY_CODES")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.NominatimCountryCodes != "by" {
		t.Fatalf("дефолт = %q, ожидается by", cfg.NominatimCountryCodes)
	}

	os.Setenv("NOMINATIM_COUNTRY_CODES", "ru")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.NominatimCountryCodes != "ru" {
		t.Fatalf("значение = %q, ожидается ru", cfg.NominatimCountryCodes)
	}

	os.Setenv("NOMINATIM_COUNTRY_CODES", "")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.NominatimCountryCodes != "" {
		t.Fatalf("пустое значение = %q, ожидается пусто (фильтр отключён)", cfg.NominatimCountryCodes)
	}
}

func TestLoadMissingDatabaseURL(t *testing.T) {
	os.Unsetenv("DATABASE_URL")
	_, err := Load()
	if err == nil {
		t.Fatal("ожидается ошибка при отсутствии DATABASE_URL")
	}
	if !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("ошибка не содержит DATABASE_URL: %v", err)
	}
}

func TestLoadProductionRequiresSessionSecret(t *testing.T) {
	os.Setenv("APP_ENV", "production")
	os.Setenv("DATABASE_URL", "postgres://test")
	defer os.Unsetenv("APP_ENV")
	defer os.Unsetenv("DATABASE_URL")
	os.Unsetenv("SESSION_SECRET")

	_, err := Load()
	if err == nil {
		t.Fatal("ожидается ошибка при отсутствии SESSION_SECRET в production")
	}
	if !strings.Contains(err.Error(), "SESSION_SECRET") {
		t.Fatalf("ошибка не содержит SESSION_SECRET: %v", err)
	}
}
