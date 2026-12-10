// File: bug_question.go
// Purpose: Data model for the bug_questions table (Bug Bounty mode).
// Owner: Hussein (schema/models), Athar (response DTOs)
// Expected: Keep struct fields aligned with migrations/000001_init.up.sql.
package models

type BugQuestion struct {
	ID             uint64 `db:"id" json:"id"`
	Title          string `db:"title" json:"title"`
	Language       string `db:"language" json:"language"`
	BuggyCode      string `db:"buggy_code" json:"buggy_code"`
	BugLineNumber  int    `db:"bug_line_number" json:"bug_line_number"` // NEVER expose to non-admin users; use DTOs.
	FixedLine      string `db:"fixed_line" json:"fixed_line"`           // NEVER expose to non-admin users; use DTOs.
	ExpectedOutput string `db:"expected_output" json:"expected_output"`
	Explanation    string `db:"explanation" json:"explanation"` // NEVER expose to non-admin users before answering; use DTOs.
	CreatedBy      uint64 `db:"created_by" json:"created_by"`
}
