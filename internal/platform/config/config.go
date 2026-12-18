package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// Config holds the application's runtime configuration.
type Config struct {
	HTTPPort     string
	AppEnv       string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// Load reads configuration from the environment.
func Load() (Config, error) {
	var err error
	// Load local environment variables from .env.
	// Existing environment variables are not overwritten.
	if err := godotenv.Load(); err != nil {
		fmt.Println("No .env file found, using system environment variables")
	}

	fetchedConfig := Config{
		HTTPPort: getEnv("HTTP_PORT", "8080"),
		AppEnv:   getEnv("APP_ENV", "development"),
	}

	fetchedConfig.ReadTimeout, err = getDuration("READ_TIMEOUT", 5*time.Second)
	if err != nil {
		return Config{}, err
	}
	fetchedConfig.WriteTimeout, err = getDuration("WRITE_TIMEOUT", 10*time.Second)
	if err != nil {
		return Config{}, err
	}

	fetchedConfig.IdleTimeout, err = getDuration("IDLE_TIMEOUT", 60*time.Second)
	if err != nil {
		return Config{}, err
	}
	return fetchedConfig, nil
}

// getEnv returns an environment variable or its default value.
func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

// getDuration reads a duration from an environment variable.
func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(key)

	if value == "" {
		return fallback, nil
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", key)
	}

	return duration, nil
}
