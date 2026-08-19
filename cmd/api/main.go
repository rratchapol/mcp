package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"go-mcp/internal/app"
	"go-mcp/internal/config"
	"go-mcp/internal/httpapi"
)

func main() {
	applicationConfig, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	startupContext, cancelStartup := context.WithTimeout(
		context.Background(),
		applicationConfig.StartupTimeout,
	)
	defer cancelStartup()

	application, err := app.New(
		startupContext,
		applicationConfig,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer application.Close()

	log.Println("connected to PostgreSQL and applied migrations")

	handler := httpapi.NewHandler(
		application.Notes,
		httpapi.WithMaxBodyBytes(
			applicationConfig.HTTPMaxBodyBytes,
		),
	)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:              applicationConfig.HTTPAddress,
		Handler:           mux,
		ReadHeaderTimeout: applicationConfig.ReadHeaderTimeout,
		ReadTimeout:       applicationConfig.ReadTimeout,
		WriteTimeout:      applicationConfig.WriteTimeout,
		IdleTimeout:       applicationConfig.IdleTimeout,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf(
			"HTTP server listening on http://localhost%s",
			server.Addr,
		)

		serverErrors <- server.ListenAndServe()
	}()

	shutdownSignal, stopSignal := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stopSignal()

	select {
	case serverErr := <-serverErrors:
		if !errors.Is(serverErr, http.ErrServerClosed) {
			log.Fatalf("HTTP server failed: %v", serverErr)
		}

		return

	case <-shutdownSignal.Done():
		log.Println("shutdown signal received")
	}

	shutdownContext, cancelShutdown := context.WithTimeout(
		context.Background(),
		applicationConfig.ShutdownTimeout,
	)
	defer cancelShutdown()

	shutdownErr := server.Shutdown(shutdownContext)
	if shutdownErr != nil {
		log.Printf("graceful shutdown failed: %v", shutdownErr)

		closeErr := server.Close()
		if closeErr != nil {
			log.Printf("force close server: %v", closeErr)
		}
	}

	log.Println("HTTP server stopped")
}
