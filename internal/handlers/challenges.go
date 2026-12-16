// File: challenges.go
// Purpose: Daily Coding Challenge user-facing endpoints and GameplayHandler definition.
// Owner: Nella (service wiring), Athar (response DTOs hiding hidden test cases)
// Expected: Return today's challenge and only non-hidden sample test cases.
package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/OJackO0218/Webpro-FP/internal/middleware"
	"github.com/OJackO0218/Webpro-FP/internal/repository"
	"github.com/OJackO0218/Webpro-FP/internal/services"
	"github.com/gin-gonic/gin"
)

// GameplayHandler serves user gameplay and leaderboard endpoints backed by GameplayService.
type GameplayHandler struct {
	gameplay *services.GameplayService
}

// NewGameplayHandler constructs a GameplayHandler.
func NewGameplayHandler(gameplay *services.GameplayService) *GameplayHandler {
	return &GameplayHandler{gameplay: gameplay}
}

func requireSessionUserID(c *gin.Context) (uint64, bool) {
	uid, ok := middleware.GetUserID(c)
	if !ok || uid <= 0 {
		respondError(c, http.StatusUnauthorized, "unauthorized", "Authentication required")
		return 0, false
	}
	return uint64(uid), true
}

// GetDailyChallenge returns today's challenge along with only public sample test cases.
func (h *GameplayHandler) GetDailyChallenge(c *gin.Context) {
	if h.gameplay == nil {
		respondError(c, http.StatusServiceUnavailable, "service_unavailable", "Gameplay service is not configured")
		return
	}

	dto, err := h.gameplay.GetDailyChallenge(c.Request.Context(), time.Now().UTC())
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "No daily challenge available")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to load daily challenge")
		return
	}

	c.JSON(http.StatusOK, dto)
}
