package repository

import (
	"errors"

	"notes-api/internal/platform/apperror"
)

// ErrNotFound means no matching row exists. Services check for this error,
// so they do not need to know that GORM is used underneath.
var ErrNotFound = apperror.ErrNotFound

// ErrDuplicate means a unique value, such as an email, is already taken.
var ErrDuplicate = errors.New("duplicate record")
