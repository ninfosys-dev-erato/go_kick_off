// note_service.go
// This file defines the service layer for Notes.
// The service contains business logic and acts as a bridge between the controller and repository layers.

package services

import (
	"context"
	"time"
	"github.com/google/uuid"
	"notesapi/domain/repository"
)

// NoteService defines the interface for note-related business logic.
type NoteService interface {
	CreateNote(ctx context.Context, userID, content string) (string, error)
	GetAllNotes(ctx context.Context) ([]repository.Note, error)
	GetNoteByID(ctx context.Context, id string) (*repository.Note, error)
	DeleteNote(ctx context.Context, id string) error
}

// noteService is a concrete implementation of NoteService.
type noteService struct {
	repo repository.NoteRepository // Repository for DB operations
}

// NewNoteService creates a new NoteService with the given repository.
func NewNoteService(repo repository.NoteRepository) NoteService {
	return &noteService{repo: repo}
}

// CreateNote creates a new note for a user.
func (s *noteService) CreateNote(ctx context.Context, userID, content string) (string, error) {
	// Generate a new UUID for the note ID.
	id := uuid.New().String()
	createdAt := time.Now().UTC()

	// Create a Note struct to pass to the repository.
	note := &repository.Note{
		ID:        id,
		UserID:    userID,
		Content:   content,
		CreatedAt: createdAt,
	}

	// Call the repository to insert the note.
	err := s.repo.Create(ctx, note)
	if err != nil {
		return "", err
	}
	return id, nil
}

// GetAllNotes retrieves all notes.
func (s *noteService) GetAllNotes(ctx context.Context) ([]repository.Note, error) {
	// Retrieve all notes from the repository.
	notes, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return notes, nil
}

// GetNoteByID retrieves a note by its ID.
func (s *noteService) GetNoteByID(ctx context.Context, id string) (*repository.Note, error) {
	// Retrieve a note by its ID from the repository.
	note, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return note, nil
}

// DeleteNote deletes a note by its ID.
func (s *noteService) DeleteNote(ctx context.Context, id string) error {
	// Delete a note by its ID using the repository.
	return s.repo.Delete(ctx, id)
}
