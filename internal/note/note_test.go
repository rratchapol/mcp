package note

import (
	"errors"
	"strings"
	"testing"
)

func TestNewCreatesNote(t *testing.T) {
	newNote, err := New(
		"Learn Go",
		"Study unit testing",
	)
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	if newNote.ID() != 0 {
		t.Errorf("ID() = %d; want 1", newNote.ID())
	}

	if newNote.Title() != "Learn Go" {
		t.Errorf(
			"Title() = %q; want %q",
			newNote.Title(),
			"Learn Go",
		)
	}

	if newNote.Content() != "Study unit testing" {
		t.Errorf(
			"Content() = %q; want %q",
			newNote.Content(),
			"Study unit testing",
		)
	}
}

func TestNewRejectsTitleThatIsTooLong(t *testing.T) {
	newNote, err := New(
		strings.Repeat("a", MaxTitleLength+1),
		"content",
	)

	if !errors.Is(err, ErrTitleTooLong) {
		t.Errorf("New() error = %v; want ErrTitleTooLong", err)
	}

	if newNote != nil {
		t.Errorf("New() note = %v; want nil", newNote)
	}
}

func TestChangeContentRejectsContentThatIsTooLong(t *testing.T) {
	newNote, err := New("Title", "original")
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	err = newNote.ChangeContent(
		strings.Repeat("a", MaxContentLength+1),
	)
	if !errors.Is(err, ErrContentTooLong) {
		t.Errorf(
			"ChangeContent() error = %v; want ErrContentTooLong",
			err,
		)
	}

	if newNote.Content() != "original" {
		t.Errorf(
			"Content() = %q; want unchanged content",
			newNote.Content(),
		)
	}
}

func TestNewRejectsEmptyTitle(t *testing.T) {
	newNote, err := New(
		"",
		"Study unit testing",
	)

	if err == nil {
		t.Fatal("New() error = nil; want an error")
	}

	if newNote != nil {
		t.Errorf("New() note = %v; want nil", newNote)
	}
}

func TestRenameChangesTitle(t *testing.T) {
	newNote, err := New(
		"Old title",
		"Study unit testing",
	)
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	err = newNote.Rename("New title")
	if err != nil {
		t.Fatalf("Rename() returned unexpected error: %v", err)
	}

	if newNote.Title() != "New title" {
		t.Errorf(
			"Title() = %q; want %q",
			newNote.Title(),
			"New title",
		)
	}
}

func TestRenameRejectsEmptyTitle(t *testing.T) {
	newNote, err := New(
		"Original title",
		"Study unit testing",
	)
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	err = newNote.Rename("")
	if err == nil {
		t.Fatal("Rename() error = nil; want an error")
	}

	if newNote.Title() != "Original title" {
		t.Errorf(
			"Title() = %q; want %q",
			newNote.Title(),
			"Original title",
		)
	}
}

func TestRestoreCreatesPersistedNote(t *testing.T) {
	restoredNote, err := Restore(
		42,
		"Persisted note",
		"Loaded from database",
	)
	if err != nil {
		t.Fatalf("Restore() returned unexpected error: %v", err)
	}

	if restoredNote.ID() != 42 {
		t.Errorf(
			"ID() = %d; want 42",
			restoredNote.ID(),
		)
	}

	if restoredNote.Title() != "Persisted note" {
		t.Errorf(
			"Title() = %q; want %q",
			restoredNote.Title(),
			"Persisted note",
		)
	}
}

func TestRestoreRejectsInvalidID(t *testing.T) {
	restoredNote, err := Restore(
		0,
		"Invalid note",
		"ID is invalid",
	)

	if !errors.Is(err, ErrIDRequired) {
		t.Errorf(
			"Restore() error = %v; want ErrIDRequired",
			err,
		)
	}

	if restoredNote != nil {
		t.Errorf(
			"Restore() note = %v; want nil",
			restoredNote,
		)
	}
}
