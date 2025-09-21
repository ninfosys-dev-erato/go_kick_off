// note.go
// This file defines Data Transfer Objects (DTOs) for the Notes API.
// DTOs are used to structure the data for requests and responses between the client and server.
// They help keep the API contract clear and separate from the database models.

package dtos

import "time"

// NoteResponseDTO represents the data sent back to the client for a note.
type NoteResponseDTO struct {
	ID        string    `json:"id"`         // Unique identifier for the note (UUID)
	UserID    string    `json:"user_id"`    // ID of the user who owns the note (UUID)
	Content   string    `json:"content"`    // The content of the note
	CreatedAt time.Time `json:"created_at"` // Timestamp when the note was created
}

// CreateNoteRequestDTO represents the data expected from the client when creating a new note.
type CreateNoteRequestDTO struct {
	UserID  string `json:"user_id" binding:"required,uuid"` // ID of the user creating the note (UUID)
	Content string `json:"content" binding:"required"`      // The content of the note
}

// UpdateNoteRequestDTO represents the data expected from the client when updating a note.
type UpdateNoteRequestDTO struct {
	Content string `json:"content" binding:"required"` // The new content for the note
}
