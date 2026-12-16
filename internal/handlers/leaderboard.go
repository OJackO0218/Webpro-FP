// File: leaderboard.go
// Purpose: Global and mode-filtered leaderboard endpoint.
// Owner: Nella
// Expected: Aggregate scores per user (optionally filtered by mode) and return ranked DTO list.
package handlers

import (
	"net/http"
	"strings"

	"github.com/OJackO0218/Webpro-FP/internal/validation"
	"github.com/gin-gonic/gin"
)

// GetLeaderboard returns top ranked users, optionally filtered by ?mode=daily|quiz|bug.
func (h *GameplayHandler) GetLeaderboard(c *gin.Context) {
	if h.gameplay == nil {
		respondError(c, http.StatusServiceUnavailable, "service_unavailable", "Gameplay service is not configured")
		return
	}

	mode := strings.ToLower(strings.TrimSpace(c.Query("mode")))
	if mode != "" {
		if err := validation.ValidateMode(mode); err != nil {
			respondError(c, http.StatusBadRequest, "validation_error", err.Error())
			return
		}
	}

	entries, err := h.gameplay.GetLeaderboard(c.Request.Context(), mode)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to load leaderboard")
		return
	}

	c.JSON(http.StatusOK, entries)
}
