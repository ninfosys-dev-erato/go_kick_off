// note_repository.go
// This file defines the repository layer for Notes.
// The repository is responsible for all database interactions related to notes (CRUD operations).
// It abstracts the database logic from the rest of the application.

package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Note represents the database model for a note.
type Note struct {
	ID        string    // Unique identifier (UUID)
	UserID    string    // User who owns the note (UUID)
	Content   string    // Note content
	CreatedAt time.Time // Creation timestamp
}

// NoteRepository defines the interface for note database operations.
type NoteRepository interface {
	Create(ctx context.Context, note *Note) error
	GetAll(ctx context.Context) ([]Note, error)
	GetByID(ctx context.Context, id string) (*Note, error)
	Delete(ctx context.Context, id string) error
}

// noteRepository is a concrete implementation of NoteRepository using pgx.
type noteRepository struct {
	db *pgxpool.Pool // Connection pool to the database
}

// NewNoteRepository creates a new NoteRepository with the given pgx pool.
func NewNoteRepository(db *pgxpool.Pool) NoteRepository {
	return &noteRepository{db: db}
}

// Create inserts a new note into the database.
func (r *noteRepository) Create(ctx context.Context, note *Note) error {
	// Insert a new note into the notes table.
	// Uses parameterized query to prevent SQL injection.
	query := `INSERT INTO notes (id, user_id, content, created_at) VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(ctx, query, note.ID, note.UserID, note.Content, note.CreatedAt)
	if err != nil {
		// Return error if insert fails
		return err
	}
	return nil
}

// GetAll retrieves all notes from the database.
func (r *noteRepository) GetAll(ctx context.Context) ([]Note, error) {
	// Retrieve all notes from the notes table.
	query := `SELECT id, user_id, content, created_at FROM notes`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		note := Note{}
		err := rows.Scan(&note.ID, &note.UserID, &note.Content, &note.CreatedAt)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	return notes, nil
}

// GetByID retrieves a note by its ID.
func (r *noteRepository) GetByID(ctx context.Context, id string) (*Note, error) {
	// Retrieve a single note by its ID.
	query := `SELECT id, user_id, content, created_at FROM notes WHERE id = $1`
	note := Note{}
	err := r.db.QueryRow(ctx, query, id).Scan(&note.ID, &note.UserID, &note.Content, &note.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &note, nil
}

// Delete removes a note by its ID.
func (r *noteRepository) Delete(ctx context.Context, id string) error {
	// Delete a note by its ID.
	query := `DELETE FROM notes WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	return nil
}
