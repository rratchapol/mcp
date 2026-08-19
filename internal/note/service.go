package note

import (
	"context"
	"fmt"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) Create(
	ctx context.Context,
	title string,
	content string,
) (*Note, error) {
	newNote, err := New(title, content)
	if err != nil {
		return nil, fmt.Errorf("create note: %w", err)
	}

	savedNote, err := s.repository.Save(ctx, newNote)
	if err != nil {
		return nil, fmt.Errorf("save note: %w", err)
	}

	return savedNote, nil
}

func (s *Service) List(
	ctx context.Context,
) ([]*Note, error) {
	notes, err := s.repository.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}

	return notes, nil
}

func (s *Service) Get(
	ctx context.Context,
	id int64,
) (*Note, error) {
	if id <= 0 {
		return nil, fmt.Errorf(
			"get note: %w",
			ErrIDRequired,
		)
	}

	foundNote, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf(
			"get note %d: %w",
			id,
			err,
		)
	}

	return foundNote, nil
}

func (s *Service) Delete(
	ctx context.Context,
	id int64,
) error {
	if id <= 0 {
		return fmt.Errorf(
			"delete note: %w",
			ErrIDRequired,
		)
	}

	err := s.repository.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf(
			"delete note %d: %w",
			id,
			err,
		)
	}

	return nil
}

func (s *Service) Update(
	ctx context.Context,
	id int64,
	title *string,
	content *string,
) (*Note, error) {
	if id <= 0 {
		return nil, fmt.Errorf(
			"update note: %w",
			ErrIDRequired,
		)
	}

	if title == nil && content == nil {
		return nil, fmt.Errorf(
			"update note: %w",
			ErrNoFieldsToUpdate,
		)
	}

	currentNote, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf(
			"find note %d for update: %w",
			id,
			err,
		)
	}

	updatedNote, err := Restore(
		currentNote.ID(),
		currentNote.Title(),
		currentNote.Content(),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"copy note %d for update: %w",
			id,
			err,
		)
	}

	if title != nil {
		err = updatedNote.Rename(*title)
		if err != nil {
			return nil, fmt.Errorf(
				"update note title: %w",
				err,
			)
		}
	}

	if content != nil {
		err = updatedNote.ChangeContent(*content)
		if err != nil {
			return nil, fmt.Errorf(
				"update note content: %w",
				err,
			)
		}
	}

	savedNote, err := s.repository.Update(
		ctx,
		updatedNote,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"update note %d: %w",
			id,
			err,
		)
	}

	return savedNote, nil
}
