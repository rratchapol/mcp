package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseURL       string
	HTTPAddress       string
	StartupTimeout    time.Duration
	ShutdownTimeout   time.Duration
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	HTTPMaxBodyBytes  int64
}

func Load() (Config, error) {
	config := Config{
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		HTTPAddress:       envOrDefault("HTTP_ADDRESS", ":8080"),
		StartupTimeout:    10 * time.Second,
		ShutdownTimeout:   10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		HTTPMaxBodyBytes:  1 << 20,
	}

	if config.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	maxBodyBytes := os.Getenv("HTTP_MAX_BODY_BYTES")
	if maxBodyBytes != "" {
		parsedMaxBodyBytes, err := strconv.ParseInt(
			maxBodyBytes,
			10,
			64,
		)
		if err != nil || parsedMaxBodyBytes <= 0 {
			return Config{}, fmt.Errorf(
				"HTTP_MAX_BODY_BYTES must be a positive integer",
			)
		}

		config.HTTPMaxBodyBytes = parsedMaxBodyBytes
	}

	return config, nil
}

func envOrDefault(name string, defaultValue string) string {
	value := os.Getenv(name)
	if value == "" {
		return defaultValue
	}

	return value
}
