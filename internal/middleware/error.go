package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"notes-api/internal/platform/apperror"
	"notes-api/internal/service"
	"notes-api/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// ErrorMiddleware is the one place where errors become HTTP responses.
// Handlers and other middleware only call c.Error(err) and return.
func ErrorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}

		status, body := toResponse(c.Errors.Last().Err)
		c.JSON(status, body)
	}
}

func toResponse(err error) (int, response.ErrorResponse) {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		details := make([]response.ValidationDetails, 0, len(validationErrs))

		for _, fieldErr := range validationErrs {
			details = append(details, response.ValidationDetails{
				Field:   jsonName(fieldErr.Field()),
				Message: validationMessage(fieldErr),
			})
		}

		return validationFailed(details...)
	}

	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		return failure(appErr.StatusCode, appErr.Code, appErr.Message)
	}

	switch {
	case errors.Is(err, service.ErrInvalidTitle):
		return validationFailed(response.ValidationDetails{Field: "title", Message: err.Error()})
	case errors.Is(err, service.ErrInvalidSort):
		return validationFailed(response.ValidationDetails{Field: "sort", Message: err.Error()})
	case errors.Is(err, service.ErrInvalidOrder):
		return validationFailed(response.ValidationDetails{Field: "order", Message: err.Error()})
	case errors.Is(err, service.ErrInvalidPassword):
		return validationFailed(response.ValidationDetails{Field: "password", Message: err.Error()})
	case errors.Is(err, service.ErrInvalidInput):
		return failure(http.StatusBadRequest, "INVALID_INPUT", "Invalid input")
	case errors.Is(err, service.ErrInvalidCreds):
		return failure(http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")
	case errors.Is(err, service.ErrInvalidRefresh):
		return failure(http.StatusUnauthorized, "INVALID_REFRESH_TOKEN", "Invalid or expired refresh token")
	case errors.Is(err, service.ErrForbidden):
		return failure(http.StatusForbidden, "FORBIDDEN", "You don't have permission to access this resource")
	case errors.Is(err, service.ErrEmailExists):
		return failure(http.StatusConflict, "EMAIL_EXISTS", "Email already registered")
	// The specific case must come before the general ErrNotFound one.
	case errors.Is(err, service.ErrNoteNotFound):
		return failure(http.StatusNotFound, "NOTE_NOT_FOUND", "Note not found")
	case errors.Is(err, apperror.ErrNotFound):
		return failure(http.StatusNotFound, "NOT_FOUND", "Resource not found")
	default:
		// Never send the real error to the client; Gin's logger records it.
		return internalError()
	}
}

// jsonName turns a Go field name into its JSON name. All request fields but
// one are single words, where lower-casing is enough.
func jsonName(field string) string {
	if field == "RefreshToken" {
		return "refresh_token"
	}

	return strings.ToLower(field)
}

func failure(status int, code, message string) (int, response.ErrorResponse) {
	return status, response.ErrorResponse{Message: message, Error: code}
}

func internalError() (int, response.ErrorResponse) {
	return failure(http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
}

func validationFailed(details ...response.ValidationDetails) (int, response.ErrorResponse) {
	status, body := failure(http.StatusBadRequest, "VALIDATION_ERROR", "Validation failed")
	body.Details = details

	return status, body
}

func validationMessage(fieldErr validator.FieldError) string {
	switch fieldErr.Tag() {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email address"
	case "min":
		return fmt.Sprintf("must be at least %s characters", fieldErr.Param())
	case "max":
		return fmt.Sprintf("must be at most %s characters", fieldErr.Param())
	case "oneof":
		return "must be one of: " + fieldErr.Param()
	default:
		return "is invalid"
	}
}
