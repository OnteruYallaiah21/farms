package app

import (
	"context"
	"fmt"
	"net/http"
)

func Shutdown(server *http.Server, deps *Dependencies) error {
	ctx, cancel := context.WithTimeout(context.Background(), deps.Config.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		deps.Pool.Close()
		return fmt.Errorf("shutdown server: %w", err)
	}
	deps.Pool.Close()
	deps.Logger.Info("server stopped")
	return nil
}
