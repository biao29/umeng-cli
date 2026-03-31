package errors

import (
	"fmt"
	"testing"
)

func TestCLIError_Error(t *testing.T) {
	err := &CLIError{Message: "test error"}
	if err.Error() != "test error" {
		t.Errorf("got %q, want %q", err.Error(), "test error")
	}
}

func TestCLIError_ErrorWithCause(t *testing.T) {
	cause := fmt.Errorf("root cause")
	err := &CLIError{Message: "test error", Cause: cause}
	if err.Error() != "test error: root cause" {
		t.Errorf("got %q", err.Error())
	}
}

func TestCLIError_Unwrap(t *testing.T) {
	cause := fmt.Errorf("root cause")
	err := &CLIError{Cause: cause}
	if err.Unwrap() != cause {
		t.Error("Unwrap should return cause")
	}
}

func TestNewAuthError(t *testing.T) {
	err := NewAuthError("missing key")
	if err.Code != ExitAuth {
		t.Errorf("Code = %d, want %d", err.Code, ExitAuth)
	}
	if err.Hint == "" {
		t.Error("auth error should have a hint")
	}
}

func TestNewNotFoundError(t *testing.T) {
	err := NewNotFoundError("应用", "abc123")
	if err.Code != ExitNotFound {
		t.Errorf("Code = %d, want %d", err.Code, ExitNotFound)
	}
	if err.CodeName != "not_found" {
		t.Errorf("CodeName = %q", err.CodeName)
	}
}

func TestNewAPIError_StatusMapping(t *testing.T) {
	tests := []struct {
		status   int
		wantCode int
	}{
		{401, ExitAuth},
		{403, ExitAuth},
		{404, ExitNotFound},
		{500, ExitAPI},
	}
	for _, tt := range tests {
		err := NewAPIError(tt.status, "error")
		if err.Code != tt.wantCode {
			t.Errorf("status %d: Code = %d, want %d", tt.status, err.Code, tt.wantCode)
		}
	}
}
