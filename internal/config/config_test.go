package config

import (
	"testing"
	"time"

	"github.com/spf13/viper"
)

func TestLoad_WithDefaults(t *testing.T) {
	viper.Reset()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.App.Environment != "development" {
		t.Errorf("expected environment 'development', got %s", cfg.App.Environment)
	}

	if cfg.App.Port != "8080" {
		t.Errorf("expected port 8080, got %s", cfg.App.Port)
	}

	if cfg.JWT.Expiry != 24*time.Hour {
		t.Errorf("expected JWT expiry 24h, got %v", cfg.JWT.Expiry)
	}

	if cfg.Database.Host != "localhost" {
		t.Errorf("expected db host localhost, got %s", cfg.Database.Host)
	}
}

func TestLoad_WithEnvOverrides(t *testing.T) {
	viper.Reset()

	t.Setenv("APP_ENV", "staging")
	t.Setenv("PORT", "9000")
	t.Setenv("JWT_SECRET", "super-secret")
	t.Setenv("DB_HOST", "db.example.com")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.App.Environment != "staging" {
		t.Errorf("expected staging, got %s", cfg.App.Environment)
	}

	if cfg.App.Port != "9000" {
		t.Errorf("expected port 9000, got %s", cfg.App.Port)
	}

	if cfg.JWT.SecretKey != "super-secret" {
		t.Errorf("expected JWT secret override")
	}

	if cfg.Database.Host != "db.example.com" {
		t.Errorf("expected db host override")
	}
}

func TestConfig_Validate_ProductionMissingSecrets(t *testing.T) {
	cfg := &Config{
		App: AppConfig{
			Environment: "production",
		},
		JWT: JWTConfig{
			SecretKey: "",
		},
		Database: DatabaseConfig{
			Password: "",
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
}

func TestConfig_Validate_ProductionSuccess(t *testing.T) {
	cfg := &Config{
		App: AppConfig{
			Environment: "production",
		},
		JWT: JWTConfig{
			SecretKey: "secure-key",
		},
		Database: DatabaseConfig{
			Password: "db-password",
		},
	}

	err := cfg.Validate()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestLoad_DurationParsing(t *testing.T) {
	viper.Reset()

	t.Setenv("READ_TIMEOUT", "20s")
	t.Setenv("WRITE_TIMEOUT", "45s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.Server.ReadTimeout != 20*time.Second {
		t.Errorf("expected read timeout 20s, got %v", cfg.Server.ReadTimeout)
	}

	if cfg.Server.WriteTimeout != 45*time.Second {
		t.Errorf("expected write timeout 45s, got %v", cfg.Server.WriteTimeout)
	}
}

func TestLoad_RateLimitDefaults(t *testing.T) {
	viper.Reset()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.RateLimit.RequestsPerSecond != 100 {
		t.Errorf("expected RPS 100, got %d", cfg.RateLimit.RequestsPerSecond)
	}

	if cfg.RateLimit.Burst != 50 {
		t.Errorf("expected burst 50, got %d", cfg.RateLimit.Burst)
	}
}
