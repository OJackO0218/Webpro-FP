package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/OJackO0218/Webpro-FP/internal/repository"
	"github.com/OJackO0218/Webpro-FP/internal/services"
)

type stubRunner struct {
	results []services.RunCodeResult
}

func (s *stubRunner) RunBatch(_ context.Context, _ []services.RunCodeRequest) ([]services.RunCodeResult, error) {
	return s.results, nil
}

type stubChallengeRepo struct{ ch *models.Challenge }

func (r *stubChallengeRepo) GetByPublishDate(_ context.Context, _ time.Time) (*models.Challenge, error) {
	if r.ch == nil {
		return nil, repository.ErrNotFound
	}
	return r.ch, nil
}
func (r *stubChallengeRepo) GetByID(_ context.Context, id uint64) (*models.Challenge, error) {
	if r.ch == nil || r.ch.ID != id {
		return nil, repository.ErrNotFound
	}
	return r.ch, nil
}
func (r *stubChallengeRepo) List(_ context.Context) ([]models.Challenge, error) {
	if r.ch == nil {
		return nil, nil
	}
	return []models.Challenge{*r.ch}, nil
}
func (r *stubChallengeRepo) Create(_ context.Context, _ *models.Challenge) error { return nil }
func (r *stubChallengeRepo) Update(_ context.Context, _ *models.Challenge) error { return nil }
func (r *stubChallengeRepo) Delete(_ context.Context, _ uint64) error            { return nil }

type stubTestCaseRepo struct{ cases []models.TestCase }

func (r *stubTestCaseRepo) ListByChallengeID(_ context.Context, _ uint64, includeHidden bool) ([]models.TestCase, error) {
	var out []models.TestCase
	for _, tc := range r.cases {
		if !includeHidden && tc.IsHidden {
			continue
		}
		out = append(out, tc)
	}
	return out, nil
}
func (r *stubTestCaseRepo) GetByID(_ context.Context, _ uint64) (*models.TestCase, error) {
	return nil, repository.ErrNotFound
}
func (r *stubTestCaseRepo) Create(_ context.Context, _ *models.TestCase) error { return nil }
func (r *stubTestCaseRepo) Update(_ context.Context, _ *models.TestCase) error { return nil }
func (r *stubTestCaseRepo) Delete(_ context.Context, _ uint64) error           { return nil }

type stubQuizRepo struct{ quiz *models.CodeQuiz }

func (r *stubQuizRepo) List(_ context.Context) ([]models.CodeQuiz, error) { return nil, nil }
func (r *stubQuizRepo) GetByID(_ context.Context, id uint64) (*models.CodeQuiz, error) {
	if r.quiz == nil || r.quiz.ID != id {
		return nil, repository.ErrNotFound
	}
	return r.quiz, nil
}
func (r *stubQuizRepo) Create(_ context.Context, _ *models.CodeQuiz) error { return nil }
func (r *stubQuizRepo) Update(_ context.Context, _ *models.CodeQuiz) error { return nil }
func (r *stubQuizRepo) Delete(_ context.Context, _ uint64) error           { return nil }

type stubBugRepo struct{ bug *models.BugQuestion }

func (r *stubBugRepo) List(_ context.Context) ([]models.BugQuestion, error) { return nil, nil }
func (r *stubBugRepo) GetByID(_ context.Context, id uint64) (*models.BugQuestion, error) {
	if r.bug == nil || r.bug.ID != id {
		return nil, repository.ErrNotFound
	}
	return r.bug, nil
}
func (r *stubBugRepo) Create(_ context.Context, _ *models.BugQuestion) error { return nil }
func (r *stubBugRepo) Update(_ context.Context, _ *models.BugQuestion) error { return nil }
func (r *stubBugRepo) Delete(_ context.Context, _ uint64) error              { return nil }

type stubSessionRepo struct{ next uint64 }

func (r *stubSessionRepo) Create(_ context.Context, s *models.GameSession) error {
	r.next++
	s.ID = r.next
	return nil
}
func (r *stubSessionRepo) GetByID(_ context.Context, _ uint64) (*models.GameSession, error) {
	return nil, repository.ErrNotFound
}
func (r *stubSessionRepo) MarkFinished(_ context.Context, _ uint64) error { return nil }

type stubSubmissionRepo struct {
	saved []*models.Submission
}

func (r *stubSubmissionRepo) Create(_ context.Context, sub *models.Submission) error {
	sub.ID = uint64(len(r.saved) + 1)
	r.saved = append(r.saved, sub)
	return nil
}
func (r *stubSubmissionRepo) GetByID(_ context.Context, _ uint64) (*models.Submission, error) {
	return nil, repository.ErrNotFound
}
func (r *stubSubmissionRepo) ListByUserID(_ context.Context, _ uint64) ([]models.Submission, error) {
	return nil, nil
}
func (r *stubSubmissionRepo) UpdateResult(_ context.Context, _ *models.Submission) error { return nil }

type stubScoreRepo struct {
	saved   []*models.Score
	entries []repository.LeaderboardEntry
}

func (r *stubScoreRepo) Create(_ context.Context, sc *models.Score) error {
	sc.ID = uint64(len(r.saved) + 1)
	r.saved = append(r.saved, sc)
	return nil
}
func (r *stubScoreRepo) ListByUserID(_ context.Context, _ uint64) ([]models.Score, error) {
	return nil, nil
}
func (r *stubScoreRepo) GetLeaderboard(_ context.Context, _ string) ([]repository.LeaderboardEntry, error) {
	return r.entries, nil
}

func TestGameplayServiceModes(t *testing.T) {
	ctx := context.Background()
	subRepo := &stubSubmissionRepo{}
	scoreRepo := &stubScoreRepo{
		entries: []repository.LeaderboardEntry{{Rank: 1, UserID: 2, Username: "alice", TotalPoints: 350}},
	}

	svc := services.NewGameplayService(
		&stubRunner{results: []services.RunCodeResult{
			{Token: "tok1", StatusID: 3, Status: "Accepted", Stdout: "5\n", TimeSec: "0.02", MemoryKB: 3200},
			{Token: "tok2", StatusID: 3, Status: "Accepted", Stdout: "5\n", TimeSec: "0.03", MemoryKB: 3400},
		}},
		services.NewScoringService(),
		services.GameplayRepos{
			Challenges: &stubChallengeRepo{ch: &models.Challenge{
				ID: 1, Title: "Sum", Difficulty: "easy", PublishDate: time.Now().UTC(),
			}},
			TestCases: &stubTestCaseRepo{cases: []models.TestCase{
				{ID: 1, ChallengeID: 1, Input: "2 3", ExpectedOutput: "5\n", IsHidden: false, PointsWeight: 40},
				{ID: 2, ChallengeID: 1, Input: "-2 7", ExpectedOutput: "5\n", IsHidden: true, PointsWeight: 60},
			}},
			Quizzes: &stubQuizRepo{quiz: &models.CodeQuiz{
				ID: 10, Language: "python", CodeTemplate: `___("hi")`, CorrectAnswer: "print", Explanation: "use print",
			}},
			BugQuestions: &stubBugRepo{bug: &models.BugQuestion{
				ID: 20, Language: "c", BugLineNumber: 3, FixedLine: "int x = 10;", Explanation: "missing semicolon",
			}},
			GameSessions: &stubSessionRepo{},
			Submissions:  subRepo,
			Scores:       scoreRepo,
		},
	)

	// 1. Daily challenge strips hidden test cases.
	daily, err := svc.GetDailyChallenge(ctx, time.Now().UTC())
	if err != nil {
		t.Fatalf("GetDailyChallenge failed: %v", err)
	}
	if len(daily.SampleTestCases) != 1 {
		t.Fatalf("expected 1 public test case, got %d", len(daily.SampleTestCases))
	}

	// 2. Daily submission scores both public + hidden test cases (40 + 60 = 100).
	dailyRes, err := svc.SubmitDailyChallenge(ctx, 2, 1, "python", "print(5)", nil)
	if err != nil {
		t.Fatalf("SubmitDailyChallenge failed: %v", err)
	}
	if dailyRes.Status != "accepted" || dailyRes.Points != 100 || dailyRes.PassedCases != 2 {
		t.Fatalf("unexpected daily result: %+v", dailyRes)
	}

	// 3. Quiz answer evaluation.
	quizRes, err := svc.SubmitQuizAnswer(ctx, 2, 10, "print", nil)
	if err != nil || !quizRes.Correct || quizRes.Points != 100 {
		t.Fatalf("unexpected quiz result: %+v (err=%v)", quizRes, err)
	}

	// 4. Bug Bounty attempt evaluation (correct at 15s -> 150 pts).
	bugRes, err := svc.SubmitBugAttempt(ctx, 2, 20, 3, 15000, nil)
	if err != nil || !bugRes.Correct || bugRes.Points != 150 {
		t.Fatalf("unexpected bug result: %+v (err=%v)", bugRes, err)
	}

	// 5. Leaderboard.
	lb, err := svc.GetLeaderboard(ctx, "")
	if err != nil || len(lb) != 1 || lb[0].Username != "alice" {
		t.Fatalf("unexpected leaderboard: %+v (err=%v)", lb, err)
	}
}
