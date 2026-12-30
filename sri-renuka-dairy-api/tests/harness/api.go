package harness

import (
	"net/http/httptest"
	"testing"
	"time"

	"sri-renuka-dairy-api/internal/app"
	"sri-renuka-dairy-api/internal/config"
	"sri-renuka-dairy-api/internal/platform/logger"
	"sri-renuka-dairy-api/tests/testhelpers"
)

func StartAPI(t *testing.T) *httptest.Server {
	t.Helper()
	pool := testhelpers.OpenTestDB(t)
	testhelpers.ResetAndSeed(t, pool)
	cfg := config.Config{
		AppName:            "sri-renuka-dairy-api",
		AppEnv:             "test",
		LogLevel:           "error",
		CORSAllowedOrigins: []string{"http://localhost:3000"},
		MaxJSONBodyBytes:   1 << 20,
		MaxUploadSizeMB:    10,
		StorageLocalPath:   t.TempDir(),
		AccessTokenTTL:     15 * time.Minute,
		RefreshTokenTTL:    24 * time.Hour,
		RequestTimeout:     15 * time.Second,
		LoginRateLimit:     20,
		LoginRateWindow:    time.Minute,
	}
	deps := app.NewDependencies(cfg, logger.New("error"), pool, testhelpers.TokenManager(t))
	server := httptest.NewServer(app.NewRouter(deps))
	t.Cleanup(server.Close)
	return server
}
