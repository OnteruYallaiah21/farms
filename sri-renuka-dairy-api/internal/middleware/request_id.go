package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"sri-renuka-dairy-api/internal/shared/constants"
)

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get(constants.HeaderRequestID)
		if requestID == "" {
			requestID = uuid.NewString()
		}
		w.Header().Set(constants.HeaderRequestID, requestID)
		ctx := context.WithValue(r.Context(), constants.ContextRequestID, requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
