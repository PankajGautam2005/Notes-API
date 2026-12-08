package apperror

import (
	"errors"
	"net/http"
)

// ErrNotFound means the requested record does not exist.
var ErrNotFound = errors.New("resource not found")

// AppError is an error that already knows how to be shown to the client.
type AppError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *AppError) Error() string {
	return e.Message
}

// New builds an AppError.
func New(statusCode int, code, message string) *AppError {
	return &AppError{StatusCode: statusCode, Code: code, Message: message}
}

// BadRequest builds a 400 AppError.
func BadRequest(code, message string) *AppError {
	return New(http.StatusBadRequest, code, message)
}
