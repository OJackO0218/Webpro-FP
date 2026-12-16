// File: game_session_repo.go
// Purpose: Data access layer for the game_sessions table (raw SQL with ? placeholders).
// Owner: Hussein
// Expected: Implement session start/finish/lookup queries using parameterized SQL.
package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/jmoiron/sqlx"
)

type GameSessionRepository interface {
	Create(ctx context.Context, session *models.GameSession) error
	GetByID(ctx context.Context, id uint64) (*models.GameSession, error)
	MarkFinished(ctx context.Context, id uint64) error
}

type MySQLGameSessionRepository struct {
	db *sqlx.DB
}

func NewGameSessionRepository(db *sqlx.DB) *MySQLGameSessionRepository {
	return &MySQLGameSessionRepository{db: db}
}

func (r *MySQLGameSessionRepository) Create(ctx context.Context, session *models.GameSession) error {
	const query = `
		INSERT INTO game_sessions (user_id, mode)
		VALUES (?, ?)
	`
	res, err := r.db.ExecContext(ctx, query, session.UserID, session.Mode)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	session.ID = uint64(id)
	return nil
}

func (r *MySQLGameSessionRepository) GetByID(ctx context.Context, id uint64) (*models.GameSession, error) {
	const query = `
		SELECT id, user_id, mode, started_at, finished_at
		FROM game_sessions
		WHERE id = ?
	`
	var s models.GameSession
	if err := r.db.GetContext(ctx, &s, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}

func (r *MySQLGameSessionRepository) MarkFinished(ctx context.Context, id uint64) error {
	const query = `
		UPDATE game_sessions
		SET finished_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
