package migrations

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const migrationLockID int64 = 7_284_620_031

//go:embed *.sql
var migrationFiles embed.FS

type migration struct {
	version int64
	name    string
	query   string
}

func Apply(ctx context.Context, pool *pgxpool.Pool) error {
	migrations, err := loadMigrations()
	if err != nil {
		return err
	}

	connection, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire migration connection: %w", err)
	}
	defer connection.Release()

	if _, err := connection.Exec(
		ctx,
		"SELECT pg_advisory_lock($1)",
		migrationLockID,
	); err != nil {
		return fmt.Errorf("lock migrations: %w", err)
	}
	defer func() {
		unlockContext, cancelUnlock := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancelUnlock()

		_, _ = connection.Exec(
			unlockContext,
			"SELECT pg_advisory_unlock($1)",
			migrationLockID,
		)
	}()

	const createVersionTable = `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version BIGINT PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`

	if _, err := connection.Exec(ctx, createVersionTable); err != nil {
		return fmt.Errorf("create schema_migrations table: %w", err)
	}

	for _, currentMigration := range migrations {
		transaction, err := connection.Begin(ctx)
		if err != nil {
			return fmt.Errorf(
				"begin migration %s: %w",
				currentMigration.name,
				err,
			)
		}

		var applied bool
		err = transaction.QueryRow(
			ctx,
			"SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)",
			currentMigration.version,
		).Scan(&applied)
		if err != nil {
			_ = transaction.Rollback(ctx)
			return fmt.Errorf(
				"check migration %s: %w",
				currentMigration.name,
				err,
			)
		}

		if applied {
			if err := transaction.Rollback(ctx); err != nil {
				return fmt.Errorf(
					"finish skipped migration %s: %w",
					currentMigration.name,
					err,
				)
			}
			continue
		}

		if _, err := transaction.Exec(ctx, currentMigration.query); err != nil {
			_ = transaction.Rollback(ctx)
			return fmt.Errorf(
				"execute migration %s: %w",
				currentMigration.name,
				err,
			)
		}

		if _, err := transaction.Exec(
			ctx,
			"INSERT INTO schema_migrations (version, name) VALUES ($1, $2)",
			currentMigration.version,
			currentMigration.name,
		); err != nil {
			_ = transaction.Rollback(ctx)
			return fmt.Errorf(
				"record migration %s: %w",
				currentMigration.name,
				err,
			)
		}

		if err := transaction.Commit(ctx); err != nil {
			return fmt.Errorf(
				"commit migration %s: %w",
				currentMigration.name,
				err,
			)
		}
	}

	return nil
}

func loadMigrations() ([]migration, error) {
	entries, err := fs.ReadDir(migrationFiles, ".")
	if err != nil {
		return nil, fmt.Errorf("read embedded migrations: %w", err)
	}

	migrations := make([]migration, 0, len(entries))
	versions := make(map[int64]string)

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		versionText, _, found := strings.Cut(entry.Name(), "_")
		if !found {
			return nil, fmt.Errorf(
				"migration %q must start with a numeric version and underscore",
				entry.Name(),
			)
		}

		version, err := strconv.ParseInt(versionText, 10, 64)
		if err != nil || version <= 0 {
			return nil, fmt.Errorf(
				"migration %q has an invalid version",
				entry.Name(),
			)
		}

		if previousName, exists := versions[version]; exists {
			return nil, fmt.Errorf(
				"migrations %q and %q use version %d",
				previousName,
				entry.Name(),
				version,
			)
		}

		query, err := migrationFiles.ReadFile(entry.Name())
		if err != nil {
			return nil, fmt.Errorf(
				"read migration %q: %w",
				entry.Name(),
				err,
			)
		}

		versions[version] = entry.Name()
		migrations = append(migrations, migration{
			version: version,
			name:    entry.Name(),
			query:   string(query),
		})
	}

	sort.Slice(migrations, func(first int, second int) bool {
		return migrations[first].version < migrations[second].version
	})

	return migrations, nil
}
