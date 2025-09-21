// note_controller.go
// This file defines the controller layer for Notes.
// The controller handles HTTP requests, validates input, and calls the service layer.
// It is responsible for sending responses back to the client.

package controller

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"notesapi/domain/services"
	"notesapi/domain/dtos"
)

// NoteController handles HTTP requests for notes.
type NoteController struct {
	service services.NoteService // Service for business logic
}

// NewNoteController creates a new NoteController with the given service.
func NewNoteController(service services.NoteService) *NoteController {
	return &NoteController{service: service}
}

// RegisterRoutes registers note-related routes with the Gin router.
func (c *NoteController) RegisterRoutes(r *gin.Engine) {
	notes := r.Group("/notes")
	{
		notes.GET("", c.GetAllNotes)
		notes.POST("", c.CreateNote)
		notes.GET(":id", c.GetNoteByID)
		notes.DELETE(":id", c.DeleteNote)
	}
}

// GetAllNotes handles GET /notes requests.
func (c *NoteController) GetAllNotes(ctx *gin.Context) {
	// Handle GET /notes: Retrieve all notes.
	notes, err := c.service.GetAllNotes(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch notes"})
		return
	}

	// Convert to response DTOs
	var resp []dtos.NoteResponseDTO
	for _, n := range notes {
		resp = append(resp, dtos.NoteResponseDTO{
			ID:        n.ID,
			UserID:    n.UserID,
			Content:   n.Content,
			CreatedAt: n.CreatedAt,
		})
	}
	ctx.JSON(http.StatusOK, resp)
}

// CreateNote handles POST /notes requests.
func (c *NoteController) CreateNote(ctx *gin.Context) {
	// Handle POST /notes: Create a new note.
	var req dtos.CreateNoteRequestDTO
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	id, err := c.service.CreateNote(ctx.Request.Context(), req.UserID, req.Content)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create note"})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"id": id})
}

// GetNoteByID handles GET /notes/:id requests.
func (c *NoteController) GetNoteByID(ctx *gin.Context) {
	// Handle GET /notes/:id: Retrieve a note by its ID.
	id := ctx.Param("id")
	note, err := c.service.GetNoteByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Note not found"})
		return
	}
	resp := dtos.NoteResponseDTO{
		ID:        note.ID,
		UserID:    note.UserID,
		Content:   note.Content,
		CreatedAt: note.CreatedAt,
	}
	ctx.JSON(http.StatusOK, resp)
}

// DeleteNote handles DELETE /notes/:id requests.
func (c *NoteController) DeleteNote(ctx *gin.Context) {
	// Handle DELETE /notes/:id: Delete a note by its ID.
	id := ctx.Param("id")
	err := c.service.DeleteNote(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete note"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Note deleted"})
}
