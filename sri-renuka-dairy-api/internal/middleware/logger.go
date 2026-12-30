package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"sri-renuka-dairy-api/internal/platform/monitoring"
	"sri-renuka-dairy-api/internal/shared/response"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func Logger(log *slog.Logger, metrics *monitoring.Metrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			writer := &statusWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(writer, r)
			duration := time.Since(start)
			log.Info("request completed",
				"request_id", response.RequestID(r),
				"method", r.Method,
				"path", r.URL.Path,
				"status", writer.status,
				"duration_ms", duration.Milliseconds(),
			)
			if metrics != nil {
				metrics.Observe(r.Method, r.URL.Path, writer.status, duration)
			}
		})
	}
}
