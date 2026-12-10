// File: test_case_repo.go
// Purpose: Data access layer for the test_cases table (raw SQL with ? placeholders).
// Owner: Hussein
// Expected: Implement queries to list by challenge (public vs all) and admin CRUD.
package repository

import (
	"context"
	"errors"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/jmoiron/sqlx"
)

type TestCaseRepository interface {
	// TODO(Hussein): Define ListByChallengeID, Create, Update, Delete methods.
}

type MySQLTestCaseRepository struct {
	db *sqlx.DB
}

func NewTestCaseRepository(db *sqlx.DB) *MySQLTestCaseRepository {
	return &MySQLTestCaseRepository{db: db}
}

// ListByChallengeID returns test cases for a challenge.
// TODO(Hussein): Implement SELECT ... FROM test_cases WHERE challenge_id = ?.
func (r *MySQLTestCaseRepository) ListByChallengeID(_ context.Context, _ uint64) ([]models.TestCase, error) {
	return nil, errors.New("not implemented")
}
