package auth

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"sri-renuka-dairy-api/internal/middleware"
)

func RegisterPublicRoutes(r chi.Router, handler *Handler, limiter *middleware.RateLimiter) {
	r.With(limiter.Middleware).Post("/auth/login", handler.Login)
	r.Post("/auth/refresh", handler.Refresh)
	r.Post("/auth/logout", handler.Logout)
}

func RegisterPrivateRoutes(r chi.Router, handler *Handler) {
	r.Get("/auth/me", handler.Me)
	r.Post("/auth/change-password", handler.ChangePassword)
}

func LoginPath() string {
	return http.MethodPost + " /auth/login"
}
