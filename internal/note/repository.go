package note

import "context"

type Repository interface {
	Save(
		ctx context.Context,
		newNote *Note,
	) (*Note, error)

	FindAll(
		ctx context.Context,
	) ([]*Note, error)

	FindByID(
		ctx context.Context,
		id int64,
	) (*Note, error)

	Delete(
		ctx context.Context,
		id int64,
	) error

	Update(
		ctx context.Context,
		updatedNote *Note,
	) (*Note, error)
}
