// File: game_session_repo.go
// Purpose: Data access layer for the game_sessions table (raw SQL with ? placeholders).
// Owner: Hussein
// Expected: Implement session start/finish/lookup queries using parameterized SQL.
package repository

import (
	"context"
	"errors"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/jmoiron/sqlx"
)

type GameSessionRepository interface {
	// TODO(Hussein): Define Create, GetByID, MarkFinished methods.
}

type MySQLGameSessionRepository struct {
	db *sqlx.DB
}

func NewGameSessionRepository(db *sqlx.DB) *MySQLGameSessionRepository {
	return &MySQLGameSessionRepository{db: db}
}

// Create starts a new game session row.
// TODO(Hussein): Implement INSERT INTO game_sessions (user_id, mode) VALUES (?, ?).
func (r *MySQLGameSessionRepository) Create(_ context.Context, _ *models.GameSession) error {
	return errors.New("not implemented")
}
