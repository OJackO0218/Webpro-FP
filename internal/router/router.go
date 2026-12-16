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
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

// Deps holds shared dependencies injected into the router and handlers.
// When DB is non-nil, any nil repository field is initialized with its MySQL implementation.
type Deps struct {
	DB             *sqlx.DB
	SessionManager *scs.SessionManager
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
	r.Static("/web", webDir)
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
		"admin.html",
	}
	for _, page := range htmlPages {
		pagePath := filepath.Join(webDir, page)
		r.GET("/"+page, func(c *gin.Context) {
			c.File(pagePath)
		})
	}

	// Public endpoints
	r.GET("/healthz", handlers.Healthz)
	r.POST("/api/auth/register", authHandler.Register)
	r.POST("/api/auth/login", authHandler.Login)

	// Authenticated user endpoints
	userAPI := r.Group("/api", middleware.RequireAuth(deps.SessionManager))
	{
		userAPI.POST("/auth/logout", authHandler.Logout)
		userAPI.GET("/me", handlers.Me)
		userAPI.GET("/challenges/daily", handlers.GetDailyChallenge)
		userAPI.POST("/submissions", handlers.CreateSubmission)
		userAPI.GET("/submissions/:id", handlers.GetSubmissionByID)
		userAPI.GET("/quizzes", handlers.ListQuizzes)
		userAPI.POST("/quizzes/:id/answers", handlers.SubmitQuizAnswer)
		userAPI.GET("/bug-questions", handlers.ListBugQuestions)
		userAPI.POST("/bug-questions/:id/attempts", handlers.SubmitBugAttempt)
		userAPI.GET("/leaderboard", handlers.GetLeaderboard)
	}

	// Admin endpoints (require authentication + admin role)
	adminAPI := r.Group("/api/admin", middleware.RequireAuth(deps.SessionManager), middleware.RequireRole("admin"))
	{
		adminAPI.GET("/challenges", handlers.AdminListChallenges)
		adminAPI.POST("/challenges", handlers.AdminCreateChallenge)
		adminAPI.GET("/challenges/:id", handlers.AdminGetChallenge)
		adminAPI.PUT("/challenges/:id", handlers.AdminUpdateChallenge)
		adminAPI.DELETE("/challenges/:id", handlers.AdminDeleteChallenge)

		adminAPI.GET("/challenges/:id/test-cases", handlers.AdminListTestCases)
		adminAPI.POST("/challenges/:id/test-cases", handlers.AdminCreateTestCase)
		adminAPI.PUT("/challenges/:id/test-cases/:testCaseId", handlers.AdminUpdateTestCase)
		adminAPI.DELETE("/challenges/:id/test-cases/:testCaseId", handlers.AdminDeleteTestCase)

		adminAPI.GET("/quizzes", handlers.AdminListQuizzes)
		adminAPI.POST("/quizzes", handlers.AdminCreateQuiz)
		adminAPI.GET("/quizzes/:id", handlers.AdminGetQuiz)
		adminAPI.PUT("/quizzes/:id", handlers.AdminUpdateQuiz)
		adminAPI.DELETE("/quizzes/:id", handlers.AdminDeleteQuiz)

		adminAPI.GET("/bug-questions", handlers.AdminListBugQuestions)
		adminAPI.POST("/bug-questions", handlers.AdminCreateBugQuestion)
		adminAPI.GET("/bug-questions/:id", handlers.AdminGetBugQuestion)
		adminAPI.PUT("/bug-questions/:id", handlers.AdminUpdateBugQuestion)
		adminAPI.DELETE("/bug-questions/:id", handlers.AdminDeleteBugQuestion)

		adminAPI.GET("/users", handlers.AdminListUsers)
		adminAPI.PATCH("/users/:id/role", handlers.AdminUpdateUserRole)
	}

	return r
}
