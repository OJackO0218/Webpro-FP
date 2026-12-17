package services_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/OJackO0218/Webpro-FP/internal/services"
)

func TestJudge0SandboxLimitsAndCompileOutput(t *testing.T) {
	var captured struct {
		LanguageID    int     `json:"language_id"`
		CPUTimeLimit  float64 `json:"cpu_time_limit"`
		MemoryLimitKB int     `json:"memory_limit"`
		TokenHeader   string
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.TokenHeader = r.Header.Get("X-Auth-Token")
		_ = json.NewDecoder(r.Body).Decode(&captured)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"token":          "tok-compile-err",
			"stdout":         "",
			"stderr":         "",
			"compile_output": base64.StdEncoding.EncodeToString([]byte("error: expected ';'")),
			"time":           "0.000",
			"memory":         0,
			"status": map[string]any{
				"id":          6,
				"description": "Compilation Error",
			},
		})
	}))
	defer srv.Close()

	client := services.NewJudge0Client(services.Judge0Config{
		BaseURL: srv.URL,
		Token:   "secret-test-token",
		Timeout: 5 * time.Second,
	})

	res, err := client.RunCode(context.Background(), services.RunCodeRequest{
		LanguageID: services.Judge0LangC,
		SourceCode: "int main() { return 0 }",
	})
	if err != nil {
		t.Fatalf("RunCode failed: %v", err)
	}

	if captured.TokenHeader != "secret-test-token" {
		t.Errorf("expected X-Auth-Token header, got %q", captured.TokenHeader)
	}
	if captured.CPUTimeLimit <= 0 || captured.MemoryLimitKB <= 0 {
		t.Errorf("expected default sandbox limits to be set, got cpu=%v mem=%d", captured.CPUTimeLimit, captured.MemoryLimitKB)
	}
	if res.Stderr != "error: expected ';'" {
		t.Errorf("expected decoded compile_output in Stderr, got %q", res.Stderr)
	}
}
