// File: gameplay.go
// Purpose: Orchestrate game sessions, submissions, and mode evaluation flows.
// Owner: Nella
// Expected: Coordinate repositories, Judge0Client, and ScoringService for all 3 game modes.
package services

import (
	"context"
	"errors"
)

// GameplayService orchestrates Daily Challenge, Quiz, and Bug Bounty gameplay.
type GameplayService struct {
	judge0  *Judge0Client
	scoring *ScoringService
}

// NewGameplayService constructs a GameplayService.
func NewGameplayService(judge0 *Judge0Client, scoring *ScoringService) *GameplayService {
	return &GameplayService{
		judge0:  judge0,
		scoring: scoring,
	}
}

// EvaluateDailySubmission runs a submission against challenge test cases and records the score.
// TODO(Nella): Implement daily challenge evaluation workflow.
func (s *GameplayService) EvaluateDailySubmission(_ context.Context, _ uint64, _ uint64) error {
	return errors.New("not implemented")
}
