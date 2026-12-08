package handler

import (
	"errors"
	"net/http"
	"strconv"

	"notes-api/internal/platform/apperror"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// bindJSON reads and validates the request body into dst. When it returns
// false the error has been recorded and the handler should just return.
func bindJSON(c *gin.Context, dst any) bool {
	err := c.ShouldBindJSON(dst)
	if err == nil {
		return true
	}

	// Validation errors keep their field information. Anything else means
	// the body was not usable JSON.
	var validationErrs validator.ValidationErrors
	var tooLarge *http.MaxBytesError

	switch {
	case errors.As(err, &tooLarge):
		err = apperror.New(http.StatusRequestEntityTooLarge, "BODY_TOO_LARGE", "Request body is too large")
	case !errors.As(err, &validationErrs):
		err = apperror.BadRequest("INVALID_REQUEST", "Invalid request body")
	}

	c.Error(err)

	return false
}

// noteID reads the :id path parameter, following the same rule as bindJSON.
func noteID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.Error(apperror.BadRequest("INVALID_ID", "Invalid note ID"))
		return 0, false
	}

	return uint(id), true
}
