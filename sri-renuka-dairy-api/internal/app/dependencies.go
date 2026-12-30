package app

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"sri-renuka-dairy-api/internal/config"
	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/modules/animals"
	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/modules/auth"
	"sri-renuka-dairy-api/internal/modules/bills"
	"sri-renuka-dairy-api/internal/modules/dataarchive"
	"sri-renuka-dairy-api/internal/modules/dailyactivity"
	"sri-renuka-dairy-api/internal/modules/farms"
	"sri-renuka-dairy-api/internal/modules/feed"
	"sri-renuka-dairy-api/internal/modules/finance"
	"sri-renuka-dairy-api/internal/modules/health"
	"sri-renuka-dairy-api/internal/modules/herdreports"
	"sri-renuka-dairy-api/internal/modules/idempotency"
	"sri-renuka-dairy-api/internal/modules/milk"
	"sri-renuka-dairy-api/internal/modules/milksales"
	"sri-renuka-dairy-api/internal/modules/reports"
	"sri-renuka-dairy-api/internal/modules/roles"
	"sri-renuka-dairy-api/internal/modules/users"
	"sri-renuka-dairy-api/internal/platform/monitoring"
	"sri-renuka-dairy-api/internal/platform/security"
	"sri-renuka-dairy-api/internal/platform/storage"
)

type Dependencies struct {
	Config        config.Config
	Logger        *slog.Logger
	Pool          *pgxpool.Pool
	Tokens        *security.TokenManager
	Metrics       *monitoring.Metrics
	Health        *monitoring.Health
	Limiter       *middleware.RateLimiter
	Audit         *audit.Module
	Roles         *roles.Module
	Users         *users.Module
	Farms         *farms.Module
	Auth          *auth.Module
	Animals       *animals.Module
	Reports       *reports.Module
	Finance       *finance.Module
	Bills         *bills.Module
	Milk          *milk.Module
	MilkSales     *milksales.Module
	Feed          *feed.Module
	HerdReports   *herdreports.Module
	DailyActivity *dailyactivity.Module
	AnimalHealth  *health.Module
	DataArchive   *dataarchive.Module
	Idempotency   *idempotency.Module
}

type txRunner struct {
	pool *pgxpool.Pool
}

func (t txRunner) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return withTx(ctx, t.pool, fn)
}

func NewDependencies(cfg config.Config, log *slog.Logger, pool *pgxpool.Pool, tokens *security.TokenManager) *Dependencies {
	registry := prometheus.NewRegistry()
	metrics := monitoring.NewMetrics(registry)
	tx := txRunner{pool: pool}
	auditModule := audit.NewModule(pool)
	rolesModule := roles.NewModule(pool)
	idempotencyModule := idempotency.NewModule(pool, tx)
	usersModule := users.NewModule(pool, rolesModule.Service, auditModule.Service, tx, idempotencyModule.Service, cfg.MaxJSONBodyBytes)
	farmsModule := farms.NewModule(pool, usersModule.Repository, auditModule.Service, tx, idempotencyModule.Service, cfg.MaxJSONBodyBytes)
	authModule := auth.NewModule(pool, usersModule.Service, tokens, auditModule.Service, tx, cfg.AccessTokenTTL, cfg.RefreshTokenTTL, cfg.MaxJSONBodyBytes)
	animalsModule := animals.NewModule(pool, auditModule.Service, tx, idempotencyModule.Service, cfg.MaxJSONBodyBytes)
	reportsModule := reports.NewModule(pool)
	financeModule := finance.NewModule(pool, auditModule.Service, tx, idempotencyModule.Service, cfg.MaxJSONBodyBytes)
	store, err := storage.Open(context.Background(), storage.OpenConfig{
		Provider:          cfg.StorageProvider,
		LocalPath:         cfg.StorageLocalPath,
		S3Endpoint:        cfg.S3Endpoint,
		S3Bucket:          cfg.S3Bucket,
		S3AccessKeyID:     cfg.S3AccessKeyID,
		S3SecretAccessKey: cfg.S3SecretAccessKey,
		S3Region:          cfg.S3Region,
	})
	if err != nil {
		log.Error("open file storage", "provider", cfg.StorageProvider, "error", err)
		store = herdreports.UnavailableStore()
	}
	uploadLimit := int64(cfg.MaxUploadSizeMB) << 20
	billsModule := bills.NewModule(pool, auditModule.Service, tx, idempotencyModule.Service, store, cfg.MaxJSONBodyBytes, uploadLimit)
	milkModule := milk.NewModule(pool, auditModule.Service, tx, idempotencyModule.Service, cfg.MaxJSONBodyBytes)
	milkSalesModule := milksales.NewModule(pool, auditModule.Service, tx, idempotencyModule.Service, cfg.MaxJSONBodyBytes)
	feedModule := feed.NewModule(pool, auditModule.Service, tx, idempotencyModule.Service, cfg.MaxJSONBodyBytes)
	herdReportsModule := herdreports.NewModule(pool, auditModule.Service, tx, idempotencyModule.Service, store, uploadLimit)
	dailyActivityModule := dailyactivity.NewModule(pool, auditModule.Service, tx, idempotencyModule.Service, cfg.MaxJSONBodyBytes)
	animalHealthModule := health.NewModule(pool, auditModule.Service, tx, idempotencyModule.Service, cfg.MaxJSONBodyBytes)
	dataArchiveModule := dataarchive.NewModule(pool, cfg.Database, auditModule.Service)

	return &Dependencies{
		Config:        cfg,
		Logger:        log,
		Pool:          pool,
		Tokens:        tokens,
		Metrics:       metrics,
		Health:        monitoring.NewHealth(pool),
		Limiter: middleware.NewRateLimiter(cfg.LoginRateLimit, cfg.LoginRateWindow).
			WithSkip(func(r *http.Request) bool {
				// Local web proxy and curl tests use loopback; avoid locking dev out after retries.
				if cfg.AppEnv != "development" {
					return false
				}
				return middleware.IsLoopbackIP(middleware.ClientIP(r))
			}),
		Audit:         auditModule,
		Roles:         rolesModule,
		Users:         usersModule,
		Farms:         farmsModule,
		Auth:          authModule,
		Animals:       animalsModule,
		Reports:       reportsModule,
		Finance:       financeModule,
		Bills:         billsModule,
		Milk:          milkModule,
		MilkSales:     milkSalesModule,
		Feed:          feedModule,
		HerdReports:   herdReportsModule,
		DailyActivity: dailyActivityModule,
		AnimalHealth:  animalHealthModule,
		DataArchive:   dataArchiveModule,
		Idempotency:   idempotencyModule,
	}
}
