package tests

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/lazymarcus005/marcus-code/internal/config"
)

func TestLoadCreatesDefaultConfig(t *testing.T) {
	dir := t.TempDir()
	prev, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(prev) })
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Provider.Default != "mock" {
		t.Fatalf("expected default provider mock, got %s", cfg.Provider.Default)
	}
	if _, err := os.Stat(filepath.Join(dir, ".marcus", "marcus.yaml")); err != nil {
		t.Fatal(err)
	}
}
