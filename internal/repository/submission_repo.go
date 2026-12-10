// File: submission_repo.go
// Purpose: Data access layer for the submissions table (raw SQL with ? placeholders).
// Owner: Hussein
// Expected: Implement create, get by ID (with user ownership check), and list by user.
package repository

import (
	"context"
	"errors"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/jmoiron/sqlx"
)

type SubmissionRepository interface {
	// TODO(Hussein): Define Create, GetByID, ListByUserID, UpdateResult methods.
}

type MySQLSubmissionRepository struct {
	db *sqlx.DB
}

func NewSubmissionRepository(db *sqlx.DB) *MySQLSubmissionRepository {
	return &MySQLSubmissionRepository{db: db}
}

// Create inserts a new submission record.
// TODO(Hussein): Implement INSERT INTO submissions (...) VALUES (...).
func (r *MySQLSubmissionRepository) Create(_ context.Context, _ *models.Submission) error {
	return errors.New("not implemented")
}
