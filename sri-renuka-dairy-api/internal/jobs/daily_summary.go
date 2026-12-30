package jobs

import (
	"context"
	"log/slog"
)

func DailySummary(ctx context.Context, log *slog.Logger) error {
	log.Info("daily summary job is registered", "status", "waiting_for_daily_modules")
	return ctx.Err()
}
