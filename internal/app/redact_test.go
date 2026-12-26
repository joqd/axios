package app

import (
	"errors"
	"strings"
	"testing"
)

func TestRedactErrorRemovesToken(t *testing.T) {
	const token = "123456:SECRET-token"
	err := redactError(errors.New("Post https://api.telegram.org/bot"+token+"/getMe: connection refused"), token)

	if strings.Contains(err.Error(), token) {
		t.Fatalf("redacted error still contains the token: %v", err)
	}
	if !strings.Contains(err.Error(), "[REDACTED]") {
		t.Fatalf("redacted error = %v, want [REDACTED] marker", err)
	}
	if errors.Unwrap(err) != nil {
		t.Fatal("redacted error must not expose the original error through Unwrap")
	}
}
