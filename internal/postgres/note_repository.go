package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"go-mcp/internal/note"
)

type NoteRepository struct {
	pool *pgxpool.Pool
}

func NewNoteRepository(
	pool *pgxpool.Pool,
) *NoteRepository {
	return &NoteRepository{
		pool: pool,
	}
}

var _ note.Repository = (*NoteRepository)(nil)

func (r *NoteRepository) Save(
	ctx context.Context,
	newNote *note.Note,
) (*note.Note, error) {
	const query = `
		INSERT INTO notes (
			title,
			content
		)
		VALUES ($1, $2)
		RETURNING
			id,
			title,
			content
	`

	var (
		id      int64
		title   string
		content string
	)

	err := r.pool.QueryRow(
		ctx,
		query,
		newNote.Title(),
		newNote.Content(),
	).Scan(
		&id,
		&title,
		&content,
	)
	if err != nil {
		return nil, fmt.Errorf("insert note: %w", err)
	}

	savedNote, err := note.Restore(
		id,
		title,
		content,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"restore inserted note: %w",
			err,
		)
	}

	return savedNote, nil
}

func (r *NoteRepository) FindAll(
	ctx context.Context,
) ([]*note.Note, error) {
	const query = `
		SELECT
			id,
			title,
			content
		FROM notes
		ORDER BY id
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query notes: %w", err)
	}
	defer rows.Close()

	notes := make([]*note.Note, 0)

	for rows.Next() {
		var (
			id      int64
			title   string
			content string
		)

		err = rows.Scan(
			&id,
			&title,
			&content,
		)
		if err != nil {
			return nil, fmt.Errorf("scan note: %w", err)
		}

		restoredNote, restoreErr := note.Restore(
			id,
			title,
			content,
		)
		if restoreErr != nil {
			return nil, fmt.Errorf(
				"restore note %d: %w",
				id,
				restoreErr,
			)
		}

		notes = append(notes, restoredNote)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate notes: %w",
			err,
		)
	}

	return notes, nil
}

func (r *NoteRepository) FindByID(
	ctx context.Context,
	id int64,
) (*note.Note, error) {
	const query = `
		SELECT
			id,
			title,
			content
		FROM notes
		WHERE id = $1
	`

	var (
		foundID int64
		title   string
		content string
	)

	err := r.pool.QueryRow(
		ctx,
		query,
		id,
	).Scan(
		&foundID,
		&title,
		&content,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, note.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"query note by id: %w",
			err,
		)
	}

	foundNote, err := note.Restore(
		foundID,
		title,
		content,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"restore note %d: %w",
			foundID,
			err,
		)
	}

	return foundNote, nil
}

func (r *NoteRepository) Delete(
	ctx context.Context,
	id int64,
) error {
	const query = `
		DELETE FROM notes
		WHERE id = $1
	`

	commandTag, err := r.pool.Exec(
		ctx,
		query,
		id,
	)
	if err != nil {
		return fmt.Errorf("delete note: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return note.ErrNotFound
	}

	return nil
}

func (r *NoteRepository) Update(
	ctx context.Context,
	updatedNote *note.Note,
) (*note.Note, error) {
	const query = `
		UPDATE notes
		SET
			title = $2,
			content = $3,
			updated_at = NOW()
		WHERE id = $1
		RETURNING
			id,
			title,
			content
	`

	var (
		id      int64
		title   string
		content string
	)

	err := r.pool.QueryRow(
		ctx,
		query,
		updatedNote.ID(),
		updatedNote.Title(),
		updatedNote.Content(),
	).Scan(
		&id,
		&title,
		&content,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, note.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("update note: %w", err)
	}

	savedNote, err := note.Restore(
		id,
		title,
		content,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"restore updated note: %w",
			err,
		)
	}

	return savedNote, nil
}
