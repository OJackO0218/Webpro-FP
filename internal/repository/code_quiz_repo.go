// File: code_quiz_repo.go
// Purpose: Data access layer for the code_quizzes table (raw SQL with ? placeholders).
// Owner: Hussein
// Expected: Implement list, get by ID, and admin CRUD queries using parameterized SQL.
package repository

import (
	"context"
	"errors"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/jmoiron/sqlx"
)

type CodeQuizRepository interface {
	// TODO(Hussein): Define List, GetByID, Create, Update, Delete methods.
}

type MySQLCodeQuizRepository struct {
	db *sqlx.DB
}

func NewCodeQuizRepository(db *sqlx.DB) *MySQLCodeQuizRepository {
	return &MySQLCodeQuizRepository{db: db}
}

// List returns code quizzes.
// TODO(Hussein): Implement SELECT ... FROM code_quizzes.
func (r *MySQLCodeQuizRepository) List(_ context.Context) ([]models.CodeQuiz, error) {
	return nil, errors.New("not implemented")
}
