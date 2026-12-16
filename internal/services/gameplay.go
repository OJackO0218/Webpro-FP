// File: gameplay.go
// Purpose: Orchestrate game sessions, submissions, and mode evaluation flows.
// Owner: Nella
// Expected: Coordinate repositories, Judge0Client, and ScoringService for all 3 game modes.
package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/OJackO0218/Webpro-FP/internal/repository"
)

const (
	defaultCPUTimeLimitSec = 5.0
	defaultMemoryLimitKB   = 128000 // 128 MB
	judge0StatusAccepted   = 3
)

var (
	ErrUnsupportedLanguage = errors.New("unsupported programming language")
	ErrNoTestCases         = errors.New("challenge has no test cases configured")
	ErrRunnerUnavailable   = errors.New("code execution runner is not configured")
)

// CodeRunner abstracts Judge0Client so GameplayService can be unit-tested without live HTTP calls.
type CodeRunner interface {
	RunBatch(ctx context.Context, reqs []RunCodeRequest) ([]RunCodeResult, error)
}

// GameplayRepos bundles the repositories needed by GameplayService.
type GameplayRepos struct {
	Challenges   repository.ChallengeRepository
	TestCases    repository.TestCaseRepository
	Quizzes      repository.CodeQuizRepository
	BugQuestions repository.BugQuestionRepository
	GameSessions repository.GameSessionRepository
	Submissions  repository.SubmissionRepository
	Scores       repository.ScoreRepository
}

// GameplayService orchestrates Daily Challenge, Quiz, and Bug Bounty gameplay.
type GameplayService struct {
	runner  CodeRunner
	scoring *ScoringService
	repos   GameplayRepos
}

// NewGameplayService constructs a GameplayService.
func NewGameplayService(runner CodeRunner, scoring *ScoringService, repos GameplayRepos) *GameplayService {
	if scoring == nil {
		scoring = NewScoringService()
	}
	return &GameplayService{
		runner:  runner,
		scoring: scoring,
		repos:   repos,
	}
}

// SampleTestCaseDTO is a safe public test-case view (never exposes hidden test cases).
type SampleTestCaseDTO struct {
	ID             uint64 `json:"id"`
	Input          string `json:"input"`
	ExpectedOutput string `json:"expected_output"`
	PointsWeight   int    `json:"points_weight"`
}

// DailyChallengeDTO represents today's challenge with only public sample test cases.
type DailyChallengeDTO struct {
	ID              uint64              `json:"id"`
	Title           string              `json:"title"`
	Description     string              `json:"description"`
	Difficulty      string              `json:"difficulty"`
	PublishDate     string              `json:"publish_date"`
	StarterCode     string              `json:"starter_code"`
	SampleTestCases []SampleTestCaseDTO `json:"sample_test_cases"`
}

// DailySubmissionResult is returned after evaluating a Daily Coding Challenge submission.
type DailySubmissionResult struct {
	ID          uint64  `json:"id"`
	Status      string  `json:"status"`
	Stdout      *string `json:"stdout,omitempty"`
	Stderr      *string `json:"stderr,omitempty"`
	TimeMs      *int    `json:"time_ms,omitempty"`
	MemoryKB    *int    `json:"memory_kb,omitempty"`
	Points      int     `json:"points"`
	PassedCases int     `json:"passed_cases"`
	TotalCases  int     `json:"total_cases"`
}

// QuizAnswerResult is returned after evaluating a Complete the Code answer.
type QuizAnswerResult struct {
	Correct     bool   `json:"correct"`
	Points      int    `json:"points"`
	Explanation string `json:"explanation"`
}

// BugAttemptResult is returned after evaluating a Bug Bounty shot.
type BugAttemptResult struct {
	Correct       bool   `json:"correct"`
	Points        int    `json:"points"`
	BugLineNumber int    `json:"bug_line_number"`
	FixedLine     string `json:"fixed_line"`
	Explanation   string `json:"explanation"`
}

// GetDailyChallenge fetches today's challenge (falling back to the latest published challenge
// if none is scheduled for today) along with only its public (non-hidden) sample test cases.
func (s *GameplayService) GetDailyChallenge(ctx context.Context, now time.Time) (*DailyChallengeDTO, error) {
	ch, err := s.repos.Challenges.GetByPublishDate(ctx, now)
	if errors.Is(err, repository.ErrNotFound) {
		all, listErr := s.repos.Challenges.List(ctx)
		if listErr != nil {
			return nil, listErr
		}
		if len(all) == 0 {
			return nil, repository.ErrNotFound
		}
		ch = &all[0]
	} else if err != nil {
		return nil, err
	}

	publicCases, err := s.repos.TestCases.ListByChallengeID(ctx, ch.ID, false)
	if err != nil {
		return nil, err
	}

	samples := make([]SampleTestCaseDTO, 0, len(publicCases))
	for _, tc := range publicCases {
		if tc.IsHidden {
			continue
		}
		samples = append(samples, SampleTestCaseDTO{
			ID:             tc.ID,
			Input:          tc.Input,
			ExpectedOutput: tc.ExpectedOutput,
			PointsWeight:   tc.PointsWeight,
		})
	}

	return &DailyChallengeDTO{
		ID:              ch.ID,
		Title:           ch.Title,
		Description:     ch.Description,
		Difficulty:      ch.Difficulty,
		PublishDate:     ch.PublishDate.Format("2006-01-02"),
		StarterCode:     ch.StarterCode,
		SampleTestCases: samples,
	}, nil
}

// SubmitDailyChallenge runs a user's code against all test cases (public + hidden) via Judge0,
// persists the submission and score, and returns aggregated execution results.
func (s *GameplayService) SubmitDailyChallenge(
	ctx context.Context,
	userID uint64,
	challengeID uint64,
	language string,
	sourceCode string,
	sessionID *uint64,
) (*DailySubmissionResult, error) {
	if s.runner == nil {
		return nil, ErrRunnerUnavailable
	}

	langID, err := languageToJudge0ID(language)
	if err != nil {
		return nil, err
	}

	if _, err := s.repos.Challenges.GetByID(ctx, challengeID); err != nil {
		return nil, err
	}

	testCases, err := s.repos.TestCases.ListByChallengeID(ctx, challengeID, true)
	if err != nil {
		return nil, err
	}
	if len(testCases) == 0 {
		return nil, ErrNoTestCases
	}

	sessID, err := s.ensureSession(ctx, userID, "daily", sessionID)
	if err != nil {
		return nil, err
	}

	batchReqs := make([]RunCodeRequest, 0, len(testCases))
	for _, tc := range testCases {
		batchReqs = append(batchReqs, RunCodeRequest{
			LanguageID:     langID,
			SourceCode:     sourceCode,
			Stdin:          tc.Input,
			ExpectedOutput: tc.ExpectedOutput,
			CPUTimeLimit:   defaultCPUTimeLimitSec,
			MemoryLimitKB:  defaultMemoryLimitKB,
		})
	}

	results, err := s.runner.RunBatch(ctx, batchReqs)
	if err != nil {
		return nil, fmt.Errorf("judge0 execution failed: %w", err)
	}

	var (
		passedWeights []int
		passedCount   int
		firstToken    string
		firstStdout   string
		firstStderr   string
		maxTimeMs     int
		maxMemoryKB   int
		firstErrStat  string
	)

	for i, tc := range testCases {
		if i >= len(results) {
			break
		}
		res := results[i]
		if firstToken == "" && res.Token != "" {
			firstToken = res.Token
		}
		// Never leak hidden test case stdout/stderr to the user; capture from public cases or generic errors.
		if !tc.IsHidden && firstStdout == "" && res.Stdout != "" {
			firstStdout = res.Stdout
		}
		if firstStderr == "" && res.Stderr != "" {
			firstStderr = res.Stderr
		}
		if ms := parseTimeMs(res.TimeSec); ms > maxTimeMs {
			maxTimeMs = ms
		}
		if res.MemoryKB > maxMemoryKB {
			maxMemoryKB = res.MemoryKB
		}

		passed := res.StatusID == judge0StatusAccepted ||
			(res.Stderr == "" && strings.TrimSpace(res.Stdout) == strings.TrimSpace(tc.ExpectedOutput))
		if passed {
			passedCount++
			passedWeights = append(passedWeights, tc.PointsWeight)
		} else if firstErrStat == "" && res.Status != "" {
			firstErrStat = strings.ToLower(strings.ReplaceAll(res.Status, " ", "_"))
		}
	}

	points, err := s.scoring.CalculateDailyScore(passedWeights)
	if err != nil {
		return nil, err
	}

	status := "wrong_answer"
	switch {
	case passedCount == len(testCases):
		status = "accepted"
	case passedCount > 0:
		status = "partial"
	case firstErrStat != "":
		status = firstErrStat
	}

	sub := &models.Submission{
		UserID:      userID,
		SessionID:   &sessID,
		ChallengeID: &challengeID,
		Language:    strings.ToLower(strings.TrimSpace(language)),
		SourceCode:  sourceCode,
		Status:      status,
		TimeMs:      &maxTimeMs,
		MemoryKB:    &maxMemoryKB,
	}
	if firstToken != "" {
		sub.Judge0Token = &firstToken
	}
	if firstStdout != "" {
		sub.Stdout = &firstStdout
	}
	if firstStderr != "" {
		sub.Stderr = &firstStderr
	}

	if err := s.repos.Submissions.Create(ctx, sub); err != nil {
		return nil, err
	}

	if err := s.repos.Scores.Create(ctx, &models.Score{
		UserID:    userID,
		SessionID: sessID,
		Mode:      "daily",
		Points:    points,
	}); err != nil {
		return nil, err
	}
	_ = s.repos.GameSessions.MarkFinished(ctx, sessID)

	return &DailySubmissionResult{
		ID:          sub.ID,
		Status:      sub.Status,
		Stdout:      sub.Stdout,
		Stderr:      sub.Stderr,
		TimeMs:      sub.TimeMs,
		MemoryKB:    sub.MemoryKB,
		Points:      points,
		PassedCases: passedCount,
		TotalCases:  len(testCases),
	}, nil
}

// SubmitQuizAnswer evaluates a Complete the Code answer, records the submission and score,
// and returns correctness, awarded points, and explanation.
func (s *GameplayService) SubmitQuizAnswer(
	ctx context.Context,
	userID uint64,
	quizID uint64,
	answer string,
	sessionID *uint64,
) (*QuizAnswerResult, error) {
	quiz, err := s.repos.Quizzes.GetByID(ctx, quizID)
	if err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(answer)
	correct := trimmed == strings.TrimSpace(quiz.CorrectAnswer)
	points := s.scoring.CalculateQuizScore(correct)

	sessID, err := s.ensureSession(ctx, userID, "quiz", sessionID)
	if err != nil {
		return nil, err
	}

	status := "wrong_answer"
	if correct {
		status = "accepted"
	}

	filledCode := strings.Replace(quiz.CodeTemplate, "___", trimmed, 1)
	if err := s.repos.Submissions.Create(ctx, &models.Submission{
		UserID:     userID,
		SessionID:  &sessID,
		QuizID:     &quiz.ID,
		Language:   quiz.Language,
		SourceCode: filledCode,
		Status:     status,
	}); err != nil {
		return nil, err
	}

	if err := s.repos.Scores.Create(ctx, &models.Score{
		UserID:    userID,
		SessionID: sessID,
		Mode:      "quiz",
		Points:    points,
	}); err != nil {
		return nil, err
	}
	_ = s.repos.GameSessions.MarkFinished(ctx, sessID)

	return &QuizAnswerResult{
		Correct:     correct,
		Points:      points,
		Explanation: quiz.Explanation,
	}, nil
}

// SubmitBugAttempt evaluates a Bug Bounty shot (targeted line number + elapsed ms),
// records the submission and score, and returns the reveal and explanation.
func (s *GameplayService) SubmitBugAttempt(
	ctx context.Context,
	userID uint64,
	bugID uint64,
	lineNumber int,
	elapsedMs int64,
	sessionID *uint64,
) (*BugAttemptResult, error) {
	bug, err := s.repos.BugQuestions.GetByID(ctx, bugID)
	if err != nil {
		return nil, err
	}

	correct := lineNumber == bug.BugLineNumber
	points, err := s.scoring.CalculateBugBountyScore(correct, elapsedMs)
	if err != nil {
		return nil, err
	}

	sessID, err := s.ensureSession(ctx, userID, "bug", sessionID)
	if err != nil {
		return nil, err
	}

	status := "wrong_answer"
	if correct {
		status = "accepted"
	}
	elapsedInt := int(elapsedMs)

	if err := s.repos.Submissions.Create(ctx, &models.Submission{
		UserID:        userID,
		SessionID:     &sessID,
		BugQuestionID: &bug.ID,
		Language:      bug.Language,
		SourceCode:    fmt.Sprintf("line:%d", lineNumber),
		Status:        status,
		TimeMs:        &elapsedInt,
	}); err != nil {
		return nil, err
	}

	if err := s.repos.Scores.Create(ctx, &models.Score{
		UserID:    userID,
		SessionID: sessID,
		Mode:      "bug",
		Points:    points,
	}); err != nil {
		return nil, err
	}
	_ = s.repos.GameSessions.MarkFinished(ctx, sessID)

	return &BugAttemptResult{
		Correct:       correct,
		Points:        points,
		BugLineNumber: bug.BugLineNumber,
		FixedLine:     bug.FixedLine,
		Explanation:   bug.Explanation,
	}, nil
}

// GetLeaderboard returns ranked user totals, optionally filtered by mode ("daily", "quiz", "bug").
func (s *GameplayService) GetLeaderboard(ctx context.Context, mode string) ([]repository.LeaderboardEntry, error) {
	rows, err := s.repos.Scores.GetLeaderboard(ctx, mode)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		return []repository.LeaderboardEntry{}, nil
	}
	return rows, nil
}

// GetSubmissionByID fetches a submission by primary key.
func (s *GameplayService) GetSubmissionByID(ctx context.Context, id uint64) (*models.Submission, error) {
	if s.repos.Submissions == nil {
		return nil, errors.New("submission repository is not configured")
	}
	return s.repos.Submissions.GetByID(ctx, id)
}

// ListQuizzes fetches all code quizzes.
func (s *GameplayService) ListQuizzes(ctx context.Context) ([]models.CodeQuiz, error) {
	if s.repos.Quizzes == nil {
		return nil, errors.New("quiz repository is not configured")
	}
	return s.repos.Quizzes.List(ctx)
}

// ListBugQuestions fetches all bug bounty questions.
func (s *GameplayService) ListBugQuestions(ctx context.Context) ([]models.BugQuestion, error) {
	if s.repos.BugQuestions == nil {
		return nil, errors.New("bug question repository is not configured")
	}
	return s.repos.BugQuestions.List(ctx)
}

func (s *GameplayService) ensureSession(ctx context.Context, userID uint64, mode string, provided *uint64) (uint64, error) {
	if provided != nil && *provided > 0 {
		existing, err := s.repos.GameSessions.GetByID(ctx, *provided)
		if err == nil && existing.UserID == userID {
			return existing.ID, nil
		}
	}
	gs := &models.GameSession{
		UserID: userID,
		Mode:   mode,
	}
	if err := s.repos.GameSessions.Create(ctx, gs); err != nil {
		return 0, err
	}
	return gs.ID, nil
}

func languageToJudge0ID(lang string) (int, error) {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "c":
		return Judge0LangC, nil
	case "cpp":
		return Judge0LangCPP, nil
	case "python":
		return Judge0LangPython, nil
	default:
		return 0, ErrUnsupportedLanguage
	}
}

func parseTimeMs(timeSec string) int {
	if strings.TrimSpace(timeSec) == "" {
		return 0
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(timeSec), 64)
	if err != nil || f < 0 {
		return 0
	}
	return int(math.Round(f * 1000))
}
