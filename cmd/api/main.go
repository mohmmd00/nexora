package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/mohmmd00/nexora/internal/platform/config"
)

func main() {
	envVars, envErr := config.Load()
	if envErr != nil {
		log.Fatal("Failed to load configuration", envErr)
	}
	router := chi.NewRouter()

	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "Nexora is healthy")
	})
	server := &http.Server{
		Addr:         ":" + envVars.HTTPPort,
		Handler:      router,
		ReadTimeout:  envVars.ReadTimeout,
		WriteTimeout: envVars.WriteTimeout,
		IdleTimeout:  envVars.IdleTimeout,
	}

	// Create a context that is cancelled when a shutdown signal is received.
	shutdownCtx, stop := signal.NotifyContext(
		context.Background(), // Start with a root context.
		os.Interrupt,         // Listen for interrupt signals, such as Ctrl+C.
		syscall.SIGTERM,      // Listen for termination signals from the OS.
	)

	// Unregister signal notifications when main exits.
	defer stop()

	// Create a buffered channel for receiving unexpected server errors.
	serverErrors := make(chan error, 1)

	// Start the HTTP server in a separate goroutine.
	go func() {

		// Print a message indicating that the API is starting.
		fmt.Printf("Nexora API listening on :%s\n", envVars.HTTPPort)

		// Start listening for HTTP requests.
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	// Wait until either the server fails or a shutdown signal is received.
	select {

	// Handle an unexpected server error.
	case err := <-serverErrors:

		// Print the server error.
		fmt.Printf("Server failed: %v\n", err)

		// Exit the application with a non-zero status code.
		os.Exit(1)

	// Handle an operating system shutdown signal.
	case <-shutdownCtx.Done():

		// Log that the shutdown process has started.
		fmt.Println("Shutdown signal received")
	}

	// Create a new context with a 10-second shutdown deadline.
	ctx, cancel := context.WithTimeout(
		context.Background(), // Use a fresh context for shutdown.
		10*time.Second,       // Allow up to 10 seconds for graceful shutdown.
	)

	// Release context resources when main exits.
	defer cancel()

	// Attempt to gracefully shut down the HTTP server.
	err := server.Shutdown(ctx)
	if err != nil {

		// Print an error if graceful shutdown fails.
		fmt.Printf("Graceful shutdown failed: %v\n", err)

		// Force-close the server if graceful shutdown fails.
		closeErr := server.Close()
		if closeErr != nil {

			// Print an error if forced shutdown also fails.
			fmt.Printf("Server close failed: %v\n", closeErr)
		}

		// Exit main after handling the shutdown failure.
		return
	}

	// Confirm that the server has shut down successfully.
	fmt.Println("Nexora API stopped gracefully")
}
