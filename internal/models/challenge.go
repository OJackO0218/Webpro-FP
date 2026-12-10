// File: challenge.go
// Purpose: Data model for the challenges table (Daily Coding Challenge mode).
// Owner: Hussein (schema/models), Athar (response DTOs)
// Expected: Keep struct fields aligned with migrations/000001_init.up.sql.
package models

import "time"

type Challenge struct {
	ID          uint64    `db:"id" json:"id"`
	Title       string    `db:"title" json:"title"`
	Description string    `db:"description" json:"description"`
	Difficulty  string    `db:"difficulty" json:"difficulty"`
	PublishDate time.Time `db:"publish_date" json:"publish_date"`
	StarterCode string    `db:"starter_code" json:"starter_code"`
	CreatedBy   uint64    `db:"created_by" json:"created_by"`
}
