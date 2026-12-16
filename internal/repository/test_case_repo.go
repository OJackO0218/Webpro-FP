// File: test_case_repo.go
// Purpose: Data access layer for the test_cases table (raw SQL with ? placeholders).
// Owner: Hussein
// Expected: Implement queries to list by challenge (public vs all) and admin CRUD.
package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/jmoiron/sqlx"
)

type TestCaseRepository interface {
	ListByChallengeID(ctx context.Context, challengeID uint64, includeHidden bool) ([]models.TestCase, error)
	GetByID(ctx context.Context, id uint64) (*models.TestCase, error)
	Create(ctx context.Context, tc *models.TestCase) error
	Update(ctx context.Context, tc *models.TestCase) error
	Delete(ctx context.Context, id uint64) error
}

type MySQLTestCaseRepository struct {
	db *sqlx.DB
}

func NewTestCaseRepository(db *sqlx.DB) *MySQLTestCaseRepository {
	return &MySQLTestCaseRepository{db: db}
}

func (r *MySQLTestCaseRepository) ListByChallengeID(ctx context.Context, challengeID uint64, includeHidden bool) ([]models.TestCase, error) {
	query := `
		SELECT id, challenge_id, input, expected_output, is_hidden, points_weight
		FROM test_cases
		WHERE challenge_id = ?
	`
	args := []any{challengeID}

	if !includeHidden {
		query += ` AND is_hidden = FALSE`
	}
	query += ` ORDER BY id ASC`

	var list []models.TestCase
	if err := r.db.SelectContext(ctx, &list, query, args...); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *MySQLTestCaseRepository) GetByID(ctx context.Context, id uint64) (*models.TestCase, error) {
	const query = `
		SELECT id, challenge_id, input, expected_output, is_hidden, points_weight
		FROM test_cases
		WHERE id = ?
	`
	var tc models.TestCase
	if err := r.db.GetContext(ctx, &tc, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &tc, nil
}

func (r *MySQLTestCaseRepository) Create(ctx context.Context, tc *models.TestCase) error {
	const query = `
		INSERT INTO test_cases (challenge_id, input, expected_output, is_hidden, points_weight)
		VALUES (?, ?, ?, ?, ?)
	`
	res, err := r.db.ExecContext(ctx, query, tc.ChallengeID, tc.Input, tc.ExpectedOutput, tc.IsHidden, tc.PointsWeight)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	tc.ID = uint64(id)
	return nil
}

func (r *MySQLTestCaseRepository) Update(ctx context.Context, tc *models.TestCase) error {
	const query = `
		UPDATE test_cases
		SET input = ?, expected_output = ?, is_hidden = ?, points_weight = ?
		WHERE id = ?
	`
	res, err := r.db.ExecContext(ctx, query, tc.Input, tc.ExpectedOutput, tc.IsHidden, tc.PointsWeight, tc.ID)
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

func (r *MySQLTestCaseRepository) Delete(ctx context.Context, id uint64) error {
	const query = `DELETE FROM test_cases WHERE id = ?`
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
