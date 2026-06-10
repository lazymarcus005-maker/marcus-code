package tests

import (
	"context"
	"testing"

	"github.com/lazymarcus005/marcus-code/internal/providers"
	"github.com/lazymarcus005/marcus-code/internal/providers/mock"
)

func TestMockProvider(t *testing.T) {
	provider := mock.New()
	resp, err := provider.Complete(context.Background(), providers.CompletionRequest{Prompt: "say ok"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Output != "ok" {
		t.Fatalf("expected ok, got %q", resp.Output)
	}
}
