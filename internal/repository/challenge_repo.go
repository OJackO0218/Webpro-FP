// File: challenge_repo.go
// Purpose: Data access layer for the challenges table (raw SQL with ? placeholders).
// Owner: Hussein
// Expected: Implement daily lookup and admin CRUD queries using parameterized SQL.
package repository

import (
	"context"
	"errors"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/jmoiron/sqlx"
)

type ChallengeRepository interface {
	// TODO(Hussein): Define GetByPublishDate, GetByID, List, Create, Update, Delete methods.
}

type MySQLChallengeRepository struct {
	db *sqlx.DB
}

func NewChallengeRepository(db *sqlx.DB) *MySQLChallengeRepository {
	return &MySQLChallengeRepository{db: db}
}

// GetByID fetches a challenge by primary key.
// TODO(Hussein): Implement SELECT ... FROM challenges WHERE id = ?.
func (r *MySQLChallengeRepository) GetByID(_ context.Context, _ uint64) (*models.Challenge, error) {
	return nil, errors.New("not implemented")
}
