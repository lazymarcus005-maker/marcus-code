package tests

import (
	"testing"

	"github.com/lazymarcus005/marcus-code/internal/config"
	"github.com/lazymarcus005/marcus-code/internal/permissions"
)

func TestPermissionPolicy(t *testing.T) {
	policy := permissions.New(config.PermissionConfig{
		DefaultShellPolicy: "ask",
		DenyReadPaths:      []string{".env", "**/*.pem"},
		DenyCommands:       []string{"rm -rf", "curl * | sh"},
	})

	if got := policy.EvaluateRead(".env"); got != permissions.Deny {
		t.Fatalf("expected deny for .env, got %s", got)
	}
	if got := policy.EvaluateRead("main.go"); got != permissions.Allow {
		t.Fatalf("expected allow for main.go, got %s", got)
	}
	if got := policy.EvaluateShell("rm -rf ."); got != permissions.Deny {
		t.Fatalf("expected deny for rm, got %s", got)
	}
	if got := policy.EvaluateShell("go test ./..."); got != permissions.Ask {
		t.Fatalf("expected ask for go test, got %s", got)
	}
}
