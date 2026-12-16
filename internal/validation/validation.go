// Package validation provides centralized input validation and sanitization helpers.
//
// File: validation.go
// Purpose: Validate request payloads (usernames, emails, passwords, code size, languages).
// Owner: Nella
// Expected: Implement strict allow-lists for languages, max source length, and field checks.
package validation

import (
	"errors"
	"net/mail"
	"regexp"
	"strings"
)

const (
	MaxSourceCodeBytes = 64 * 1024 // 64 KiB cap before sending to Judge0
	MaxAnswerBytes     = 1024
	MinPasswordLen     = 8
	MaxPasswordBytes   = 72
)

var (
	ErrInvalidLanguage   = errors.New("language must be one of: c, cpp, python")
	ErrEmptySourceCode   = errors.New("source code cannot be empty")
	ErrSourceCodeTooLong = errors.New("source code exceeds maximum allowed size (64 KiB)")
	ErrInvalidSourceCode = errors.New("source code contains invalid null bytes")
	ErrInvalidUsername   = errors.New("username must be 3-50 characters (letters, numbers, _ or -)")
	ErrInvalidEmail      = errors.New("a valid email address is required")
	ErrInvalidPassword   = errors.New("password must be between 8 characters and 72 bytes")
	ErrInvalidRole       = errors.New("role must be 'user' or 'admin'")
	ErrInvalidMode       = errors.New("mode must be one of: daily, quiz, bug")
	ErrInvalidLineNumber = errors.New("line number must be a positive integer")
	ErrInvalidAnswer     = errors.New("answer must be non-empty and at most 1024 bytes")

	usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,50}$`)
)

// ValidateLanguage checks whether the language is one of "c", "cpp", or "python".
func ValidateLanguage(lang string) error {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "c", "cpp", "python":
		return nil
	default:
		return ErrInvalidLanguage
	}
}

// ValidateSourceCode checks source code length and basic constraints before sending to Judge0.
func ValidateSourceCode(code string) error {
	if strings.TrimSpace(code) == "" {
		return ErrEmptySourceCode
	}
	if len(code) > MaxSourceCodeBytes {
		return ErrSourceCodeTooLong
	}
	if strings.ContainsRune(code, '\x00') {
		return ErrInvalidSourceCode
	}
	return nil
}

// ValidateUsername checks username length and allowed characters.
func ValidateUsername(username string) error {
	if !usernameRe.MatchString(strings.TrimSpace(username)) {
		return ErrInvalidUsername
	}
	return nil
}

// ValidateEmail checks email syntax and length.
func ValidateEmail(email string) error {
	trimmed := strings.TrimSpace(email)
	if trimmed == "" || len(trimmed) > 255 {
		return ErrInvalidEmail
	}
	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Address != trimmed {
		return ErrInvalidEmail
	}
	return nil
}

// ValidatePassword checks minimum character count and bcrypt 72-byte ceiling.
func ValidatePassword(password string) error {
	if len(password) < MinPasswordLen || len([]byte(password)) > MaxPasswordBytes {
		return ErrInvalidPassword
	}
	return nil
}

// ValidateRole checks the role allow-list.
func ValidateRole(role string) error {
	switch role {
	case "user", "admin":
		return nil
	default:
		return ErrInvalidRole
	}
}

// ValidateMode checks the game mode allow-list.
func ValidateMode(mode string) error {
	switch mode {
	case "daily", "quiz", "bug":
		return nil
	default:
		return ErrInvalidMode
	}
}

// ValidateLineNumber checks that a Bug Bounty target line number is positive.
func ValidateLineNumber(line int) error {
	if line <= 0 {
		return ErrInvalidLineNumber
	}
	return nil
}

// ValidateQuizAnswer checks that a Complete the Code answer is non-empty and bounded.
func ValidateQuizAnswer(answer string) error {
	trimmed := strings.TrimSpace(answer)
	if trimmed == "" || len(trimmed) > MaxAnswerBytes {
		return ErrInvalidAnswer
	}
	return nil
}
