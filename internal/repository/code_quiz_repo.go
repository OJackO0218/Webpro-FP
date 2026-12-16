// File: code_quiz_repo.go
// Purpose: Data access layer for the code_quizzes table (raw SQL with ? placeholders).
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

type CodeQuizRepository interface {
	List(ctx context.Context) ([]models.CodeQuiz, error)
	GetByID(ctx context.Context, id uint64) (*models.CodeQuiz, error)
	Create(ctx context.Context, quiz *models.CodeQuiz) error
	Update(ctx context.Context, quiz *models.CodeQuiz) error
	Delete(ctx context.Context, id uint64) error
}

type MySQLCodeQuizRepository struct {
	db *sqlx.DB
}

func NewCodeQuizRepository(db *sqlx.DB) *MySQLCodeQuizRepository {
	return &MySQLCodeQuizRepository{db: db}
}

func (r *MySQLCodeQuizRepository) List(ctx context.Context) ([]models.CodeQuiz, error) {
	const query = `
		SELECT id, title, language, code_template, expected_output, correct_answer, explanation, created_by
		FROM code_quizzes
		ORDER BY id ASC
	`
	var list []models.CodeQuiz
	if err := r.db.SelectContext(ctx, &list, query); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *MySQLCodeQuizRepository) GetByID(ctx context.Context, id uint64) (*models.CodeQuiz, error) {
	const query = `
		SELECT id, title, language, code_template, expected_output, correct_answer, explanation, created_by
		FROM code_quizzes
		WHERE id = ?
	`
	var q models.CodeQuiz
	if err := r.db.GetContext(ctx, &q, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &q, nil
}

func (r *MySQLCodeQuizRepository) Create(ctx context.Context, quiz *models.CodeQuiz) error {
	const query = `
		INSERT INTO code_quizzes (title, language, code_template, expected_output, correct_answer, explanation, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	res, err := r.db.ExecContext(
		ctx,
		query,
		quiz.Title,
		quiz.Language,
		quiz.CodeTemplate,
		quiz.ExpectedOutput,
		quiz.CorrectAnswer,
		quiz.Explanation,
		quiz.CreatedBy,
	)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	quiz.ID = uint64(id)
	return nil
}

func (r *MySQLCodeQuizRepository) Update(ctx context.Context, quiz *models.CodeQuiz) error {
	const query = `
		UPDATE code_quizzes
		SET title = ?, language = ?, code_template = ?, expected_output = ?, correct_answer = ?, explanation = ?
		WHERE id = ?
	`
	res, err := r.db.ExecContext(
		ctx,
		query,
		quiz.Title,
		quiz.Language,
		quiz.CodeTemplate,
		quiz.ExpectedOutput,
		quiz.CorrectAnswer,
		quiz.Explanation,
		quiz.ID,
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

func (r *MySQLCodeQuizRepository) Delete(ctx context.Context, id uint64) error {
	const query = `DELETE FROM code_quizzes WHERE id = ?`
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
