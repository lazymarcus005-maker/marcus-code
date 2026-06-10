package tests

import (
	"strings"
	"testing"

	"github.com/lazymarcus005/marcus-code/internal/security"
)

func TestRedact(t *testing.T) {
	output := security.Redact("api_key=123 token=abc")
	if strings.Contains(output, "api_key") || strings.Contains(output, "token") {
		t.Fatalf("expected keys to be redacted, got %q", output)
	}
}
