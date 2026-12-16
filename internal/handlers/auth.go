// Package handlers contains Gin HTTP handlers for the CodeRush API.
//
// File: auth.go
// Purpose: Authentication endpoints, current-user endpoint, health check, and shared error helpers.
// Owner: Nella (auth & sessions), Athar (DTOs & /api/me)
// Expected: Implement bcrypt registration/login, scs session lifecycle, and safe user DTO responses.
package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/OJackO0218/Webpro-FP/internal/models"
	"github.com/OJackO0218/Webpro-FP/internal/repository"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const (
	bcryptCost        = 12
	minPasswordLength = 8
	maxPasswordBytes  = 72 // bcrypt truncates passwords longer than 72 bytes
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,50}$`)

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorEnvelope struct {
	Error apiError `json:"error"`
}

func respondError(c *gin.Context, status int, code, message string) {
	c.JSON(status, errorEnvelope{
		Error: apiError{
			Code:    code,
			Message: message,
		},
	})
}

func respondNotImplemented(c *gin.Context, owner string) {
	respondError(c, http.StatusNotImplemented, "not_implemented", fmt.Sprintf("TODO(%s)", owner))
}

// Healthz reports whether the HTTP server is up.
func Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// AuthHandler handles registration, login, and logout backed by UserRepository and scs sessions.
type AuthHandler struct {
	users repository.UserRepository
	sm    *scs.SessionManager
}

// NewAuthHandler constructs an AuthHandler.
func NewAuthHandler(users repository.UserRepository, sm *scs.SessionManager) *AuthHandler {
	return &AuthHandler{
		users: users,
		sm:    sm,
	}
}

type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authUserDTO struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

func toAuthUserDTO(u *models.User) authUserDTO {
	return authUserDTO{
		ID:       u.ID,
		Username: u.Username,
		Email:    u.Email,
		Role:     u.Role,
	}
}

// Register creates a new user account, hashes the password with bcrypt, and starts an scs session.
func (h *AuthHandler) Register(c *gin.Context) {
	if h.users == nil || h.sm == nil {
		respondError(c, http.StatusServiceUnavailable, "service_unavailable", "Database or session service is not configured")
		return
	}

	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "Invalid JSON request body")
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if !usernamePattern.MatchString(req.Username) {
		respondError(c, http.StatusBadRequest, "validation_error", "Username must be 3-50 characters (letters, numbers, _ or -)")
		return
	}
	if _, err := mail.ParseAddress(req.Email); err != nil || len(req.Email) > 255 {
		respondError(c, http.StatusBadRequest, "validation_error", "A valid email address is required")
		return
	}
	if len(req.Password) < minPasswordLength {
		respondError(c, http.StatusBadRequest, "validation_error", "Password must be at least 8 characters")
		return
	}
	if len([]byte(req.Password)) > maxPasswordBytes {
		respondError(c, http.StatusBadRequest, "validation_error", "Password must be at most 72 bytes")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to process password")
		return
	}

	user := &models.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hash),
		Role:         "user",
	}

	if err := h.users.Create(c.Request.Context(), user); err != nil {
		if errors.Is(err, repository.ErrDuplicateEntry) {
			respondError(c, http.StatusConflict, "conflict", "Username or email is already registered")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to create account")
		return
	}

	if err := h.sm.RenewToken(c.Request.Context()); err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to initialize session")
		return
	}
	h.sm.Put(c.Request.Context(), "user_id", int(user.ID))
	h.sm.Put(c.Request.Context(), "role", user.Role)

	c.JSON(http.StatusCreated, gin.H{"user": toAuthUserDTO(user)})
}

// Login verifies email + password against bcrypt, renews the scs session token, and sets session keys.
func (h *AuthHandler) Login(c *gin.Context) {
	if h.users == nil || h.sm == nil {
		respondError(c, http.StatusServiceUnavailable, "service_unavailable", "Database or session service is not configured")
		return
	}

	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "bad_request", "Invalid JSON request body")
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || req.Password == "" {
		respondError(c, http.StatusBadRequest, "validation_error", "Email and password are required")
		return
	}

	user, err := h.users.GetByEmail(c.Request.Context(), req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to authenticate")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		respondError(c, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password")
		return
	}

	if err := h.sm.RenewToken(c.Request.Context()); err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to start session")
		return
	}
	h.sm.Put(c.Request.Context(), "user_id", int(user.ID))
	h.sm.Put(c.Request.Context(), "role", user.Role)

	c.JSON(http.StatusOK, gin.H{"user": toAuthUserDTO(user)})
}

// Logout destroys the active scs session and clears the session cookie.
func (h *AuthHandler) Logout(c *gin.Context) {
	if h.sm == nil {
		respondError(c, http.StatusServiceUnavailable, "service_unavailable", "Session service is not configured")
		return
	}

	if err := h.sm.Destroy(c.Request.Context()); err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to end session")
		return
	}

	c.Status(http.StatusNoContent)
}

type meDTO struct {
	ID        uint64    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

// Me returns the currently authenticated user's safe DTO (never exposing password_hash).
func (h *AuthHandler) Me(c *gin.Context) {
	if h.users == nil {
		respondError(c, http.StatusServiceUnavailable, "service_unavailable", "User repository is not configured")
		return
	}

	userID, ok := requireSessionUserID(c)
	if !ok {
		return
	}

	user, err := h.users.GetByID(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "User not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "internal_error", "Failed to load user profile")
		return
	}

	c.JSON(http.StatusOK, meDTO{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	})
}
