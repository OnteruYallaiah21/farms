package idempotency

import (
	"context"
	"net/http"

	"sri-renuka-dairy-api/internal/middleware"
	"sri-renuka-dairy-api/internal/shared/constants"
	"sri-renuka-dairy-api/internal/shared/response"
)

func Write(w http.ResponseWriter, r *http.Request, service *Service, actor middleware.Principal, payload any, status int, message string, fn func(ctx context.Context) (any, error)) {
	result, err := service.Execute(r.Context(), actor, Request{
		FarmID:  actor.FarmID,
		ActorID: actor.UserID,
		Key:     r.Header.Get(constants.HeaderIdempotencyKey),
		Method:  r.Method,
		Path:    r.URL.Path,
		Payload: payload,
		Status:  status,
		Message: message,
	}, fn)
	if err != nil {
		response.Fail(w, r, err)
		return
	}
	response.JSON(w, r, result.Status, result.Message, result.Data)
}
