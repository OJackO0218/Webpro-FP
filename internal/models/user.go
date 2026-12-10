// Package models defines Go structs matching the MySQL database tables.
//
// File: user.go
// Purpose: Data model for the users table.
// Owner: Hussein (schema/models), Athar (public response DTOs)
// Expected: Keep struct fields aligned with migrations/000001_init.up.sql.
package models

import "time"

type User struct {
	ID           uint64    `db:"id" json:"id"`
	Username     string    `db:"username" json:"username"`
	Email        string    `db:"email" json:"email"`
	PasswordHash string    `db:"password_hash" json:"-"` // NEVER expose to any client; omit from DTOs.
	Role         string    `db:"role" json:"role"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}
