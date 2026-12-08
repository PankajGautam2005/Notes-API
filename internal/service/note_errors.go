package service

import "errors"

var (
	ErrNoteNotFound = errors.New("note not found")
	ErrForbidden    = errors.New("not the owner of this note")
	ErrInvalidTitle = errors.New("must be at least 2 characters")
	ErrInvalidSort  = errors.New("must be one of: created_at updated_at title")
	ErrInvalidOrder = errors.New("must be one of: asc desc")
)
