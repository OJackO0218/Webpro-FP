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
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
)

// New builds and configures the Gin router with global middleware, static assets, and API routes.
func New(sm *scs.SessionManager, webDir string) *gin.Engine {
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
	r.POST("/api/auth/register", handlers.Register)
	r.POST("/api/auth/login", handlers.Login)

	// Authenticated user endpoints
	userAPI := r.Group("/api", middleware.RequireAuth(sm))
	{
		userAPI.POST("/auth/logout", handlers.Logout)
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
	adminAPI := r.Group("/api/admin", middleware.RequireAuth(sm), middleware.RequireRole("admin"))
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
