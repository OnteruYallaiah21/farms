package config

import (
	"testing"
)

func TestLoad_RequiresJWTSettings(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_NAME", "dairy_management")
	t.Setenv("DB_USER", "dfms")
	t.Setenv("DB_SSL_MODE", "disable")
	t.Setenv("JWT_ISSUER", "")
	t.Setenv("JWT_AUDIENCE", "sri-renuka-dairy")
	t.Setenv("JWT_PUBLIC_KEY_PATH", "tmp/jwt/public.pem")
	t.Setenv("JWT_PRIVATE_KEY_PATH", "tmp/jwt/private.pem")

	if _, err := Load(); err == nil {
		t.Fatal("expected missing issuer to fail")
	}
}

func TestLoad_Success(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("APP_PORT", "8081")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_NAME", "dairy_management")
	t.Setenv("DB_USER", "dfms")
	t.Setenv("DB_SSL_MODE", "disable")
	t.Setenv("JWT_ISSUER", "sri-renuka-dairy-api")
	t.Setenv("JWT_AUDIENCE", "sri-renuka-dairy")
	t.Setenv("JWT_PUBLIC_KEY_PATH", "tmp/jwt/public.pem")
	t.Setenv("JWT_PRIVATE_KEY_PATH", "tmp/jwt/private.pem")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppPort != 8081 {
		t.Fatalf("port = %d", cfg.AppPort)
	}
	if cfg.Database.DSN() == "" {
		t.Fatal("expected dsn")
	}
}

func TestLoad_ProductionRejectsDisabledTLS(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DB_HOST", "db.internal")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "dairy_management")
	t.Setenv("DB_USER", "dairy_user")
	t.Setenv("DB_SSL_MODE", "disable")
	t.Setenv("JWT_ISSUER", "sri-renuka-dairy-api")
	t.Setenv("JWT_AUDIENCE", "sri-renuka-dairy")
	t.Setenv("JWT_PUBLIC_KEY_PATH", "tmp/jwt/public.pem")
	t.Setenv("JWT_PRIVATE_KEY_PATH", "tmp/jwt/private.pem")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://dairy.example")

	if _, err := Load(); err == nil {
		t.Fatal("expected production TLS validation to fail")
	}
}
