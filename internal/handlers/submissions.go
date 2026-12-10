// File: submissions.go
// Purpose: Code submission and submission status retrieval endpoints.
// Owner: Nella (submission execution), Athar (ownership check & response DTOs)
// Expected: Validate code, run via Judge0Client, persist result/score, and enforce user ownership on GET.
package handlers

import "github.com/gin-gonic/gin"

// TODO(Nella): Validate language & source code, execute via Judge0Client/GameplayService, store submission and score.
func CreateSubmission(c *gin.Context) {
	respondNotImplemented(c, "Nella")
}

// TODO(Athar): Fetch submission by ID, verify caller owns it (or is admin), and return response DTO.
func GetSubmissionByID(c *gin.Context) {
	respondNotImplemented(c, "Athar")
}
