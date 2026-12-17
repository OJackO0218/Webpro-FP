// File: admin.go
// Purpose: Admin-only CRUD endpoints for challenges, test cases, quizzes, bug questions, and user roles.
// Owner: Hussein (CRUD tables), Athar (role update & RBAC enforcement)
// Expected: All routes here sit behind RequireAuth and RequireRole("admin").
package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/OJackO0218/Webpro-FP/internal/repository"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	challenges repository.ChallengeRepository
	testCases  repository.TestCaseRepository
	quizzes    repository.CodeQuizRepository
	bugs       repository.BugQuestionRepository
	users      repository.UserRepository
	sm         *scs.SessionManager
}

func NewAdminHandler(
	challenges repository.ChallengeRepository,
	testCases repository.TestCaseRepository,
	quizzes repository.CodeQuizRepository,
	bugs repository.BugQuestionRepository,
	users repository.UserRepository,
	sm *scs.SessionManager,
) *AdminHandler {
	return &AdminHandler{
		challenges: challenges,
		testCases:  testCases,
		quizzes:    quizzes,
		bugs:       bugs,
		users:      users,
		sm:         sm,
	}
}

func parseUintParam(c *gin.Context, name string) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || id == 0 {
		respondError(c, http.StatusBadRequest, "bad_request", "Invalid "+name)
		return 0, false
	}
	return id, true
}

func (h *AdminHandler) sessionUserID(c *gin.Context) (uint64, bool) {
	return requireSessionUserID(c)
}

// --- Challenges CRUD ---

type challengeInput struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
	Difficulty  string `json:"difficulty" binding:"required"`
	PublishDate string `json:"publish_date" binding:"required"`
	StarterCode string `json:"starter_code" binding:"required"`
}

func (h *AdminHandler) ListChallenges(c *gin.Context) {
	if h.challenges == nil {
		respondError(c, http.StatusServiceUnavailable, "service_unavailable", "Challenge repository is not configured")
		return
	}
	list, err := h.challenges.List(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to list challenges")
		return
	}
	if list == nil {
		list = []models.Challenge{}
	}
	c.JSON(http.StatusOK, list)
}

func (h *AdminHandler) CreateChallenge(c *gin.Context) {
	var req challengeInput
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "Invalid challenge payload")
		return
	}
	pubDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.PublishDate))
	if err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "publish_date must be YYYY-MM-DD")
		return
	}
	adminID, ok := h.sessionUserID(c)
	if !ok {
		return
	}

	ch := &models.Challenge{
		Title:       strings.TrimSpace(req.Title),
		Description: req.Description,
		Difficulty:  strings.TrimSpace(req.Difficulty),
		PublishDate: pubDate,
		StarterCode: req.StarterCode,
		CreatedBy:   adminID,
	}
	if err := h.challenges.Create(c.Request.Context(), ch); err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to create challenge")
		return
	}
	c.JSON(http.StatusCreated, ch)
}

func (h *AdminHandler) GetChallenge(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	ch, err := h.challenges.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "Challenge not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to load challenge")
		return
	}
	c.JSON(http.StatusOK, ch)
}

func (h *AdminHandler) UpdateChallenge(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var req challengeInput
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "Invalid challenge payload")
		return
	}
	pubDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.PublishDate))
	if err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "publish_date must be YYYY-MM-DD")
		return
	}

	ch := &models.Challenge{
		ID:          id,
		Title:       strings.TrimSpace(req.Title),
		Description: req.Description,
		Difficulty:  strings.TrimSpace(req.Difficulty),
		PublishDate: pubDate,
		StarterCode: req.StarterCode,
	}
	if err := h.challenges.Update(c.Request.Context(), ch); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "Challenge not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to update challenge")
		return
	}
	updated, err := h.challenges.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusOK, ch)
		return
	}
	c.JSON(http.StatusOK, updated)
}

func (h *AdminHandler) DeleteChallenge(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	if err := h.challenges.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "Challenge not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to delete challenge")
		return
	}
	c.Status(http.StatusNoContent)
}

// --- Test Cases CRUD ---

type testCaseInput struct {
	Input          string `json:"input"`
	ExpectedOutput string `json:"expected_output" binding:"required"`
	IsHidden       bool   `json:"is_hidden"`
	PointsWeight   int    `json:"points_weight" binding:"required"`
}

func (h *AdminHandler) ListTestCases(c *gin.Context) {
	challengeID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	list, err := h.testCases.ListByChallengeID(c.Request.Context(), challengeID, true)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to list test cases")
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *AdminHandler) CreateTestCase(c *gin.Context) {
	challengeID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var req testCaseInput
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "Invalid test case payload")
		return
	}
	tc := &models.TestCase{
		ChallengeID:    challengeID,
		Input:          req.Input,
		ExpectedOutput: req.ExpectedOutput,
		IsHidden:       req.IsHidden,
		PointsWeight:   req.PointsWeight,
	}
	if err := h.testCases.Create(c.Request.Context(), tc); err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to create test case")
		return
	}
	c.JSON(http.StatusCreated, tc)
}

func (h *AdminHandler) UpdateTestCase(c *gin.Context) {
	challengeID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	tcID, ok := parseUintParam(c, "testCaseId")
	if !ok {
		return
	}
	var req testCaseInput
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "Invalid test case payload")
		return
	}
	tc := &models.TestCase{
		ID:             tcID,
		ChallengeID:    challengeID,
		Input:          req.Input,
		ExpectedOutput: req.ExpectedOutput,
		IsHidden:       req.IsHidden,
		PointsWeight:   req.PointsWeight,
	}
	if err := h.testCases.Update(c.Request.Context(), tc); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "Test case not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to update test case")
		return
	}
	c.JSON(http.StatusOK, tc)
}

func (h *AdminHandler) DeleteTestCase(c *gin.Context) {
	if _, ok := parseUintParam(c, "id"); !ok {
		return
	}
	tcID, ok := parseUintParam(c, "testCaseId")
	if !ok {
		return
	}
	if err := h.testCases.Delete(c.Request.Context(), tcID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "Test case not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to delete test case")
		return
	}
	c.Status(http.StatusNoContent)
}

// --- Code Quizzes CRUD ---

type quizInput struct {
	Title          string `json:"title" binding:"required"`
	Language       string `json:"language" binding:"required"`
	CodeTemplate   string `json:"code_template" binding:"required"`
	ExpectedOutput string `json:"expected_output" binding:"required"`
	CorrectAnswer  string `json:"correct_answer" binding:"required"`
	Explanation    string `json:"explanation" binding:"required"`
}

func (h *AdminHandler) ListQuizzes(c *gin.Context) {
	list, err := h.quizzes.List(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to list quizzes")
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *AdminHandler) CreateQuiz(c *gin.Context) {
	var req quizInput
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "Invalid quiz payload")
		return
	}
	adminID, ok := h.sessionUserID(c)
	if !ok {
		return
	}
	q := &models.CodeQuiz{
		Title:          strings.TrimSpace(req.Title),
		Language:       strings.TrimSpace(req.Language),
		CodeTemplate:   req.CodeTemplate,
		ExpectedOutput: req.ExpectedOutput,
		CorrectAnswer:  req.CorrectAnswer,
		Explanation:    req.Explanation,
		CreatedBy:      adminID,
	}
	if err := h.quizzes.Create(c.Request.Context(), q); err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to create quiz")
		return
	}
	c.JSON(http.StatusCreated, q)
}

func (h *AdminHandler) GetQuiz(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	q, err := h.quizzes.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "Quiz not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to load quiz")
		return
	}
	c.JSON(http.StatusOK, q)
}

func (h *AdminHandler) UpdateQuiz(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var req quizInput
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "Invalid quiz payload")
		return
	}
	q := &models.CodeQuiz{
		ID:             id,
		Title:          strings.TrimSpace(req.Title),
		Language:       strings.TrimSpace(req.Language),
		CodeTemplate:   req.CodeTemplate,
		ExpectedOutput: req.ExpectedOutput,
		CorrectAnswer:  req.CorrectAnswer,
		Explanation:    req.Explanation,
	}
	if err := h.quizzes.Update(c.Request.Context(), q); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "Quiz not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to update quiz")
		return
	}
	c.JSON(http.StatusOK, q)
}

func (h *AdminHandler) DeleteQuiz(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	if err := h.quizzes.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "Quiz not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to delete quiz")
		return
	}
	c.Status(http.StatusNoContent)
}

// --- Bug Questions CRUD ---

type bugQuestionInput struct {
	Title          string `json:"title" binding:"required"`
	Language       string `json:"language" binding:"required"`
	BuggyCode      string `json:"buggy_code" binding:"required"`
	BugLineNumber  int    `json:"bug_line_number" binding:"required"`
	FixedLine      string `json:"fixed_line" binding:"required"`
	ExpectedOutput string `json:"expected_output"`
	Explanation    string `json:"explanation" binding:"required"`
}

func (h *AdminHandler) ListBugQuestions(c *gin.Context) {
	list, err := h.bugs.List(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to list bug questions")
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *AdminHandler) CreateBugQuestion(c *gin.Context) {
	var req bugQuestionInput
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "Invalid bug question payload")
		return
	}
	adminID, ok := h.sessionUserID(c)
	if !ok {
		return
	}
	q := &models.BugQuestion{
		Title:          strings.TrimSpace(req.Title),
		Language:       strings.TrimSpace(req.Language),
		BuggyCode:      req.BuggyCode,
		BugLineNumber:  req.BugLineNumber,
		FixedLine:      req.FixedLine,
		ExpectedOutput: req.ExpectedOutput,
		Explanation:    req.Explanation,
		CreatedBy:      adminID,
	}
	if err := h.bugs.Create(c.Request.Context(), q); err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to create bug question")
		return
	}
	c.JSON(http.StatusCreated, q)
}

func (h *AdminHandler) GetBugQuestion(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	q, err := h.bugs.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "Bug question not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to load bug question")
		return
	}
	c.JSON(http.StatusOK, q)
}

func (h *AdminHandler) UpdateBugQuestion(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	var req bugQuestionInput
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "Invalid bug question payload")
		return
	}
	q := &models.BugQuestion{
		ID:             id,
		Title:          strings.TrimSpace(req.Title),
		Language:       strings.TrimSpace(req.Language),
		BuggyCode:      req.BuggyCode,
		BugLineNumber:  req.BugLineNumber,
		FixedLine:      req.FixedLine,
		ExpectedOutput: req.ExpectedOutput,
		Explanation:    req.Explanation,
	}
	if err := h.bugs.Update(c.Request.Context(), q); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "Bug question not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to update bug question")
		return
	}
	c.JSON(http.StatusOK, q)
}

func (h *AdminHandler) DeleteBugQuestion(c *gin.Context) {
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	if err := h.bugs.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "Bug question not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to delete bug question")
		return
	}
	c.Status(http.StatusNoContent)
}

// --- Users Management ---

func (h *AdminHandler) ListUsers(c *gin.Context) {
	if h.users == nil {
		respondError(c, http.StatusServiceUnavailable, "service_unavailable", "User repository is not configured")
		return
	}
	users, err := h.users.List(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to list users")
		return
	}
	if users == nil {
		users = []models.User{}
	}
	// models.User has json:"-" on PasswordHash, and List returns []models.User directly.
	c.JSON(http.StatusOK, users)
}

type updateUserRoleRequest struct {
	Role string `json:"role"`
}

// UpdateUserRole updates a user's role ('user' or 'admin') and returns the updated user DTO.
func (h *AdminHandler) UpdateUserRole(c *gin.Context) {
	if h.users == nil {
		respondError(c, http.StatusServiceUnavailable, "service_unavailable", "User repository is not configured")
		return
	}
	id, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req updateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "Invalid JSON request body")
		return
	}

	role := strings.TrimSpace(strings.ToLower(req.Role))
	if role != "user" && role != "admin" {
		respondError(c, http.StatusBadRequest, "validation_error", "role must be 'user' or 'admin'")
		return
	}

	if err := h.users.UpdateRole(c.Request.Context(), id, role); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "User not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to update user role")
		return
	}

	user, err := h.users.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "User not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to load updated user")
		return
	}

	c.JSON(http.StatusOK, toAuthUserDTO(user))
}
