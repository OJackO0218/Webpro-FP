// File: challenge_repo.go
// Purpose: Data access layer for the challenges table (raw SQL with ? placeholders).
// Owner: Hussein
// Expected: Implement daily lookup and admin CRUD queries using parameterized SQL.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/jmoiron/sqlx"
)

type ChallengeRepository interface {
	GetByPublishDate(ctx context.Context, publishDate time.Time) (*models.Challenge, error)
	GetByID(ctx context.Context, id uint64) (*models.Challenge, error)
	List(ctx context.Context) ([]models.Challenge, error)
	Create(ctx context.Context, challenge *models.Challenge) error
	Update(ctx context.Context, challenge *models.Challenge) error
	Delete(ctx context.Context, id uint64) error
}

type MySQLChallengeRepository struct {
	db *sqlx.DB
}

func NewChallengeRepository(db *sqlx.DB) *MySQLChallengeRepository {
	return &MySQLChallengeRepository{db: db}
}

func (r *MySQLChallengeRepository) GetByPublishDate(ctx context.Context, publishDate time.Time) (*models.Challenge, error) {
	const query = `
		SELECT id, title, description, difficulty, publish_date, starter_code, created_by
		FROM challenges
		WHERE publish_date = ?
	`
	var c models.Challenge
	if err := r.db.GetContext(ctx, &c, query, publishDate.Format("2006-01-02")); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *MySQLChallengeRepository) GetByID(ctx context.Context, id uint64) (*models.Challenge, error) {
	const query = `
		SELECT id, title, description, difficulty, publish_date, starter_code, created_by
		FROM challenges
		WHERE id = ?
	`
	var c models.Challenge
	if err := r.db.GetContext(ctx, &c, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *MySQLChallengeRepository) List(ctx context.Context) ([]models.Challenge, error) {
	const query = `
		SELECT id, title, description, difficulty, publish_date, starter_code, created_by
		FROM challenges
		ORDER BY publish_date DESC, id DESC
	`
	var list []models.Challenge
	if err := r.db.SelectContext(ctx, &list, query); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *MySQLChallengeRepository) Create(ctx context.Context, challenge *models.Challenge) error {
	const query = `
		INSERT INTO challenges (title, description, difficulty, publish_date, starter_code, created_by)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	res, err := r.db.ExecContext(
		ctx,
		query,
		challenge.Title,
		challenge.Description,
		challenge.Difficulty,
		challenge.PublishDate.Format("2006-01-02"),
		challenge.StarterCode,
		challenge.CreatedBy,
	)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	challenge.ID = uint64(id)
	return nil
}

func (r *MySQLChallengeRepository) Update(ctx context.Context, challenge *models.Challenge) error {
	const query = `
		UPDATE challenges
		SET title = ?, description = ?, difficulty = ?, publish_date = ?, starter_code = ?
		WHERE id = ?
	`
	res, err := r.db.ExecContext(
		ctx,
		query,
		challenge.Title,
		challenge.Description,
		challenge.Difficulty,
		challenge.PublishDate.Format("2006-01-02"),
		challenge.StarterCode,
		challenge.ID,
	)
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

func (r *MySQLChallengeRepository) Delete(ctx context.Context, id uint64) error {
	const query = `DELETE FROM challenges WHERE id = ?`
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
