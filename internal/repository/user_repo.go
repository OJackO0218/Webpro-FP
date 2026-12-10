// Package repository provides MySQL data-access interfaces and implementations using sqlx.
//
// File: user_repo.go
// Purpose: Data access layer for the users table (raw SQL with ? placeholders).
// Owner: Hussein
// Expected: Implement CRUD and lookup queries using parameterized SQL.
package repository

import (
	"context"
	"errors"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/jmoiron/sqlx"
)

type UserRepository interface {
	// TODO(Hussein): Define Create, GetByID, GetByEmail, GetByUsername, List, UpdateRole methods.
}

type MySQLUserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *MySQLUserRepository {
	return &MySQLUserRepository{db: db}
}

// Create inserts a new user row.
// TODO(Hussein): Implement INSERT INTO users (...) VALUES (?, ?, ?, ?).
func (r *MySQLUserRepository) Create(_ context.Context, _ *models.User) error {
	return errors.New("not implemented")
}
