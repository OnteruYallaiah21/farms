package app

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	apidocs "sri-renuka-dairy-api/api"
	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/modules/animals"
	"sri-renuka-dairy-api/internal/modules/audit"
	"sri-renuka-dairy-api/internal/modules/auth"
	"sri-renuka-dairy-api/internal/modules/bills"
	"sri-renuka-dairy-api/internal/modules/dailyactivity"
	"sri-renuka-dairy-api/internal/modules/dataarchive"
	"sri-renuka-dairy-api/internal/modules/farms"
	"sri-renuka-dairy-api/internal/modules/feed"
	"sri-renuka-dairy-api/internal/modules/finance"
	"sri-renuka-dairy-api/internal/modules/health"
	"sri-renuka-dairy-api/internal/modules/herdreports"
	"sri-renuka-dairy-api/internal/modules/milk"
	"sri-renuka-dairy-api/internal/modules/milksales"
	"sri-renuka-dairy-api/internal/modules/reports"
	"sri-renuka-dairy-api/internal/modules/roles"
	"sri-renuka-dairy-api/internal/modules/users"
)

func NewRouter(deps *Dependencies) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recovery(deps.Logger))
	r.Use(middleware.Logger(deps.Logger, deps.Metrics))
	r.Use(middleware.Timeout(deps.Config.RequestTimeout))
	r.Use(middleware.CORS(deps.Config.CORSAllowedOrigins))

	r.Get("/health/live", deps.Health.Live)
	r.Get("/health/ready", deps.Health.Ready)
	r.Handle("/metrics", deps.Metrics.Handler())
	apidocs.RegisterDocs(r)

	r.Route("/api/v1", func(api chi.Router) {
		auth.RegisterPublicRoutes(api, deps.Auth.Handler, deps.Limiter)
		api.Group(func(private chi.Router) {
			private.Use(middleware.Authenticate(deps.Tokens, deps.Users.Service))
			private.Use(middleware.RequirePasswordChanged())
			auth.RegisterPrivateRoutes(private, deps.Auth.Handler)
			farms.RegisterRoutes(private, deps.Farms.Handler)
			users.RegisterRoutes(private, deps.Users.Handler)
			roles.RegisterRoutes(private, deps.Roles.Handler)
			audit.RegisterRoutes(private, deps.Audit.Handler)
			animals.RegisterRoutes(private, deps.Animals.Handler)
			reports.RegisterRoutes(private, deps.Reports.Handler)
			finance.RegisterRoutes(private, deps.Finance.Handler)
			bills.RegisterRoutes(private, deps.Bills.Handler)
			milk.RegisterRoutes(private, deps.Milk.Handler)
			milksales.RegisterRoutes(private, deps.MilkSales.Handler)
			feed.RegisterRoutes(private, deps.Feed.Handler)
			herdreports.RegisterRoutes(private, deps.HerdReports.Handler)
			dailyactivity.RegisterRoutes(private, deps.DailyActivity.Handler)
			health.RegisterRoutes(private, deps.AnimalHealth.Handler)
			dataarchive.RegisterRoutes(private, deps.DataArchive.Handler)
		})
	})
	return r
}
