// File: bugs.go
// Purpose: Bug Bounty shooting-gallery game endpoints.
// Owner: Athar (safe DTOs without bug_line_number/fixed_line), Nella (attempt scoring)
// Expected: Serve buggy code snippets without answer keys; score line-selection attempts by accuracy and time.
package handlers

import (
	"errors"
	"net/http"

	"github.com/OJackO0218/Webpro-FP/internal/repository"
	"github.com/OJackO0218/Webpro-FP/internal/services"
	"github.com/OJackO0218/Webpro-FP/internal/validation"
	"github.com/gin-gonic/gin"
)

type submitBugAttemptRequest struct {
	LineNumber int     `json:"line_number"`
	ElapsedMs  int64   `json:"elapsed_ms"`
	SessionID  *uint64 `json:"session_id,omitempty"`
}

type bugQuestionDTO struct {
	ID             uint64 `json:"id"`
	Title          string `json:"title"`
	Language       string `json:"language"`
	BuggyCode      string `json:"buggy_code"`
	ExpectedOutput string `json:"expected_output"`
}

// ListBugQuestions lists bug bounty questions using a DTO that omits bug_line_number, fixed_line, and explanation.
func (h *GameplayHandler) ListBugQuestions(c *gin.Context) {
	if h.gameplay == nil {
		respondError(c, http.StatusServiceUnavailable, "service_unavailable", "Gameplay service is not configured")
		return
	}

	questions, err := h.gameplay.ListBugQuestions(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to list bug questions")
		return
	}

	out := make([]bugQuestionDTO, 0, len(questions))
	for _, q := range questions {
		out = append(out, bugQuestionDTO{
			ID:             q.ID,
			Title:          q.Title,
			Language:       q.Language,
			BuggyCode:      q.BuggyCode,
			ExpectedOutput: q.ExpectedOutput,
		})
	}
	c.JSON(http.StatusOK, out)
}

// SubmitBugAttempt evaluates targeted line number and elapsed time, records score, and returns reveal/explanation.
func (h *GameplayHandler) SubmitBugAttempt(c *gin.Context) {
	if h.gameplay == nil {
		respondError(c, http.StatusServiceUnavailable, "service_unavailable", "Gameplay service is not configured")
		return
	}

	userID, ok := requireSessionUserID(c)
	if !ok {
		return
	}

	bugID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req submitBugAttemptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "Invalid JSON request body")
		return
	}
	if err := validation.ValidateLineNumber(req.LineNumber); err != nil {
		respondError(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	if req.ElapsedMs < 0 {
		respondError(c, http.StatusBadRequest, "validation_error", services.ErrNegativeElapsed.Error())
		return
	}

	res, err := h.gameplay.SubmitBugAttempt(c.Request.Context(), userID, bugID, req.LineNumber, req.ElapsedMs, req.SessionID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "Bug question not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to evaluate bug attempt")
		return
	}

	c.JSON(http.StatusOK, res)
}
