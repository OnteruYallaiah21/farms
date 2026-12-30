package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"sri-renuka-dairy-api/internal/config"
	"sri-renuka-dairy-api/internal/jobs"
	"sri-renuka-dairy-api/internal/platform/logger"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "worker startup failed: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logger.New(cfg.LogLevel)
	runner := jobs.NewRunner(log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Info("worker started", "env", cfg.AppEnv)
	return runner.Run(ctx)
}
