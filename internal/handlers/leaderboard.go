// File: leaderboard.go
// Purpose: Global and mode-filtered leaderboard endpoint.
// Owner: Nella
// Expected: Aggregate scores per user (optionally filtered by mode) and return ranked DTO list.
package handlers

import "github.com/gin-gonic/gin"

// TODO(Nella): Query top ranked users from ScoreRepository with optional ?mode=daily|quiz|bug filter.
func GetLeaderboard(c *gin.Context) {
	respondNotImplemented(c, "Nella")
}
