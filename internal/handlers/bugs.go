// File: bugs.go
// Purpose: Bug Bounty shooting-gallery game endpoints.
// Owner: Athar (safe DTOs without bug_line_number/fixed_line), Nella (attempt scoring)
// Expected: Serve buggy code snippets without answer keys; score line-selection attempts by accuracy and time.
package handlers

import "github.com/gin-gonic/gin"

// TODO(Athar): List bug bounty questions using a DTO that omits bug_line_number, fixed_line, and explanation.
func ListBugQuestions(c *gin.Context) {
	respondNotImplemented(c, "Athar")
}

// TODO(Nella): Evaluate targeted line number and elapsed time, record score via ScoringService, and return result.
func SubmitBugAttempt(c *gin.Context) {
	respondNotImplemented(c, "Nella")
}
