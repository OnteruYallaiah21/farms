package app

import (
	"fmt"
	"net/http"
)

func NewServer(deps *Dependencies) *http.Server {
	return &http.Server{
		Addr:         deps.Config.HTTPAddr(),
		Handler:      NewRouter(deps),
		ReadTimeout:  deps.Config.ReadTimeout,
		WriteTimeout: deps.Config.WriteTimeout,
		IdleTimeout:  deps.Config.IdleTimeout,
	}
}

func Listen(server *http.Server) error {
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("listen: %w", err)
	}
	return nil
}
