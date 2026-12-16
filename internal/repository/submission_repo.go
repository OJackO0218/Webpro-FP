// File: submission_repo.go
// Purpose: Data access layer for the submissions table (raw SQL with ? placeholders).
// Owner: Hussein
// Expected: Implement create, get by ID (with user ownership check), and list by user.
package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/jmoiron/sqlx"
)

type SubmissionRepository interface {
	Create(ctx context.Context, sub *models.Submission) error
	GetByID(ctx context.Context, id uint64) (*models.Submission, error)
	ListByUserID(ctx context.Context, userID uint64) ([]models.Submission, error)
	UpdateResult(ctx context.Context, sub *models.Submission) error
}

type MySQLSubmissionRepository struct {
	db *sqlx.DB
}

func NewSubmissionRepository(db *sqlx.DB) *MySQLSubmissionRepository {
	return &MySQLSubmissionRepository{db: db}
}

func (r *MySQLSubmissionRepository) Create(ctx context.Context, sub *models.Submission) error {
	const query = `
		INSERT INTO submissions (
			user_id, session_id, challenge_id, quiz_id, bug_question_id,
			language, source_code, judge0_token, status, stdout, stderr, time_ms, memory_kb
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	res, err := r.db.ExecContext(
		ctx,
		query,
		sub.UserID,
		sub.SessionID,
		sub.ChallengeID,
		sub.QuizID,
		sub.BugQuestionID,
		sub.Language,
		sub.SourceCode,
		sub.Judge0Token,
		sub.Status,
		sub.Stdout,
		sub.Stderr,
		sub.TimeMs,
		sub.MemoryKB,
	)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	sub.ID = uint64(id)
	return nil
}

func (r *MySQLSubmissionRepository) GetByID(ctx context.Context, id uint64) (*models.Submission, error) {
	const query = `
		SELECT
			id, user_id, session_id, challenge_id, quiz_id, bug_question_id,
			language, source_code, judge0_token, status, stdout, stderr, time_ms, memory_kb, created_at
		FROM submissions
		WHERE id = ?
	`
	var sub models.Submission
	if err := r.db.GetContext(ctx, &sub, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &sub, nil
}

func (r *MySQLSubmissionRepository) ListByUserID(ctx context.Context, userID uint64) ([]models.Submission, error) {
	const query = `
		SELECT
			id, user_id, session_id, challenge_id, quiz_id, bug_question_id,
			language, source_code, judge0_token, status, stdout, stderr, time_ms, memory_kb, created_at
		FROM submissions
		WHERE user_id = ?
		ORDER BY created_at DESC, id DESC
	`
	var list []models.Submission
	if err := r.db.SelectContext(ctx, &list, query, userID); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *MySQLSubmissionRepository) UpdateResult(ctx context.Context, sub *models.Submission) error {
	const query = `
		UPDATE submissions
		SET judge0_token = ?, status = ?, stdout = ?, stderr = ?, time_ms = ?, memory_kb = ?
		WHERE id = ?
	`
	res, err := r.db.ExecContext(
		ctx,
		query,
		sub.Judge0Token,
		sub.Status,
		sub.Stdout,
		sub.Stderr,
		sub.TimeMs,
		sub.MemoryKB,
		sub.ID,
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
