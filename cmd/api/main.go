package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mohmmd00/nexora/internal/platform/config"
	"github.com/mohmmd00/nexora/internal/platform/database"
	"github.com/mohmmd00/nexora/internal/platform/httpmiddleware"
	"github.com/mohmmd00/nexora/internal/platform/logger"
)

func main() {
	log := logger.New()

	if err := run(log); err != nil {
		log.Error("Nexora API failed", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	dbCtx, dbCancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer dbCancel()

	// Create and verify the database connection pool.
	pool, err := database.NewPool(dbCtx, cfg)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()

	log.Info("Database connection established")

	// Create the HTTP router.
	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(httpmiddleware.RequestLogger(log))
	router.Use(middleware.Recoverer)

	// Register the health check endpoint.
	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "Nexora is healthy")
	})

	// Configure the HTTP server.
	server := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           router,
		ReadTimeout:       cfg.ReadTimeout,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	// Create a context that is cancelled when a shutdown signal is received.
	shutdownCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Create a buffered channel for receiving unexpected server errors.
	serverErrors := make(chan error, 1)

	// Start the HTTP server in a separate goroutine.
	go func() {
		log.Info("Nexora API started", "port", cfg.HTTPPort)

		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	// Wait for either a server error or a shutdown signal.
	select {
	case err := <-serverErrors:
		return fmt.Errorf("HTTP server: %w", err)
	case <-shutdownCtx.Done():
		log.Info("Shutdown signal received")
	}

	// Create a context with a 10-second shutdown deadline.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	// Attempt to gracefully shut down the HTTP server.
	if err := server.Shutdown(ctx); err != nil {
		// Force-close the server if graceful shutdown fails.
		if closeErr := server.Close(); closeErr != nil {
			log.Error("Server close failed", "error", closeErr)
		}
		return fmt.Errorf("graceful shutdown: %w", err)
	}

	log.Info("Nexora API stopped gracefully")
	return nil
}
