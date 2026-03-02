package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/kozhin/golang-example-api/internal/api"
)

func init() {}

func main() {
	// Configure logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	logger.Info(fmt.Sprintf("CPU: %d, GOMAXPROCS: %d\n", runtime.NumCPU(), runtime.GOMAXPROCS(-1)))

	// Load env variables from .env file (local development only!)
	err := godotenv.Load()
	if err != nil {
		logger.Warn("Failed to load .env files. Skipping")
	}

	// Create Example API configuration
	cfg := api.NewConfig()

	// Initialize Example API
	api := api.New(cfg)

	// Start Example API instance
	go func() {
		if err := api.Start(); err != nil && err != http.ErrServerClosed {
			logger.Error("Failed to start", slog.Any("error", err.Error()))
			os.Exit(1)
		}
	}()

	// Handle Example API instance termination
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(5*time.Second))
	defer cancel()

	// Terminate Example API instance
	if err := api.Stop(ctx); err != nil {
		logger.Error("Failed to terminate", slog.Any("error", err.Error()))
		os.Exit(1)
	}
}
