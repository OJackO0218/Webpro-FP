// Package services contains core business logic and external API clients.
//
// File: judge0.go
// Purpose: External API client for Judge0 CE code compilation and execution.
// Owner: Hussein
// Expected: Implement HTTP calls to Judge0 CE with timeouts, sandbox limits, and token auth.
package services

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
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

type judge0SubmissionPayload struct {
	LanguageID     int     `json:"language_id"`
	SourceCode     string  `json:"source_code"`
	Stdin          string  `json:"stdin,omitempty"`
	ExpectedOutput string  `json:"expected_output,omitempty"`
	CPUTimeLimit   float64 `json:"cpu_time_limit,omitempty"`
	MemoryLimitKB  int     `json:"memory_limit,omitempty"`
}

type judge0SubmissionResponse struct {
	Token         string `json:"token"`
	Stdout        string `json:"stdout"`
	Stderr        string `json:"stderr"`
	CompileOutput string `json:"compile_output"`
	Time          string `json:"time"`
	Memory        int    `json:"memory"`
	Status        *struct {
		ID          int    `json:"id"`
		Description string `json:"description"`
	} `json:"status"`
	ExitCode *int    `json:"exit_code"`
	Message  *string `json:"message"`
}

type judge0BatchRequest struct {
	Submissions []judge0SubmissionPayload `json:"submissions"`
}

type judge0BatchResponse struct {
	Submissions []judge0SubmissionResponse `json:"submissions"`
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

func b64Encode(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

func b64Decode(s string) string {
	if s == "" {
		return ""
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil {
		return s
	}
	return string(b)
}

func toPayload(req RunCodeRequest) judge0SubmissionPayload {
	p := judge0SubmissionPayload{
		LanguageID: req.LanguageID,
		SourceCode: b64Encode(req.SourceCode),
	}
	if req.Stdin != "" {
		p.Stdin = b64Encode(req.Stdin)
	}
	if req.ExpectedOutput != "" {
		p.ExpectedOutput = b64Encode(req.ExpectedOutput)
	}
	if req.CPUTimeLimit > 0 {
		p.CPUTimeLimit = req.CPUTimeLimit
	} else {
		p.CPUTimeLimit = defaultCPUTimeLimitSec
	}
	if req.MemoryLimitKB > 0 {
		p.MemoryLimitKB = req.MemoryLimitKB
	} else {
		p.MemoryLimitKB = defaultMemoryLimitKB
	}
	return p
}

func toResult(resp judge0SubmissionResponse) RunCodeResult {
	var statusID int
	var statusDesc string
	if resp.Status != nil {
		statusID = resp.Status.ID
		statusDesc = resp.Status.Description
	}
	stderr := b64Decode(resp.Stderr)
	if stderr == "" && resp.CompileOutput != "" {
		stderr = b64Decode(resp.CompileOutput)
	}
	return RunCodeResult{
		Token:    resp.Token,
		StatusID: statusID,
		Status:   statusDesc,
		Stdout:   b64Decode(resp.Stdout),
		Stderr:   stderr,
		TimeSec:  resp.Time,
		MemoryKB: resp.Memory,
		ExitCode: resp.ExitCode,
		Message:  resp.Message,
	}
}

func (c *Judge0Client) doJSON(ctx context.Context, method, path string, body any, out any) error {
	base := strings.TrimRight(c.cfg.BaseURL, "/")
	if base == "" {
		return errors.New("judge0 base URL is empty")
	}

	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, base+path, reader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.cfg.Token != "" {
		req.Header.Set("X-Auth-Token", c.cfg.Token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("judge0 %s %s failed (%d): %s", method, path, resp.StatusCode, strings.TrimSpace(string(msg)))
	}

	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return err
		}
	}
	return nil
}

// RunCode submits a single source file to Judge0 CE and returns its execution result.
func (c *Judge0Client) RunCode(ctx context.Context, req RunCodeRequest) (*RunCodeResult, error) {
	var raw judge0SubmissionResponse
	if err := c.doJSON(ctx, http.MethodPost, "/submissions?base64_encoded=true&wait=true", toPayload(req), &raw); err != nil {
		return nil, err
	}
	res := toResult(raw)
	return &res, nil
}

// RunBatch submits multiple code execution requests to Judge0 CE and returns ordered results.
func (c *Judge0Client) RunBatch(ctx context.Context, reqs []RunCodeRequest) ([]RunCodeResult, error) {
	if len(reqs) == 0 {
		return []RunCodeResult{}, nil
	}

	payloads := make([]judge0SubmissionPayload, len(reqs))
	for i, r := range reqs {
		payloads[i] = toPayload(r)
	}

	var created []struct {
		Token string `json:"token"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/submissions/batch?base64_encoded=true", judge0BatchRequest{Submissions: payloads}, &created); err != nil {
		return nil, err
	}
	if len(created) != len(reqs) {
		return nil, fmt.Errorf("judge0 batch returned %d tokens for %d submissions", len(created), len(reqs))
	}

	tokens := make([]string, len(created))
	for i, item := range created {
		tokens[i] = item.Token
	}

	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		pollTimeout := c.httpClient.Timeout
		if pollTimeout < 30*time.Second {
			pollTimeout = 30 * time.Second
		}
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, pollTimeout)
		defer cancel()
	}

	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()

	for {
		var batch judge0BatchResponse
		query := "/submissions/batch?tokens=" + strings.Join(tokens, ",") + "&base64_encoded=true"
		if err := c.doJSON(ctx, http.MethodGet, query, nil, &batch); err != nil {
			return nil, err
		}

		allDone := len(batch.Submissions) == len(tokens)
		for _, s := range batch.Submissions {
			// Judge0 status IDs 1 (In Queue) and 2 (Processing) mean still running.
			if s.Status == nil || s.Status.ID == 1 || s.Status.ID == 2 {
				allDone = false
				break
			}
		}

		if allDone {
			results := make([]RunCodeResult, len(batch.Submissions))
			for i, s := range batch.Submissions {
				results[i] = toResult(s)
				if results[i].Token == "" && i < len(tokens) {
					results[i].Token = tokens[i]
				}
			}
			return results, nil
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}

// ParseTimeMs converts Judge0's string seconds field (e.g. "0.012") into milliseconds.
func ParseTimeMs(timeSec string) *int {
	if strings.TrimSpace(timeSec) == "" {
		return nil
	}
	sec, err := strconv.ParseFloat(strings.TrimSpace(timeSec), 64)
	if err != nil {
		return nil
	}
	ms := int(sec * 1000)
	return &ms
}
