package app

import (
	"context"
	"fmt"

	"sri-renuka-dairy-api/internal/config"
	"sri-renuka-dairy-api/internal/platform/database"
	"sri-renuka-dairy-api/internal/platform/logger"
	"sri-renuka-dairy-api/internal/platform/security"
)

func Bootstrap(ctx context.Context) (*Dependencies, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	log := logger.New(cfg.LogLevel)
	pool, err := database.NewPool(ctx, cfg.Database.DSN())
	if err != nil {
		return nil, err
	}
	tokens, err := security.NewTokenManager(cfg.JWTPrivateKeyPath, cfg.JWTPublicKeyPath, cfg.JWTIssuer, cfg.JWTAudience, cfg.AccessTokenTTL)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("load jwt keys: %w", err)
	}
	return NewDependencies(cfg, log, pool, tokens), nil
}
