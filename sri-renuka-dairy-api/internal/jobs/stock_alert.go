package jobs

import (
	"context"
	"log/slog"
)

func StockAlert(ctx context.Context, log *slog.Logger) error {
	log.Info("stock alert job is registered", "status", "waiting_for_inventory_modules")
	return ctx.Err()
}
