package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"sri-renuka-dairy-api/internal/app"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "startup failed: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	deps, err := app.Bootstrap(context.Background())
	if err != nil {
		return err
	}

	server := app.NewServer(deps)
	deps.Logger.Info("api listening", "addr", deps.Config.HTTPAddr(), "env", deps.Config.AppEnv)

	errCh := make(chan error, 1)
	go func() {
		errCh <- app.Listen(server)
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		deps.Pool.Close()
		return err
	case <-signals:
		return app.Shutdown(server, deps)
	}
}
