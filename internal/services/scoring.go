// File: scoring.go
// Purpose: Score calculation rules for Daily Challenge, Complete the Code, and Bug Bounty modes.
// Owner: Nella
// Expected: Compute points from test case weights, accuracy, and elapsed time.
package services

import "errors"

const (
	QuizCorrectPoints      = 100
	BugBountyBasePoints    = 100
	BugBountyMaxSpeedBonus = 100
	BugBountyBonusWindowMs = 30000 // 30 seconds for full-to-zero linear speed bonus
)

var (
	ErrNegativeWeight  = errors.New("test case weight cannot be negative")
	ErrNegativeElapsed = errors.New("elapsed time cannot be negative")
)

// ScoringService calculates points for each game mode.
type ScoringService struct{}

// NewScoringService constructs a ScoringService.
func NewScoringService() *ScoringService {
	return &ScoringService{}
}

// CalculateDailyScore computes points from passed test case weights.
func (s *ScoringService) CalculateDailyScore(passedWeights []int) (int, error) {
	total := 0
	for _, w := range passedWeights {
		if w < 0 {
			return 0, ErrNegativeWeight
		}
		total += w
	}
	return total, nil
}

// CalculateQuizScore returns points for a Complete the Code submission.
func (s *ScoringService) CalculateQuizScore(correct bool) int {
	if !correct {
		return 0
	}
	return QuizCorrectPoints
}

// CalculateBugBountyScore computes points based on accuracy and elapsed milliseconds.
// An incorrect shot yields 0 points. A correct shot awards BugBountyBasePoints plus
// a linear speed bonus up to BugBountyMaxSpeedBonus within BugBountyBonusWindowMs.
func (s *ScoringService) CalculateBugBountyScore(correct bool, elapsedMs int64) (int, error) {
	if elapsedMs < 0 {
		return 0, ErrNegativeElapsed
	}
	if !correct {
		return 0, nil
	}

	bonus := 0
	if elapsedMs < BugBountyBonusWindowMs {
		remaining := BugBountyBonusWindowMs - elapsedMs
		bonus = int((remaining * BugBountyMaxSpeedBonus) / BugBountyBonusWindowMs)
	}
	return BugBountyBasePoints + bonus, nil
}
