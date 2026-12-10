// File: game_session.go
// Purpose: Data model for the game_sessions table.
// Owner: Hussein (schema/models), Nella (game services)
// Expected: Keep struct fields aligned with migrations/000001_init.up.sql.
package models

import "time"

type GameSession struct {
	ID         uint64     `db:"id" json:"id"`
	UserID     uint64     `db:"user_id" json:"user_id"`
	Mode       string     `db:"mode" json:"mode"`
	StartedAt  time.Time  `db:"started_at" json:"started_at"`
	FinishedAt *time.Time `db:"finished_at" json:"finished_at,omitempty"`
}
