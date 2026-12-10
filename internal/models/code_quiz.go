// File: code_quiz.go
// Purpose: Data model for the code_quizzes table (Complete the Code mode).
// Owner: Hussein (schema/models), Athar (response DTOs)
// Expected: Keep struct fields aligned with migrations/000001_init.up.sql.
package models

type CodeQuiz struct {
	ID             uint64 `db:"id" json:"id"`
	Title          string `db:"title" json:"title"`
	Language       string `db:"language" json:"language"`
	CodeTemplate   string `db:"code_template" json:"code_template"`
	ExpectedOutput string `db:"expected_output" json:"expected_output"`
	CorrectAnswer  string `db:"correct_answer" json:"correct_answer"` // NEVER expose to non-admin users; use DTOs.
	Explanation    string `db:"explanation" json:"explanation"`       // NEVER expose to non-admin users before answering; use DTOs.
	CreatedBy      uint64 `db:"created_by" json:"created_by"`
}
