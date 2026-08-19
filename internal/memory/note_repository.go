package memory

import (
	"context"
	"sync"

	"go-mcp/internal/note"
)

type NoteRepository struct {
	mu     sync.RWMutex
	nextID int64
	notes  []*note.Note
}

func NewNoteRepository() *NoteRepository {
	return &NoteRepository{
		nextID: 1,
		notes:  make([]*note.Note, 0),
	}
}

func (r *NoteRepository) Save(
	ctx context.Context,
	newNote *note.Note,
) (*note.Note, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	savedNote, err := note.Restore(
		r.nextID,
		newNote.Title(),
		newNote.Content(),
	)
	if err != nil {
		return nil, err
	}

	r.notes = append(r.notes, savedNote)
	r.nextID++

	return savedNote, nil
}

func (r *NoteRepository) FindAll(
	ctx context.Context,
) ([]*note.Note, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*note.Note, len(r.notes))
	copy(result, r.notes)

	return result, nil
}

func (r *NoteRepository) FindByID(
	ctx context.Context,
	id int64,
) (*note.Note, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, currentNote := range r.notes {
		if currentNote.ID() == id {
			return currentNote, nil
		}
	}

	return nil, note.ErrNotFound
}

func (r *NoteRepository) Delete(
	ctx context.Context,
	id int64,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	for index, currentNote := range r.notes {
		if currentNote.ID() != id {
			continue
		}

		copy(
			r.notes[index:],
			r.notes[index+1:],
		)

		lastIndex := len(r.notes) - 1
		r.notes[lastIndex] = nil
		r.notes = r.notes[:lastIndex]

		return nil
	}

	return note.ErrNotFound
}

func (r *NoteRepository) Update(
	ctx context.Context,
	updatedNote *note.Note,
) (*note.Note, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	for index, currentNote := range r.notes {
		if currentNote.ID() != updatedNote.ID() {
			continue
		}

		r.notes[index] = updatedNote
		return updatedNote, nil
	}

	return nil, note.ErrNotFound
}
