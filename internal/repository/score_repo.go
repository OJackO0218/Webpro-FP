// File: score_repo.go
// Purpose: Data access layer for the scores table (raw SQL with ? placeholders).
// Owner: Hussein
// Expected: Implement score insert and leaderboard aggregation queries.
package repository

import (
	"context"
	"errors"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/jmoiron/sqlx"
)

type ScoreRepository interface {
	// TODO(Hussein): Define Create, ListByUserID, GetLeaderboard methods.
}

type MySQLScoreRepository struct {
	db *sqlx.DB
}

func NewScoreRepository(db *sqlx.DB) *MySQLScoreRepository {
	return &MySQLScoreRepository{db: db}
}

// Create records a score entry for a completed session.
// TODO(Hussein): Implement INSERT INTO scores (user_id, session_id, mode, points) VALUES (?, ?, ?, ?).
func (r *MySQLScoreRepository) Create(_ context.Context, _ *models.Score) error {
	return errors.New("not implemented")
}
