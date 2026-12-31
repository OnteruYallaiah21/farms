package storage

import (
	"context"
	"fmt"
	"strings"
)

// OpenConfig carries storage settings from application config.
type OpenConfig struct {
	Provider          string
	LocalPath         string
	S3Endpoint        string
	S3Bucket          string
	S3AccessKeyID     string
	S3SecretAccessKey string
	S3Region          string
}

func Open(ctx context.Context, cfg OpenConfig) (Store, error) {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	switch provider {
	case "", "local":
		return NewLocalStore(cfg.LocalPath)
	case "s3", "seaweedfs", "seaweed":
		if strings.TrimSpace(cfg.S3Bucket) == "" {
			return nil, fmt.Errorf("S3_BUCKET is required when STORAGE_PROVIDER=%s", cfg.Provider)
		}
		return NewS3Store(ctx, S3Config{
			Endpoint:        cfg.S3Endpoint,
			Bucket:          cfg.S3Bucket,
			AccessKeyID:     cfg.S3AccessKeyID,
			SecretAccessKey: cfg.S3SecretAccessKey,
			Region:          cfg.S3Region,
		})
	default:
		return nil, fmt.Errorf("unsupported STORAGE_PROVIDER: %s", cfg.Provider)
	}
}
