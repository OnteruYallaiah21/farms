package jobs

import (
	"context"
	"log/slog"
)

func HealthReminder(ctx context.Context, log *slog.Logger) error {
	log.Info("health reminder job is registered", "status", "waiting_for_health_modules")
	return ctx.Err()
}
