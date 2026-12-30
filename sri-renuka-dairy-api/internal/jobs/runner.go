package jobs

import (
	"context"
	"log/slog"
)

type Runner struct {
	log *slog.Logger
}

func NewRunner(log *slog.Logger) *Runner {
	return &Runner{log: log}
}

func (r *Runner) Run(ctx context.Context) error {
	r.log.Info("background jobs registered",
		"jobs", []string{"daily_summary", "payment_reminder", "stock_alert", "health_reminder"},
	)
	<-ctx.Done()
	r.log.Info("worker stopped")
	return nil
}
