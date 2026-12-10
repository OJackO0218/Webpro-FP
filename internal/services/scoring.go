// File: scoring.go
// Purpose: Score calculation rules for Daily Challenge, Complete the Code, and Bug Bounty modes.
// Owner: Nella
// Expected: Compute points from test case weights, accuracy, and elapsed time.
package services

import "errors"

// ScoringService calculates points for each game mode.
type ScoringService struct{}

// NewScoringService constructs a ScoringService.
func NewScoringService() *ScoringService {
	return &ScoringService{}
}

// CalculateDailyScore computes points from passed test case weights.
// TODO(Nella): Implement weighted test-case scoring.
func (s *ScoringService) CalculateDailyScore(_ []int) (int, error) {
	return 0, errors.New("not implemented")
}

// CalculateBugBountyScore computes points based on accuracy and elapsed milliseconds.
// TODO(Nella): Implement accuracy + speed scoring formula.
func (s *ScoringService) CalculateBugBountyScore(_ bool, _ int64) (int, error) {
	return 0, errors.New("not implemented")
}
