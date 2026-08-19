//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"go-mcp/internal/note"
	"go-mcp/internal/postgres"
	"go-mcp/migrations"
)

func TestNoteRepositorySaveAndFindAll(
	t *testing.T,
) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}

	if config.ConnConfig.Database != "gomcp_test" {
		t.Fatalf(
			"refusing to run against database %q; want %q",
			config.ConnConfig.Database,
			"gomcp_test",
		)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("create PostgreSQL pool: %v", err)
	}

	err = pool.Ping(ctx)
	if err != nil {
		pool.Close()
		t.Fatalf("ping PostgreSQL: %v", err)
	}

	if err := migrations.Apply(ctx, pool); err != nil {
		pool.Close()
		t.Fatalf("apply migrations: %v", err)
	}

	t.Cleanup(func() {
		cleanupContext, cancelCleanup := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancelCleanup()

		_, cleanupErr := pool.Exec(
			cleanupContext,
			"TRUNCATE TABLE notes RESTART IDENTITY",
		)
		if cleanupErr != nil {
			t.Logf("clean test notes: %v", cleanupErr)
		}

		pool.Close()
	})

	_, err = pool.Exec(
		ctx,
		"TRUNCATE TABLE notes RESTART IDENTITY",
	)
	if err != nil {
		t.Fatalf("prepare test database: %v", err)
	}

	repository := postgres.NewNoteRepository(pool)

	firstNewNote, err := note.New(
		"First PostgreSQL note",
		"First integration-test content",
	)
	if err != nil {
		t.Fatalf("create first domain note: %v", err)
	}

	firstSavedNote, err := repository.Save(
		ctx,
		firstNewNote,
	)
	if err != nil {
		t.Fatalf("save first note: %v", err)
	}

	if firstSavedNote.ID() != 1 {
		t.Errorf(
			"first saved note ID = %d; want 1",
			firstSavedNote.ID(),
		)
	}

	secondNewNote, err := note.New(
		"Second PostgreSQL note",
		"Second integration-test content",
	)
	if err != nil {
		t.Fatalf("create second domain note: %v", err)
	}

	secondSavedNote, err := repository.Save(
		ctx,
		secondNewNote,
	)
	if err != nil {
		t.Fatalf("save second note: %v", err)
	}

	if secondSavedNote.ID() != 2 {
		t.Errorf(
			"second saved note ID = %d; want 2",
			secondSavedNote.ID(),
		)
	}

	foundNote, err := repository.FindByID(
		ctx,
		secondSavedNote.ID(),
	)
	if err != nil {
		t.Fatalf("find note by ID: %v", err)
	}

	if foundNote.Title() != "Second PostgreSQL note" {
		t.Errorf(
			"found note title = %q; want %q",
			foundNote.Title(),
			"Second PostgreSQL note",
		)
	}

	missingNote, err := repository.FindByID(ctx, 999999)
	if !errors.Is(err, note.ErrNotFound) {
		t.Errorf(
			"FindByID() error = %v; want ErrNotFound",
			err,
		)
	}

	if missingNote != nil {
		t.Errorf(
			"FindByID() note = %v; want nil",
			missingNote,
		)
	}

	savedNotes, err := repository.FindAll(ctx)
	if err != nil {
		t.Fatalf("find all notes: %v", err)
	}

	if len(savedNotes) != 2 {
		t.Fatalf(
			"FindAll() returned %d notes; want 2",
			len(savedNotes),
		)
	}

	if savedNotes[0].Title() != "First PostgreSQL note" {
		t.Errorf(
			"first note title = %q; want %q",
			savedNotes[0].Title(),
			"First PostgreSQL note",
		)
	}

	if savedNotes[1].Title() != "Second PostgreSQL note" {
		t.Errorf(
			"second note title = %q; want %q",
			savedNotes[1].Title(),
			"Second PostgreSQL note",
		)
	}

	err = repository.Delete(
		ctx,
		firstSavedNote.ID(),
	)
	if err != nil {
		t.Fatalf("delete first note: %v", err)
	}

	deletedNote, err := repository.FindByID(
		ctx,
		firstSavedNote.ID(),
	)
	if !errors.Is(err, note.ErrNotFound) {
		t.Errorf(
			"find deleted note error = %v; want ErrNotFound",
			err,
		)
	}

	if deletedNote != nil {
		t.Errorf(
			"find deleted note = %v; want nil",
			deletedNote,
		)
	}

	err = repository.Delete(ctx, 999999)
	if !errors.Is(err, note.ErrNotFound) {
		t.Errorf(
			"delete missing note error = %v; want ErrNotFound",
			err,
		)
	}

	updatedTitle := "Updated PostgreSQL title"

	updatedDomainNote, err := note.Restore(
		secondSavedNote.ID(),
		updatedTitle,
		secondSavedNote.Content(),
	)
	if err != nil {
		t.Fatalf("create updated domain note: %v", err)
	}

	updatedSavedNote, err := repository.Update(
		ctx,
		updatedDomainNote,
	)
	if err != nil {
		t.Fatalf("update PostgreSQL note: %v", err)
	}

	if updatedSavedNote.Title() != updatedTitle {
		t.Errorf(
			"updated title = %q; want %q",
			updatedSavedNote.Title(),
			updatedTitle,
		)
	}
}
