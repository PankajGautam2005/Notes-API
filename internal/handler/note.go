package handler

import (
	"net/http"

	"notes-api/internal/service"

	"github.com/gin-gonic/gin"
)

type NoteHandler struct {
	service *service.NoteService
}

func NewNoteHandler(svc *service.NoteService) *NoteHandler {
	return &NoteHandler{
		service: svc,
	}
}

type CreateNoteRequest struct {
	Title    string `json:"title" binding:"required,min=2,max=200"`
	Body     string `json:"body" binding:"max=10000"`
	Priority string `json:"priority" binding:"omitempty,oneof=low medium high"`
}

type UpdateNoteRequest struct {
	Title    string `json:"title" binding:"required,min=2,max=200"`
	Body     string `json:"body" binding:"max=10000"`
	Priority string `json:"priority" binding:"omitempty,oneof=low medium high"`
}

func (h *NoteHandler) Create(c *gin.Context) {
	var req CreateNoteRequest

	if !bindJSON(c, &req) {
		return
	}

	note, err := h.service.Create(
		c.Request.Context(),
		c.GetUint("userID"),
		req.Title,
		req.Body,
		req.Priority,
	)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Note created successfully",
		"data":    note,
	})
}

func (h *NoteHandler) GetAll(c *gin.Context) {
	notes, err := h.service.GetAll(
		c.Request.Context(),
		c.GetUint("userID"),
		c.Query("title"),
		c.Query("sort"),
		c.Query("order"),
	)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    notes,
	})
}

func (h *NoteHandler) GetByID(c *gin.Context) {
	id, ok := noteID(c)
	if !ok {
		return
	}

	note, err := h.service.GetByID(
		c.Request.Context(),
		id,
		c.GetUint("userID"),
	)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    note,
	})
}

func (h *NoteHandler) Update(c *gin.Context) {
	id, ok := noteID(c)
	if !ok {
		return
	}

	var req UpdateNoteRequest

	if !bindJSON(c, &req) {
		return
	}

	note, err := h.service.Update(
		c.Request.Context(),
		id,
		c.GetUint("userID"),
		req.Title,
		req.Body,
		req.Priority,
	)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Note updated successfully",
		"data":    note,
	})
}

func (h *NoteHandler) Delete(c *gin.Context) {
	id, ok := noteID(c)
	if !ok {
		return
	}

	err := h.service.Delete(
		c.Request.Context(),
		id,
		c.GetUint("userID"),
		c.GetString("role"),
	)
	if err != nil {
		c.Error(err)
		return
	}

	// 204 means "done, nothing to return", so there is no response body.
	c.Status(http.StatusNoContent)
}
