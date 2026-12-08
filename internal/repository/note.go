package repository

import (
	"context"

	"notes-api/internal/model"
)

// NoteQuery filters and orders a note listing.
type NoteQuery struct {
	Title  string // empty means no title filter
	SortBy string // a column name; the service only passes allow-listed ones
	Desc   bool
}

type NoteRepository interface {
	Create(ctx context.Context, note *model.Note) error

	// GetByID ignores ownership. The caller must check the owner before
	// showing or changing anything.
	GetByID(ctx context.Context, noteID uint) (*model.Note, error)

	GetByIDForUser(ctx context.Context, noteID, userID uint) (*model.Note, error)

	GetAllByUser(ctx context.Context, userID uint, query NoteQuery) ([]model.Note, error)

	UpdateForUser(ctx context.Context, note *model.Note, userID uint) error

	DeleteForUser(ctx context.Context, noteID, userID uint) error
}
