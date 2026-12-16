// File: bug_question_repo.go
// Purpose: Data access layer for the bug_questions table (raw SQL with ? placeholders).
// Owner: Hussein
// Expected: Implement list, get by ID, and admin CRUD queries using parameterized SQL.
package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/jmoiron/sqlx"
)

type BugQuestionRepository interface {
	List(ctx context.Context) ([]models.BugQuestion, error)
	GetByID(ctx context.Context, id uint64) (*models.BugQuestion, error)
	Create(ctx context.Context, q *models.BugQuestion) error
	Update(ctx context.Context, q *models.BugQuestion) error
	Delete(ctx context.Context, id uint64) error
}

type MySQLBugQuestionRepository struct {
	db *sqlx.DB
}

func NewBugQuestionRepository(db *sqlx.DB) *MySQLBugQuestionRepository {
	return &MySQLBugQuestionRepository{db: db}
}

func (r *MySQLBugQuestionRepository) List(ctx context.Context) ([]models.BugQuestion, error) {
	const query = `
		SELECT id, title, language, buggy_code, bug_line_number, fixed_line, expected_output, explanation, created_by
		FROM bug_questions
		ORDER BY id ASC
	`
	var list []models.BugQuestion
	if err := r.db.SelectContext(ctx, &list, query); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *MySQLBugQuestionRepository) GetByID(ctx context.Context, id uint64) (*models.BugQuestion, error) {
	const query = `
		SELECT id, title, language, buggy_code, bug_line_number, fixed_line, expected_output, explanation, created_by
		FROM bug_questions
		WHERE id = ?
	`
	var q models.BugQuestion
	if err := r.db.GetContext(ctx, &q, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &q, nil
}

func (r *MySQLBugQuestionRepository) Create(ctx context.Context, q *models.BugQuestion) error {
	const query = `
		INSERT INTO bug_questions (title, language, buggy_code, bug_line_number, fixed_line, expected_output, explanation, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	res, err := r.db.ExecContext(
		ctx,
		query,
		q.Title,
		q.Language,
		q.BuggyCode,
		q.BugLineNumber,
		q.FixedLine,
		q.ExpectedOutput,
		q.Explanation,
		q.CreatedBy,
	)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	q.ID = uint64(id)
	return nil
}

func (r *MySQLBugQuestionRepository) Update(ctx context.Context, q *models.BugQuestion) error {
	const query = `
		UPDATE bug_questions
		SET title = ?, language = ?, buggy_code = ?, bug_line_number = ?, fixed_line = ?, expected_output = ?, explanation = ?
		WHERE id = ?
	`
	res, err := r.db.ExecContext(
		ctx,
		query,
		q.Title,
		q.Language,
		q.BuggyCode,
		q.BugLineNumber,
		q.FixedLine,
		q.ExpectedOutput,
		q.Explanation,
		q.ID,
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

func (r *MySQLBugQuestionRepository) Delete(ctx context.Context, id uint64) error {
	const query = `DELETE FROM bug_questions WHERE id = ?`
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
