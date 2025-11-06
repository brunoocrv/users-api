package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"
	"users-api/api"

	"github.com/google/uuid"
)

func main() {
	if err := run(); err != nil {
		slog.Error("service failed", "error", err)
		os.Exit(1)
	}

	slog.Info("all systems offline")
}

func run() error {
	db := make(map[uuid.UUID]api.User)

	handler := api.NewHandler(db)

	svr := http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	if err := svr.ListenAndServe(); err != nil {
		return err
	}

	return nil
}
