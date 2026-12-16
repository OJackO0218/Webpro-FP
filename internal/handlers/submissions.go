// File: submissions.go
// Purpose: Code submission and submission status retrieval endpoints.
// Owner: Nella (submission execution), Athar (ownership check & response DTOs)
// Expected: Validate code, run via Judge0Client, persist result/score, and enforce user ownership on GET.
package handlers

import (
	"errors"
	"net/http"

	"github.com/OJackO0218/Webpro-FP/internal/repository"
	"github.com/OJackO0218/Webpro-FP/internal/services"
	"github.com/OJackO0218/Webpro-FP/internal/validation"
	"github.com/gin-gonic/gin"
)

type createSubmissionRequest struct {
	ChallengeID uint64  `json:"challenge_id"`
	Language    string  `json:"language"`
	SourceCode  string  `json:"source_code"`
	SessionID   *uint64 `json:"session_id,omitempty"`
}

// CreateSubmission validates code/language, executes it via Judge0 against all challenge test cases,
// persists the submission and score, and returns the evaluated result.
func (h *GameplayHandler) CreateSubmission(c *gin.Context) {
	if h.gameplay == nil {
		respondError(c, http.StatusServiceUnavailable, "service_unavailable", "Gameplay service is not configured")
		return
	}

	userID, ok := requireSessionUserID(c)
	if !ok {
		return
	}

	var req createSubmissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "Invalid JSON request body")
		return
	}
	if req.ChallengeID == 0 {
		respondError(c, http.StatusBadRequest, "validation_error", "challenge_id is required")
		return
	}
	if err := validation.ValidateLanguage(req.Language); err != nil {
		respondError(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	if err := validation.ValidateSourceCode(req.SourceCode); err != nil {
		respondError(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	result, err := h.gameplay.SubmitDailyChallenge(
		c.Request.Context(),
		userID,
		req.ChallengeID,
		req.Language,
		req.SourceCode,
		req.SessionID,
	)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			respondError(c, http.StatusNotFound, "not_found", "Challenge not found")
		case errors.Is(err, services.ErrNoTestCases):
			respondError(c, http.StatusUnprocessableEntity, "no_test_cases", err.Error())
		case errors.Is(err, services.ErrUnsupportedLanguage):
			respondError(c, http.StatusBadRequest, "validation_error", err.Error())
		case errors.Is(err, services.ErrRunnerUnavailable):
			respondError(c, http.StatusServiceUnavailable, "service_unavailable", err.Error())
		default:
			respondError(c, http.StatusBadGateway, "execution_error", "Failed to evaluate submission")
		}
		return
	}

	c.JSON(http.StatusCreated, result)
}

// TODO(Athar): Fetch submission by ID, verify caller owns it (or is admin), and return response DTO.
func GetSubmissionByID(c *gin.Context) {
	respondNotImplemented(c, "Athar")
}
