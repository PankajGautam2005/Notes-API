package middleware

import (
	"net/http"
	"strings"

	"notes-api/internal/platform/apperror"
	"notes-api/internal/platform/token"

	"github.com/gin-gonic/gin"
)

// AuthRequired lets a request through only with a valid Bearer token, and
// stores the caller's ID and role in the Gin context.
func AuthRequired(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") ||
			strings.TrimSpace(parts[1]) == "" {

			unauthorized(c, "Missing or invalid authorization header")
			return
		}

		claims, err := token.Validate(
			strings.TrimSpace(parts[1]),
			secret,
		)

		if err != nil {
			unauthorized(c, "Invalid or expired token")
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)

		c.Next()
	}
}

// unauthorized stops the request; ErrorMiddleware writes the response.
func unauthorized(c *gin.Context, message string) {
	c.Error(apperror.New(http.StatusUnauthorized, "UNAUTHORIZED", message))
	c.Abort()
}
