// Package router wires HTTP middleware, API routes, and static frontend serving.
//
// File: router.go
// Purpose: Construct the Gin engine with all CodeRush routes and middleware in order.
// Owner: Nella (routing & security middleware order), Athar (auth/role guards)
// Expected: Keep routes synchronized with docs/api.md.
package router

import (
	"path/filepath"

	"github.com/OJackO0218/Webpro-FP/internal/handlers"
	"github.com/OJackO0218/Webpro-FP/internal/middleware"
	"github.com/OJackO0218/Webpro-FP/internal/repository"
	"github.com/OJackO0218/Webpro-FP/internal/services"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

// Deps holds shared dependencies injected into the router and handlers.
// When DB is non-nil, any nil repository field is initialized with its MySQL implementation.
type Deps struct {
	DB             *sqlx.DB
	SessionManager *scs.SessionManager
	CodeRunner     services.CodeRunner
	Users          repository.UserRepository
	Challenges     repository.ChallengeRepository
	TestCases      repository.TestCaseRepository
	Quizzes        repository.CodeQuizRepository
	BugQuestions   repository.BugQuestionRepository
	GameSessions   repository.GameSessionRepository
	Submissions    repository.SubmissionRepository
	Scores         repository.ScoreRepository
	WebDir         string
}

// New builds and configures the Gin router with global middleware, static assets, and API routes.
func New(deps Deps) *gin.Engine {
	if deps.DB != nil {
		if deps.Users == nil {
			deps.Users = repository.NewUserRepository(deps.DB)
		}
		if deps.Challenges == nil {
			deps.Challenges = repository.NewChallengeRepository(deps.DB)
		}
		if deps.TestCases == nil {
			deps.TestCases = repository.NewTestCaseRepository(deps.DB)
		}
		if deps.Quizzes == nil {
			deps.Quizzes = repository.NewCodeQuizRepository(deps.DB)
		}
		if deps.BugQuestions == nil {
			deps.BugQuestions = repository.NewBugQuestionRepository(deps.DB)
		}
		if deps.GameSessions == nil {
			deps.GameSessions = repository.NewGameSessionRepository(deps.DB)
		}
		if deps.Submissions == nil {
			deps.Submissions = repository.NewSubmissionRepository(deps.DB)
		}
		if deps.Scores == nil {
			deps.Scores = repository.NewScoreRepository(deps.DB)
		}
	}

	authHandler := handlers.NewAuthHandler(deps.Users, deps.SessionManager)
	adminHandler := handlers.NewAdminHandler(
		deps.Challenges,
		deps.TestCases,
		deps.Quizzes,
		deps.BugQuestions,
		deps.Users,
		deps.SessionManager,
	)

	var gameplayHandler *handlers.GameplayHandler
	if deps.Challenges != nil || deps.Quizzes != nil || deps.BugQuestions != nil || deps.Scores != nil {
		gameplayService := services.NewGameplayService(
			deps.CodeRunner,
			services.NewScoringService(),
			services.GameplayRepos{
				Challenges:   deps.Challenges,
				TestCases:    deps.TestCases,
				Quizzes:      deps.Quizzes,
				BugQuestions: deps.BugQuestions,
				GameSessions: deps.GameSessions,
				Submissions:  deps.Submissions,
				Scores:       deps.Scores,
			},
		)
		gameplayHandler = handlers.NewGameplayHandler(gameplayService)
	} else {
		gameplayHandler = handlers.NewGameplayHandler(nil)
	}

	r := gin.New()

	// Global middleware (order matters: recovery -> logging -> security headers -> rate limit -> CSRF).
	r.Use(
		gin.Recovery(),
		middleware.RequestLogger(),
		middleware.SecurityHeaders(),
		middleware.RateLimit(),
		middleware.CSRF(),
	)

	// Static frontend assets and HTML pages served from /web.
	webDir := deps.WebDir
	if webDir == "" {
		webDir = "web"
	}
	r.Static("/css", filepath.Join(webDir, "css"))
	r.Static("/js", filepath.Join(webDir, "js"))
	r.GET("/", func(c *gin.Context) {
		c.File(filepath.Join(webDir, "index.html"))
	})

	htmlPages := []string{
		"index.html",
		"login.html",
		"register.html",
		"dashboard.html",
		"daily.html",
		"quiz.html",
		"bug-bounty.html",
		"leaderboard.html",
	}
	for _, page := range htmlPages {
		pagePath := filepath.Join(webDir, page)
		r.GET("/"+page, func(c *gin.Context) {
			c.File(pagePath)
		})
	}

	// Admin page is protected by both session authentication and admin RBAC.
	r.GET("/admin.html",
		middleware.RequireAuth(deps.SessionManager),
		middleware.RequireRole("admin"),
		func(c *gin.Context) {
			c.File(filepath.Join(webDir, "admin.html"))
		},
	)

	// Public endpoints
	r.GET("/healthz", handlers.Healthz)
	r.POST("/api/auth/register", authHandler.Register)
	r.POST("/api/auth/login", authHandler.Login)

	// Authenticated user endpoints
	userAPI := r.Group("/api", middleware.RequireAuth(deps.SessionManager))
	{
		userAPI.POST("/auth/logout", authHandler.Logout)
		userAPI.GET("/me", authHandler.Me)
		userAPI.GET("/challenges/daily", gameplayHandler.GetDailyChallenge)
		userAPI.POST("/submissions", gameplayHandler.CreateSubmission)
		userAPI.GET("/submissions/:id", gameplayHandler.GetSubmissionByID)
		userAPI.GET("/quizzes", gameplayHandler.ListQuizzes)
		userAPI.POST("/quizzes/:id/answers", gameplayHandler.SubmitQuizAnswer)
		userAPI.GET("/bug-questions", gameplayHandler.ListBugQuestions)
		userAPI.POST("/bug-questions/:id/attempts", gameplayHandler.SubmitBugAttempt)
		userAPI.GET("/leaderboard", gameplayHandler.GetLeaderboard)
	}

	// Admin endpoints (require authentication + admin role)
	adminAPI := r.Group("/api/admin", middleware.RequireAuth(deps.SessionManager), middleware.RequireRole("admin"))
	{
		adminAPI.GET("/challenges", adminHandler.ListChallenges)
		adminAPI.POST("/challenges", adminHandler.CreateChallenge)
		adminAPI.GET("/challenges/:id", adminHandler.GetChallenge)
		adminAPI.PUT("/challenges/:id", adminHandler.UpdateChallenge)
		adminAPI.DELETE("/challenges/:id", adminHandler.DeleteChallenge)

		adminAPI.GET("/challenges/:id/test-cases", adminHandler.ListTestCases)
		adminAPI.POST("/challenges/:id/test-cases", adminHandler.CreateTestCase)
		adminAPI.PUT("/challenges/:id/test-cases/:testCaseId", adminHandler.UpdateTestCase)
		adminAPI.DELETE("/challenges/:id/test-cases/:testCaseId", adminHandler.DeleteTestCase)

		adminAPI.GET("/quizzes", adminHandler.ListQuizzes)
		adminAPI.POST("/quizzes", adminHandler.CreateQuiz)
		adminAPI.GET("/quizzes/:id", adminHandler.GetQuiz)
		adminAPI.PUT("/quizzes/:id", adminHandler.UpdateQuiz)
		adminAPI.DELETE("/quizzes/:id", adminHandler.DeleteQuiz)

		adminAPI.GET("/bug-questions", adminHandler.ListBugQuestions)
		adminAPI.POST("/bug-questions", adminHandler.CreateBugQuestion)
		adminAPI.GET("/bug-questions/:id", adminHandler.GetBugQuestion)
		adminAPI.PUT("/bug-questions/:id", adminHandler.UpdateBugQuestion)
		adminAPI.DELETE("/bug-questions/:id", adminHandler.DeleteBugQuestion)

		adminAPI.GET("/users", adminHandler.ListUsers)
		adminAPI.PATCH("/users/:id/role", adminHandler.UpdateUserRole)
	}

	return r
}
