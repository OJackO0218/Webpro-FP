// File: quizzes.go
// Purpose: Complete the Code quiz endpoints.
// Owner: Athar (safe DTOs without answer key), Nella (answer evaluation & scoring)
// Expected: List quizzes without exposing correct_answer; evaluate submitted answers and record score.
package handlers

import (
	"errors"
	"net/http"

	"github.com/OJackO0218/Webpro-FP/internal/repository"
	"github.com/OJackO0218/Webpro-FP/internal/validation"
	"github.com/gin-gonic/gin"
)

type submitQuizAnswerRequest struct {
	Answer    string  `json:"answer"`
	SessionID *uint64 `json:"session_id,omitempty"`
}

// TODO(Athar): List code quizzes using a DTO that omits correct_answer and explanation.
func ListQuizzes(c *gin.Context) {
	respondNotImplemented(c, "Athar")
}

// SubmitQuizAnswer evaluates a fill-in-the-blank answer, records submission/score, and returns feedback.
func (h *GameplayHandler) SubmitQuizAnswer(c *gin.Context) {
	if h.gameplay == nil {
		respondError(c, http.StatusServiceUnavailable, "service_unavailable", "Gameplay service is not configured")
		return
	}

	userID, ok := requireSessionUserID(c)
	if !ok {
		return
	}

	quizID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req submitQuizAnswerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "Invalid JSON request body")
		return
	}
	if err := validation.ValidateQuizAnswer(req.Answer); err != nil {
		respondError(c, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	res, err := h.gameplay.SubmitQuizAnswer(c.Request.Context(), userID, quizID, req.Answer, req.SessionID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "Quiz not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to evaluate quiz answer")
		return
	}

	c.JSON(http.StatusOK, res)
}
