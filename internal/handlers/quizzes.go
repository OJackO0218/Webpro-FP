// File: quizzes.go
// Purpose: Complete the Code quiz endpoints.
// Owner: Athar (safe DTOs without answer key), Nella (answer evaluation & scoring)
// Expected: List quizzes without exposing correct_answer; evaluate submitted answers and record score.
package handlers

import "github.com/gin-gonic/gin"

// TODO(Athar): List code quizzes using a DTO that omits correct_answer and explanation.
func ListQuizzes(c *gin.Context) {
	respondNotImplemented(c, "Athar")
}

// TODO(Nella): Evaluate user's fill-in-the-blank answer, record submission/score, and return feedback.
func SubmitQuizAnswer(c *gin.Context) {
	respondNotImplemented(c, "Nella")
}
