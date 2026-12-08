package handler

import "github.com/gin-gonic/gin"

func (h *NoteHandler) RegisterRoutes(r *gin.RouterGroup) {
	notes := r.Group("/notes")

	notes.POST("", h.Create)
	notes.GET("", h.GetAll)
	notes.GET("/:id", h.GetByID)
	notes.PUT("/:id", h.Update)
	notes.DELETE("/:id", h.Delete)
}
