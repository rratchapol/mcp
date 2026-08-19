package note

import (
	"context"
	"errors"
	"testing"
)

type fakeRepository struct {
	notes     []*Note
	saveErr   error
	listErr   error
	updateErr error
}

func (f *fakeRepository) Save(
	_ context.Context,
	newNote *Note,
) (*Note, error) {
	if f.saveErr != nil {
		return nil, f.saveErr
	}

	savedNote, err := Restore(
		int64(len(f.notes)+1),
		newNote.Title(),
		newNote.Content(),
	)
	if err != nil {
		return nil, err
	}

	f.notes = append(f.notes, savedNote)

	return savedNote, nil
}

func (f *fakeRepository) FindAll(_ context.Context) ([]*Note, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}

	return f.notes, nil
}

func (f *fakeRepository) FindByID(
	_ context.Context,
	id int64,
) (*Note, error) {
	for _, currentNote := range f.notes {
		if currentNote.ID() == id {
			return currentNote, nil
		}
	}

	return nil, ErrNotFound
}

func (f *fakeRepository) Delete(
	_ context.Context,
	id int64,
) error {
	for index, currentNote := range f.notes {
		if currentNote.ID() != id {
			continue
		}

		f.notes = append(
			f.notes[:index],
			f.notes[index+1:]...,
		)

		return nil
	}

	return ErrNotFound
}

func (f *fakeRepository) Update(
	_ context.Context,
	updatedNote *Note,
) (*Note, error) {
	if f.updateErr != nil {
		return nil, f.updateErr
	}

	for index, currentNote := range f.notes {
		if currentNote.ID() != updatedNote.ID() {
			continue
		}

		f.notes[index] = updatedNote
		return updatedNote, nil
	}

	return nil, ErrNotFound
}

func TestServiceCreateSavesNote(t *testing.T) {
	repository := &fakeRepository{}
	service := NewService(repository)

	createdNote, err := service.Create(
		context.Background(),
		"Learn Testing",
		"Test service with fake repository",
	)
	if err != nil {
		t.Fatalf("Create() returned unexpected error: %v", err)
	}

	if len(repository.notes) != 1 {
		t.Fatalf(
			"repository contains %d notes; want 1",
			len(repository.notes),
		)
	}

	savedNote := repository.notes[0]

	if savedNote != createdNote {
		t.Error("saved note and returned note are not the same")
	}

	if savedNote.Title() != "Learn Testing" {
		t.Errorf(
			"saved note title = %q; want %q",
			savedNote.Title(),
			"Learn Testing",
		)
	}
}

func TestServiceCreateRejectsInvalidNote(t *testing.T) {
	repository := &fakeRepository{}
	service := NewService(repository)

	createdNote, err := service.Create(
		context.Background(),
		"",
		"Title is empty",
	)

	if err == nil {
		t.Fatal("Create() error = nil; want an error")
	}

	if createdNote != nil {
		t.Errorf("Create() note = %v; want nil", createdNote)
	}

	if len(repository.notes) != 0 {
		t.Errorf(
			"repository contains %d notes; want 0",
			len(repository.notes),
		)
	}
}

func TestServiceCreateReturnsRepositoryError(t *testing.T) {

	databaseErr := errors.New("database unavailable")

	repository := &fakeRepository{
		saveErr: databaseErr,
	}
	service := NewService(repository)

	createdNote, err := service.Create(
		context.Background(),
		"Learn Testing",
		"Simulate database error",
	)

	if !errors.Is(err, databaseErr) {
		t.Errorf(
			"Create() error = %v; want %v",
			err,
			databaseErr,
		)
	}

	expectedMessage := "save note: database unavailable"

	if err.Error() != expectedMessage {
		t.Errorf(
			"Create() error = %q; want %q",
			err.Error(),
			expectedMessage,
		)
	}

	if createdNote != nil {
		t.Errorf("Create() note = %v; want nil", createdNote)
	}
}

func TestServiceListReturnsNotes(t *testing.T) {
	firstNote, err := New("First", "First content")
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	secondNote, err := New("Second", "Second content")
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	repository := &fakeRepository{
		notes: []*Note{firstNote, secondNote},
	}
	service := NewService(repository)

	notes, err := service.List(context.Background())
	if err != nil {
		t.Fatalf("List() returned unexpected error: %v", err)
	}

	if len(notes) != 2 {
		t.Fatalf("List() returned %d notes; want 2", len(notes))
	}

	if notes[0].Title() != "First" {
		t.Errorf(
			"first note title = %q; want %q",
			notes[0].Title(),
			"First",
		)
	}

	if notes[1].Title() != "Second" {
		t.Errorf(
			"second note title = %q; want %q",
			notes[1].Title(),
			"Second",
		)
	}
}

func TestServiceGetReturnsNote(t *testing.T) {
	savedNote, err := Restore(
		1,
		"Found note",
		"Service can find this note",
	)
	if err != nil {
		t.Fatalf("Restore() returned error: %v", err)
	}

	repository := &fakeRepository{
		notes: []*Note{savedNote},
	}
	service := NewService(repository)

	foundNote, err := service.Get(
		context.Background(),
		1,
	)
	if err != nil {
		t.Fatalf("Get() returned error: %v", err)
	}

	if foundNote.ID() != 1 {
		t.Errorf(
			"Get() ID = %d; want 1",
			foundNote.ID(),
		)
	}
}

func TestServiceGetReturnsNotFound(t *testing.T) {
	repository := &fakeRepository{}
	service := NewService(repository)

	foundNote, err := service.Get(
		context.Background(),
		999,
	)

	if !errors.Is(err, ErrNotFound) {
		t.Errorf(
			"Get() error = %v; want ErrNotFound",
			err,
		)
	}

	if foundNote != nil {
		t.Errorf("Get() note = %v; want nil", foundNote)
	}
}

func TestServiceDeleteRemovesNote(t *testing.T) {
	savedNote, err := Restore(
		1,
		"Delete me",
		"This note will be deleted",
	)
	if err != nil {
		t.Fatalf("Restore() returned error: %v", err)
	}

	repository := &fakeRepository{
		notes: []*Note{savedNote},
	}
	service := NewService(repository)

	err = service.Delete(
		context.Background(),
		1,
	)
	if err != nil {
		t.Fatalf("Delete() returned error: %v", err)
	}

	if len(repository.notes) != 0 {
		t.Errorf(
			"repository contains %d notes; want 0",
			len(repository.notes),
		)
	}
}

func TestServiceDeleteReturnsNotFound(t *testing.T) {
	repository := &fakeRepository{}
	service := NewService(repository)

	err := service.Delete(
		context.Background(),
		999,
	)

	if !errors.Is(err, ErrNotFound) {
		t.Errorf(
			"Delete() error = %v; want ErrNotFound",
			err,
		)
	}
}

func TestServiceUpdateChangesOnlyTitle(t *testing.T) {
	savedNote, err := Restore(
		1,
		"Old title",
		"Original content",
	)
	if err != nil {
		t.Fatalf("Restore() returned error: %v", err)
	}

	repository := &fakeRepository{
		notes: []*Note{savedNote},
	}
	service := NewService(repository)

	newTitle := "New title"

	updatedNote, err := service.Update(
		context.Background(),
		1,
		&newTitle,
		nil,
	)
	if err != nil {
		t.Fatalf("Update() returned error: %v", err)
	}

	if updatedNote.Title() != "New title" {
		t.Errorf(
			"updated title = %q; want %q",
			updatedNote.Title(),
			"New title",
		)
	}

	if updatedNote.Content() != "Original content" {
		t.Errorf(
			"updated content = %q; want %q",
			updatedNote.Content(),
			"Original content",
		)
	}
}

func TestServiceUpdateChangesOnlyContent(t *testing.T) {
	savedNote, err := Restore(
		1,
		"Original title",
		"Old content",
	)
	if err != nil {
		t.Fatalf("Restore() returned error: %v", err)
	}

	repository := &fakeRepository{
		notes: []*Note{savedNote},
	}
	service := NewService(repository)

	newContent := "New content"

	updatedNote, err := service.Update(
		context.Background(),
		1,
		nil,
		&newContent,
	)
	if err != nil {
		t.Fatalf("Update() returned error: %v", err)
	}

	if updatedNote.Title() != "Original title" {
		t.Errorf(
			"updated title = %q; want %q",
			updatedNote.Title(),
			"Original title",
		)
	}

	if updatedNote.Content() != "New content" {
		t.Errorf(
			"updated content = %q; want %q",
			updatedNote.Content(),
			"New content",
		)
	}
}

func TestServiceUpdateRejectsNoFields(t *testing.T) {
	repository := &fakeRepository{}
	service := NewService(repository)

	updatedNote, err := service.Update(
		context.Background(),
		1,
		nil,
		nil,
	)

	if !errors.Is(err, ErrNoFieldsToUpdate) {
		t.Errorf(
			"Update() error = %v; want ErrNoFieldsToUpdate",
			err,
		)
	}

	if updatedNote != nil {
		t.Errorf(
			"Update() note = %v; want nil",
			updatedNote,
		)
	}
}

func TestServiceUpdateRejectsEmptyTitle(t *testing.T) {
	savedNote, err := Restore(
		1,
		"Original title",
		"Original content",
	)
	if err != nil {
		t.Fatalf("Restore() returned error: %v", err)
	}

	repository := &fakeRepository{
		notes: []*Note{savedNote},
	}
	service := NewService(repository)

	emptyTitle := ""

	updatedNote, err := service.Update(
		context.Background(),
		1,
		&emptyTitle,
		nil,
	)

	if !errors.Is(err, ErrTitleRequired) {
		t.Errorf(
			"Update() error = %v; want ErrTitleRequired",
			err,
		)
	}

	if updatedNote != nil {
		t.Errorf(
			"Update() note = %v; want nil",
			updatedNote,
		)
	}

	if repository.notes[0].Title() != "Original title" {
		t.Errorf(
			"stored title = %q; want unchanged title",
			repository.notes[0].Title(),
		)
	}
}
