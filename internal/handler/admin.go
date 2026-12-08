package handler

import (
	"net/http"

	"notes-api/internal/service"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	service *service.AuthService
}

func NewAdminHandler(svc *service.AuthService) *AdminHandler {
	return &AdminHandler{service: svc}
}

// RegisterRoutes expects a group that already requires the admin role.
func (h *AdminHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/dashboard", h.Dashboard)
	r.GET("/users", h.ListUsers)
}

func (h *AdminHandler) Dashboard(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Welcome to admin dashboard",
		"user_id": c.GetUint("userID"),
		"role":    c.GetString("role"),
	})
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	users, err := h.service.ListUsers(c.Request.Context())
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    users,
	})
}
