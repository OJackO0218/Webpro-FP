// File: score_repo.go
// Purpose: Data access layer for the scores table (raw SQL with ? placeholders).
// Owner: Hussein
// Expected: Implement score insert and leaderboard aggregation queries.
package repository

import (
	"context"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/jmoiron/sqlx"
)

type LeaderboardEntry struct {
	Rank        int    `db:"rank" json:"rank"`
	UserID      uint64 `db:"user_id" json:"user_id"`
	Username    string `db:"username" json:"username"`
	TotalPoints int    `db:"total_points" json:"total_points"`
}

type ScoreRepository interface {
	Create(ctx context.Context, score *models.Score) error
	ListByUserID(ctx context.Context, userID uint64) ([]models.Score, error)
	GetLeaderboard(ctx context.Context, mode string) ([]LeaderboardEntry, error)
}

type MySQLScoreRepository struct {
	db *sqlx.DB
}

func NewScoreRepository(db *sqlx.DB) *MySQLScoreRepository {
	return &MySQLScoreRepository{db: db}
}

func (r *MySQLScoreRepository) Create(ctx context.Context, score *models.Score) error {
	const query = `
		INSERT INTO scores (user_id, session_id, mode, points)
		VALUES (?, ?, ?, ?)
	`
	res, err := r.db.ExecContext(ctx, query, score.UserID, score.SessionID, score.Mode, score.Points)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	score.ID = uint64(id)
	return nil
}

func (r *MySQLScoreRepository) ListByUserID(ctx context.Context, userID uint64) ([]models.Score, error) {
	const query = `
		SELECT id, user_id, session_id, mode, points, created_at
		FROM scores
		WHERE user_id = ?
		ORDER BY created_at DESC, id DESC
	`
	var list []models.Score
	if err := r.db.SelectContext(ctx, &list, query, userID); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *MySQLScoreRepository) GetLeaderboard(ctx context.Context, mode string) ([]LeaderboardEntry, error) {
	query := `
		SELECT
			u.id AS user_id,
			u.username AS username,
			COALESCE(SUM(s.points), 0) AS total_points
		FROM users u
		JOIN scores s ON s.user_id = u.id
	`
	var args []any
	if mode != "" {
		query += ` WHERE s.mode = ?`
		args = append(args, mode)
	}
	query += `
		GROUP BY u.id, u.username
		ORDER BY total_points DESC, u.id ASC
	`

	var rows []LeaderboardEntry
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].Rank = i + 1
	}
	return rows, nil
}
