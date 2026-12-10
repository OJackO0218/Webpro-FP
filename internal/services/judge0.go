// Package services contains core business logic and external API clients.
//
// File: judge0.go
// Purpose: External API client for Judge0 CE code compilation and execution.
// Owner: Hussein
// Expected: Implement HTTP calls to Judge0 CE with timeouts, sandbox limits, and token auth.
package services

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// Judge0 CE language IDs (verify against GET <JUDGE0_BASE_URL>/languages before use).
const (
	Judge0LangC      = 50 // C (GCC) - verify via GET /languages
	Judge0LangCPP    = 54 // C++ (GCC) - verify via GET /languages
	Judge0LangPython = 71 // Python 3 - verify via GET /languages
)

// Judge0Config holds connection settings loaded from environment variables.
type Judge0Config struct {
	BaseURL string
	Token   string
	Timeout time.Duration
}

// Judge0Client communicates with the Judge0 CE API.
type Judge0Client struct {
	cfg        Judge0Config
	httpClient *http.Client
}

// RunCodeRequest describes a single code execution request sent to Judge0 CE.
type RunCodeRequest struct {
	LanguageID     int     `json:"language_id"`
	SourceCode     string  `json:"source_code"`
	Stdin          string  `json:"stdin,omitempty"`
	ExpectedOutput string  `json:"expected_output,omitempty"`
	CPUTimeLimit   float64 `json:"cpu_time_limit,omitempty"`
	MemoryLimitKB  int     `json:"memory_limit,omitempty"`
}

// RunCodeResult describes the execution result returned by Judge0 CE.
type RunCodeResult struct {
	Token    string  `json:"token"`
	StatusID int     `json:"status_id"`
	Status   string  `json:"status"`
	Stdout   string  `json:"stdout"`
	Stderr   string  `json:"stderr"`
	TimeSec  string  `json:"time"`
	MemoryKB int     `json:"memory"`
	ExitCode *int    `json:"exit_code,omitempty"`
	Message  *string `json:"message,omitempty"`
}

// NewJudge0Client constructs a Judge0Client with the provided config.
func NewJudge0Client(cfg Judge0Config) *Judge0Client {
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 15 * time.Second
	}
	return &Judge0Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: timeout},
	}
}

// RunCode submits a single source file to Judge0 CE and returns its execution result.
// Inputs: ctx for cancellation/timeouts; req containing LanguageID (C=50, C++=54, Python=71;
// verify via GET /languages), SourceCode, optional Stdin, ExpectedOutput, and sandbox limits.
// Output: RunCodeResult with token, status, stdout/stderr, runtime, and memory usage.
// TODO(Hussein): Implement POST /submissions?base64_encoded=true&wait=true (or polling) with auth header.
func (c *Judge0Client) RunCode(_ context.Context, _ RunCodeRequest) (*RunCodeResult, error) {
	return nil, errors.New("not implemented")
}

// RunBatch submits multiple code execution requests (e.g., all test cases for a daily challenge)
// to Judge0 CE in one batch call and returns their ordered results.
// Inputs: ctx for cancellation/timeouts; reqs slice of RunCodeRequest (C=50, C++=54, Python=71;
// verify via GET /languages).
// Output: slice of RunCodeResult aligned with the input slice order.
// TODO(Hussein): Implement POST /submissions/batch and poll GET /submissions/batch until complete.
func (c *Judge0Client) RunBatch(_ context.Context, _ []RunCodeRequest) ([]RunCodeResult, error) {
	return nil, errors.New("not implemented")
}
