package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mohmmd00/nexora/internal/platform/config"
	"github.com/mohmmd00/nexora/internal/platform/httpmiddleware"
	"github.com/mohmmd00/nexora/internal/platform/logger"
)

func main() {
	// Load application configuration.
	cfg, err := config.Load()
	log := logger.New()

	if err != nil {
		log.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Create the HTTP router.
	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.Recoverer)
	router.Use(httpmiddleware.RequestLogger(log))

	// Register the health check endpoint.
	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "Nexora is healthy")
	})

	// Configure the HTTP server.
	server := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	// Create a context that is cancelled when a shutdown signal is received.
	shutdownCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	// Unregister signal notifications when main exits.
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
		log.Error("Server failed", "error", err)
		os.Exit(1)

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
	err = server.Shutdown(ctx)
	if err != nil {
		log.Error("Graceful shutdown failed", "error", err)

		// Force-close the server if graceful shutdown fails.
		closeErr := server.Close()
		if closeErr != nil {
			log.Error("Server close failed", "error", closeErr)
		}

		return
	}

	log.Info("Nexora API stopped gracefully")
}
