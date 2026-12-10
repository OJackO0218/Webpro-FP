// File: test_case.go
// Purpose: Data model for the test_cases table.
// Owner: Hussein (schema/models), Athar (response DTOs)
// Expected: Keep struct fields aligned with migrations/000001_init.up.sql.
package models

type TestCase struct {
	ID             uint64 `db:"id" json:"id"`
	ChallengeID    uint64 `db:"challenge_id" json:"challenge_id"`
	Input          string `db:"input" json:"input"`                     // NEVER expose to non-admin users when IsHidden is true; use DTOs.
	ExpectedOutput string `db:"expected_output" json:"expected_output"` // NEVER expose to non-admin users when IsHidden is true; use DTOs.
	IsHidden       bool   `db:"is_hidden" json:"is_hidden"`             // NEVER expose hidden test case data to non-admin users; use DTOs.
	PointsWeight   int    `db:"points_weight" json:"points_weight"`
}
