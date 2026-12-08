package handler

import "github.com/gin-gonic/gin"

// RegisterRoutes adds the routes that need no access token. loginGuards run
// before login only.
func (h *AuthHandler) RegisterRoutes(r *gin.RouterGroup, loginGuards ...gin.HandlerFunc) {
	auth := r.Group("/auth")

	auth.POST("/register", h.Register)
	auth.POST("/login", append(loginGuards, h.Login)...)
	auth.POST("/refresh", h.Refresh)
	auth.POST("/logout", h.Logout)
}

// RegisterProtectedRoutes adds the routes for a logged-in user.
func (h *AuthHandler) RegisterProtectedRoutes(r *gin.RouterGroup) {
	r.GET("/auth/me", h.Me)
}
