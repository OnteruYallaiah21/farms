package jobs

import (
	"context"
	"log/slog"
)

func PaymentReminder(ctx context.Context, log *slog.Logger) error {
	log.Info("payment reminder job is registered", "status", "waiting_for_payment_modules")
	return ctx.Err()
}
