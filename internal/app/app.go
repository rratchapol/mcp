package app

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"go-mcp/internal/config"
	"go-mcp/internal/database"
	"go-mcp/internal/note"
	"go-mcp/internal/postgres"
	"go-mcp/migrations"
)

type App struct {
	pool  *pgxpool.Pool
	Notes *note.Service
}

func New(ctx context.Context, cfg config.Config) (*App, error) {
	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	if err := migrations.Apply(ctx, pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("apply database migrations: %w", err)
	}

	repository := postgres.NewNoteRepository(pool)

	return &App{
		pool:  pool,
		Notes: note.NewService(repository),
	}, nil
}

func (a *App) Close() {
	a.pool.Close()
}
