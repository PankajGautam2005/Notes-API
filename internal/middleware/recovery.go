package middleware

import "github.com/gin-gonic/gin"

// Recovery turns a panic into the standard 500 response instead of dropping
// the connection. Gin still logs the panic and its stack trace.
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, _ any) {
		status, body := internalError()
		c.AbortWithStatusJSON(status, body)
	})
}
