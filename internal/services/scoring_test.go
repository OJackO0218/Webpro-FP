package services_test

import (
	"testing"

	"github.com/OJackO0218/Webpro-FP/internal/services"
)

func TestCalculateDailyScore(t *testing.T) {
	svc := services.NewScoringService()

	score, err := svc.CalculateDailyScore([]int{30, 30, 40})
	if err != nil || score != 100 {
		t.Fatalf("expected 100, got %d (err=%v)", score, err)
	}

	if _, err := svc.CalculateDailyScore([]int{30, -5}); err == nil {
		t.Fatalf("expected error for negative weight")
	}
}

func TestCalculateQuizScore(t *testing.T) {
	svc := services.NewScoringService()
	if got := svc.CalculateQuizScore(true); got != services.QuizCorrectPoints {
		t.Fatalf("expected %d, got %d", services.QuizCorrectPoints, got)
	}
	if got := svc.CalculateQuizScore(false); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
}

func TestCalculateBugBountyScore(t *testing.T) {
	svc := services.NewScoringService()

	// Wrong shot -> 0
	if got, err := svc.CalculateBugBountyScore(false, 1000); err != nil || got != 0 {
		t.Fatalf("expected 0 for incorrect shot, got %d (err=%v)", got, err)
	}

	// Instant correct shot -> base + full bonus (200)
	if got, err := svc.CalculateBugBountyScore(true, 0); err != nil || got != 200 {
		t.Fatalf("expected 200 for 0ms correct shot, got %d (err=%v)", got, err)
	}

	// Halfway through 30s window -> base + 50 (150)
	if got, err := svc.CalculateBugBountyScore(true, 15000); err != nil || got != 150 {
		t.Fatalf("expected 150 for 15s correct shot, got %d (err=%v)", got, err)
	}

	// Past window -> base only (100)
	if got, err := svc.CalculateBugBountyScore(true, 45000); err != nil || got != 100 {
		t.Fatalf("expected 100 past bonus window, got %d (err=%v)", got, err)
	}

	// Negative elapsed -> error
	if _, err := svc.CalculateBugBountyScore(true, -10); err == nil {
		t.Fatalf("expected error for negative elapsedMs")
	}
}
