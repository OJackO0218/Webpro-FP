// Package validation provides centralized input validation and sanitization helpers.
//
// File: validation.go
// Purpose: Validate request payloads (usernames, emails, passwords, code size, languages).
// Owner: Nella
// Expected: Implement strict allow-lists for languages, max source length, and field checks.
package validation

import "errors"

var ErrNotImplemented = errors.New("not implemented")

// ValidateLanguage checks whether the language is one of "c", "cpp", or "python".
// TODO(Nella): Implement language allow-list check.
func ValidateLanguage(_ string) error {
	return ErrNotImplemented
}

// ValidateSourceCode checks source code length and basic constraints before sending to Judge0.
// TODO(Nella): Implement max payload size and non-empty checks.
func ValidateSourceCode(_ string) error {
	return ErrNotImplemented
}
