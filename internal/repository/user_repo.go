// Package repository provides MySQL data-access interfaces and implementations using sqlx.
//
// File: user_repo.go
// Purpose: Data access layer for the users table (raw SQL with ? placeholders).
// Owner: Hussein (CRUD), Nella (auth queries wired for register/login)
// Expected: Implement CRUD and lookup queries using parameterized SQL.
package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

var (
	ErrNotFound       = errors.New("record not found")
	ErrDuplicateEntry = errors.New("duplicate entry")
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id uint64) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByUsername(ctx context.Context, username string) (*models.User, error)
	List(ctx context.Context) ([]models.User, error)
	UpdateRole(ctx context.Context, id uint64, role string) error
}

type MySQLUserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *MySQLUserRepository {
	return &MySQLUserRepository{db: db}
}

// Create inserts a new user row and populates user.ID.
func (r *MySQLUserRepository) Create(ctx context.Context, user *models.User) error {
	const query = `
		INSERT INTO users (username, email, password_hash, role)
		VALUES (?, ?, ?, ?)
	`
	res, err := r.db.ExecContext(ctx, query, user.Username, user.Email, user.PasswordHash, user.Role)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return ErrDuplicateEntry
		}
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = uint64(id)
	return nil
}

// GetByID fetches a user by primary key.
func (r *MySQLUserRepository) GetByID(ctx context.Context, id uint64) (*models.User, error) {
	const query = `
		SELECT id, username, email, password_hash, role, created_at
		FROM users
		WHERE id = ?
	`
	var u models.User
	if err := r.db.GetContext(ctx, &u, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

// GetByEmail fetches a user by unique email address.
func (r *MySQLUserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	const query = `
		SELECT id, username, email, password_hash, role, created_at
		FROM users
		WHERE email = ?
	`
	var u models.User
	if err := r.db.GetContext(ctx, &u, query, email); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

// GetByUsername fetches a user by unique username.
func (r *MySQLUserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	const query = `
		SELECT id, username, email, password_hash, role, created_at
		FROM users
		WHERE username = ?
	`
	var u models.User
	if err := r.db.GetContext(ctx, &u, query, username); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

// List returns all users ordered by ID.
func (r *MySQLUserRepository) List(ctx context.Context) ([]models.User, error) {
	const query = `
		SELECT id, username, email, password_hash, role, created_at
		FROM users
		ORDER BY id ASC
	`
	var users []models.User
	if err := r.db.SelectContext(ctx, &users, query); err != nil {
		return nil, err
	}
	return users, nil
}

// UpdateRole updates a user's role ('user' or 'admin').
func (r *MySQLUserRepository) UpdateRole(ctx context.Context, id uint64, role string) error {
	const query = `
		UPDATE users
		SET role = ?
		WHERE id = ?
	`
	res, err := r.db.ExecContext(ctx, query, role, id)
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
