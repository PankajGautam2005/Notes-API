package middleware

import (
	"net/http"

	"notes-api/internal/platform/apperror"

	"github.com/gin-gonic/gin"
)

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")

		for _, allowedRole := range allowedRoles {
			if role == allowedRole {
				c.Next()
				return
			}
		}

		c.Error(apperror.New(http.StatusForbidden, "FORBIDDEN",
			"You don't have permission to access this resource"))
		c.Abort()
	}
}
