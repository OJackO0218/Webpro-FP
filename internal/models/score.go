// File: score.go
// Purpose: Data model for the scores table.
// Owner: Hussein (schema/models), Nella (scoring service)
// Expected: Keep struct fields aligned with migrations/000001_init.up.sql.
package models

import "time"

type Score struct {
	ID        uint64    `db:"id" json:"id"`
	UserID    uint64    `db:"user_id" json:"user_id"`
	SessionID uint64    `db:"session_id" json:"session_id"`
	Mode      string    `db:"mode" json:"mode"`
	Points    int       `db:"points" json:"points"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}
