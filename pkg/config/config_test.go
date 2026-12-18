package config

import "testing"

func TestLoadConfigLaravelEnvFallback(t *testing.T) {
	t.Setenv("DB_DRIVER", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_NAME", "")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("ATTENDANCE_SECRET_KEY", "")

	t.Setenv("DB_CONNECTION", "pgsql")
	t.Setenv("DB_USERNAME", "probus")
	t.Setenv("DB_DATABASE", "absensi_dev")
	t.Setenv("APP_KEY", "base64:testkey123456789012345678901234567890123456")

	// When DB_CONNECTION=pgsql is set without DB_DRIVER, normalize or check LoadConfig
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Databases["default"].User != "probus" {
		t.Fatalf("expected user 'probus', got %q", cfg.Databases["default"].User)
	}
	if cfg.Databases["default"].DBName != "absensi_dev" {
		t.Fatalf("expected dbname 'absensi_dev', got %q", cfg.Databases["default"].DBName)
	}
	if cfg.JWTSecret != "base64:testkey123456789012345678901234567890123456" {
		t.Fatalf("expected JWTSecret fallback to APP_KEY, got %q", cfg.JWTSecret)
	}
}
