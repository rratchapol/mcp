package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"go-mcp/internal/app"
	"go-mcp/internal/config"
	"go-mcp/internal/mcpserver"
)

func main() {
	log.SetOutput(os.Stderr)

	applicationConfig, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	startupContext, cancelStartup := context.WithTimeout(
		context.Background(),
		applicationConfig.StartupTimeout,
	)

	application, err := app.New(
		startupContext,
		applicationConfig,
	)
	cancelStartup()

	if err != nil {
		log.Fatal(err)
	}
	defer application.Close()

	server := mcpserver.New(application.Notes)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	err = server.Run(ctx)
	if err != nil &&
		!errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}
