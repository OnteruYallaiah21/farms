package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppName            string
	AppEnv             string
	AppPort            int
	LogLevel           string
	Timezone           string
	Database           DatabaseConfig
	JWTIssuer          string
	JWTAudience        string
	JWTPublicKeyPath   string
	JWTPrivateKeyPath  string
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration
	CORSAllowedOrigins []string
	MaxJSONBodyBytes   int64
	MaxUploadSizeMB    int
	StorageProvider    string
	StorageLocalPath   string
	S3Endpoint         string
	S3Bucket           string
	S3AccessKeyID      string
	S3SecretAccessKey  string
	S3Region           string
	ReadTimeout        time.Duration
	WriteTimeout       time.Duration
	IdleTimeout        time.Duration
	ShutdownTimeout    time.Duration
	RequestTimeout     time.Duration
	LoginRateLimit     int
	LoginRateWindow    time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		AppName:            envOr("APP_NAME", "sri-renuka-dairy-api"),
		AppEnv:             strings.ToLower(envOr("APP_ENV", "development")),
		LogLevel:           strings.ToLower(envOr("LOG_LEVEL", "info")),
		Timezone:           envOr("APP_TIMEZONE", "Asia/Kolkata"),
		JWTIssuer:          strings.TrimSpace(os.Getenv("JWT_ISSUER")),
		JWTAudience:        strings.TrimSpace(os.Getenv("JWT_AUDIENCE")),
		JWTPublicKeyPath:   strings.TrimSpace(os.Getenv("JWT_PUBLIC_KEY_PATH")),
		JWTPrivateKeyPath:  strings.TrimSpace(os.Getenv("JWT_PRIVATE_KEY_PATH")),
		StorageProvider:    envOr("STORAGE_PROVIDER", "local"),
		StorageLocalPath:   envOr("STORAGE_LOCAL_PATH", "tmp/uploads"),
		S3Endpoint:         strings.TrimSpace(os.Getenv("S3_ENDPOINT")),
		S3Bucket:           strings.TrimSpace(os.Getenv("S3_BUCKET")),
		S3AccessKeyID:      strings.TrimSpace(os.Getenv("S3_ACCESS_KEY_ID")),
		S3SecretAccessKey:  strings.TrimSpace(os.Getenv("S3_SECRET_ACCESS_KEY")),
		S3Region:           envOr("S3_REGION", "us-east-1"),
		CORSAllowedOrigins: splitCSV(envOr("CORS_ALLOWED_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000,http://localhost:5173")),
		MaxJSONBodyBytes:   1 << 20,
		AccessTokenTTL:     15 * time.Minute,
		RefreshTokenTTL:    7 * 24 * time.Hour,
		IdleTimeout:        60 * time.Second,
		RequestTimeout:     15 * time.Second,
		LoginRateLimit:     defaultLoginRateLimit(envOr("APP_ENV", "development")),
		LoginRateWindow:    defaultLoginRateWindow(envOr("APP_ENV", "development")),
	}

	var err error
	if cfg.AppPort, err = intEnv("APP_PORT", 8081); err != nil {
		return Config{}, err
	}
	if cfg.Database.Port, err = intEnv("DB_PORT", 5433); err != nil {
		return Config{}, err
	}
	if cfg.MaxUploadSizeMB, err = intEnv("MAX_UPLOAD_SIZE_MB", 10); err != nil {
		return Config{}, err
	}
	if cfg.ReadTimeout, err = secondsEnv("READ_TIMEOUT_SECONDS", 10); err != nil {
		return Config{}, err
	}
	if cfg.WriteTimeout, err = secondsEnv("WRITE_TIMEOUT_SECONDS", 30); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownTimeout, err = secondsEnv("SHUTDOWN_TIMEOUT_SECONDS", 15); err != nil {
		return Config{}, err
	}
	if cfg.LoginRateLimit, err = intEnv("LOGIN_RATE_LIMIT", cfg.LoginRateLimit); err != nil {
		return Config{}, err
	}
	if cfg.LoginRateWindow, err = minutesEnv("LOGIN_RATE_WINDOW_MINUTES", int(cfg.LoginRateWindow/time.Minute)); err != nil {
		return Config{}, err
	}

	cfg.Database.Host = envOr("DB_HOST", "127.0.0.1")
	cfg.Database.Name = envOr("DB_NAME", "dairy_management")
	cfg.Database.User = envOr("DB_USER", "dfms")
	cfg.Database.Password = os.Getenv("DB_PASSWORD")
	cfg.Database.SSLMode = envOr("DB_SSL_MODE", "disable")

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) HTTPAddr() string {
	return fmt.Sprintf(":%d", c.AppPort)
}

func (c Config) IsProduction() bool {
	return c.AppEnv == "production"
}

func (c Config) validate() error {
	switch c.AppEnv {
	case "development", "staging", "production", "test":
	default:
		return fmt.Errorf("APP_ENV must be development, staging, production, or test")
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("LOG_LEVEL must be debug, info, warn, or error")
	}
	if c.AppPort <= 0 {
		return fmt.Errorf("APP_PORT must be greater than zero")
	}
	if err := c.Database.validate(c.AppEnv); err != nil {
		return err
	}
	if c.JWTIssuer == "" {
		return fmt.Errorf("JWT_ISSUER is required")
	}
	if c.JWTAudience == "" {
		return fmt.Errorf("JWT_AUDIENCE is required")
	}
	if c.JWTPublicKeyPath == "" {
		return fmt.Errorf("JWT_PUBLIC_KEY_PATH is required")
	}
	if c.JWTPrivateKeyPath == "" {
		return fmt.Errorf("JWT_PRIVATE_KEY_PATH is required")
	}
	if c.IsProduction() && len(c.CORSAllowedOrigins) == 0 {
		return fmt.Errorf("CORS_ALLOWED_ORIGINS is required in production")
	}
	provider := strings.ToLower(strings.TrimSpace(c.StorageProvider))
	if provider == "s3" || provider == "seaweedfs" || provider == "seaweed" {
		if c.S3Endpoint == "" {
			return fmt.Errorf("S3_ENDPOINT is required when STORAGE_PROVIDER=%s", c.StorageProvider)
		}
		if c.S3Bucket == "" {
			return fmt.Errorf("S3_BUCKET is required when STORAGE_PROVIDER=%s", c.StorageProvider)
		}
		if c.S3AccessKeyID == "" || c.S3SecretAccessKey == "" {
			return fmt.Errorf("S3_ACCESS_KEY_ID and S3_SECRET_ACCESS_KEY are required when STORAGE_PROVIDER=%s", c.StorageProvider)
		}
	}
	return nil
}

func envOr(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func intEnv(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", key)
	}
	return value, nil
}

func secondsEnv(key string, fallback int) (time.Duration, error) {
	value, err := intEnv(key, fallback)
	if err != nil {
		return 0, err
	}
	if value <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", key)
	}
	return time.Duration(value) * time.Second, nil
}

func minutesEnv(key string, fallback int) (time.Duration, error) {
	value, err := intEnv(key, fallback)
	if err != nil {
		return 0, err
	}
	if value <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", key)
	}
	return time.Duration(value) * time.Minute, nil
}

func defaultLoginRateLimit(appEnv string) int {
	if appEnv == "production" {
		return 10
	}
	return 100
}

func defaultLoginRateWindow(appEnv string) time.Duration {
	if appEnv == "production" {
		return 15 * time.Minute
	}
	return time.Minute
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
