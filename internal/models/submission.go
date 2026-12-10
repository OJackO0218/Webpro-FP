// File: submission.go
// Purpose: Data model for the submissions table.
// Owner: Hussein (schema/models), Nella (game services)
// Expected: Keep struct fields aligned with migrations/000001_init.up.sql.
package models

import "time"

type Submission struct {
	ID            uint64    `db:"id" json:"id"`
	UserID        uint64    `db:"user_id" json:"user_id"`
	SessionID     *uint64   `db:"session_id" json:"session_id,omitempty"`
	ChallengeID   *uint64   `db:"challenge_id" json:"challenge_id,omitempty"`
	QuizID        *uint64   `db:"quiz_id" json:"quiz_id,omitempty"`
	BugQuestionID *uint64   `db:"bug_question_id" json:"bug_question_id,omitempty"`
	Language      string    `db:"language" json:"language"`
	SourceCode    string    `db:"source_code" json:"source_code"`
	Judge0Token   *string   `db:"judge0_token" json:"judge0_token,omitempty"`
	Status        string    `db:"status" json:"status"`
	Stdout        *string   `db:"stdout" json:"stdout,omitempty"`
	Stderr        *string   `db:"stderr" json:"stderr,omitempty"`
	TimeMs        *int      `db:"time_ms" json:"time_ms,omitempty"`
	MemoryKB      *int      `db:"memory_kb" json:"memory_kb,omitempty"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}
