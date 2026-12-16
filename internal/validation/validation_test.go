package validation_test

import (
	"strings"
	"testing"

	"github.com/OJackO0218/Webpro-FP/internal/validation"
)

func TestValidateLanguage(t *testing.T) {
	for _, valid := range []string{"c", "cpp", "python", "Python", " CPP "} {
		if err := validation.ValidateLanguage(valid); err != nil {
			t.Errorf("expected %q to be valid, got %v", valid, err)
		}
	}
	for _, invalid := range []string{"", "rust", "javascript", "c++"} {
		if err := validation.ValidateLanguage(invalid); err == nil {
			t.Errorf("expected %q to be invalid", invalid)
		}
	}
}

func TestValidateSourceCode(t *testing.T) {
	if err := validation.ValidateSourceCode("print('hi')"); err != nil {
		t.Fatalf("expected valid code, got %v", err)
	}
	if err := validation.ValidateSourceCode("   \n\t "); err == nil {
		t.Fatalf("expected empty code to fail")
	}
	if err := validation.ValidateSourceCode(strings.Repeat("a", validation.MaxSourceCodeBytes+1)); err == nil {
		t.Fatalf("expected oversized code to fail")
	}
	if err := validation.ValidateSourceCode("int x = 0;\x00"); err == nil {
		t.Fatalf("expected null byte in code to fail")
	}
}

func TestValidateFields(t *testing.T) {
	if err := validation.ValidateUsername("nella_01"); err != nil {
		t.Errorf("expected valid username, got %v", err)
	}
	if err := validation.ValidateUsername("ab"); err == nil {
		t.Errorf("expected too-short username to fail")
	}
	if err := validation.ValidateEmail("user@example.com"); err != nil {
		t.Errorf("expected valid email, got %v", err)
	}
	if err := validation.ValidateEmail("not-an-email"); err == nil {
		t.Errorf("expected invalid email to fail")
	}
	if err := validation.ValidatePassword("12345678"); err != nil {
		t.Errorf("expected valid password, got %v", err)
	}
	if err := validation.ValidatePassword("short"); err == nil {
		t.Errorf("expected short password to fail")
	}
	if err := validation.ValidateRole("admin"); err != nil {
		t.Errorf("expected valid role, got %v", err)
	}
	if err := validation.ValidateRole("superadmin"); err == nil {
		t.Errorf("expected invalid role to fail")
	}
	if err := validation.ValidateMode("bug"); err != nil {
		t.Errorf("expected valid mode, got %v", err)
	}
	if err := validation.ValidateMode("arcade"); err == nil {
		t.Errorf("expected invalid mode to fail")
	}
	if err := validation.ValidateLineNumber(3); err != nil {
		t.Errorf("expected valid line number, got %v", err)
	}
	if err := validation.ValidateLineNumber(0); err == nil {
		t.Errorf("expected 0 line number to fail")
	}
	if err := validation.ValidateQuizAnswer("print"); err != nil {
		t.Errorf("expected valid quiz answer, got %v", err)
	}
	if err := validation.ValidateQuizAnswer("   "); err == nil {
		t.Errorf("expected blank quiz answer to fail")
	}
}
