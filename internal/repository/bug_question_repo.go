// File: bug_question_repo.go
// Purpose: Data access layer for the bug_questions table (raw SQL with ? placeholders).
// Owner: Hussein
// Expected: Implement list, get by ID, and admin CRUD queries using parameterized SQL.
package repository

import (
	"context"
	"errors"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/jmoiron/sqlx"
)

type BugQuestionRepository interface {
	// TODO(Hussein): Define List, GetByID, Create, Update, Delete methods.
}

type MySQLBugQuestionRepository struct {
	db *sqlx.DB
}

func NewBugQuestionRepository(db *sqlx.DB) *MySQLBugQuestionRepository {
	return &MySQLBugQuestionRepository{db: db}
}

// List returns bug bounty questions.
// TODO(Hussein): Implement SELECT ... FROM bug_questions.
func (r *MySQLBugQuestionRepository) List(_ context.Context) ([]models.BugQuestion, error) {
	return nil, errors.New("not implemented")
}
