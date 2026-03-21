package fzf

import (
	"os"
	"testing"
)

func TestRequireBinaryFound(t *testing.T) {
	// fzf should be available in the dev environment
	if err := RequireBinary(); err != nil {
		t.Skipf("fzf not installed, skipping: %v", err)
	}
}

func TestRequireBinaryNotFound(t *testing.T) {
	// Temporarily clear PATH so fzf can't be found
	origPath := os.Getenv("PATH")
	t.Setenv("PATH", "")
	defer func() {
		if err := os.Setenv("PATH", origPath); err != nil {
			t.Fatalf("restoring PATH: %v", err)
		}
	}()

	err := RequireBinary()
	if err == nil {
		t.Fatal("expected error when fzf is not on PATH")
	}
	if got := err.Error(); got != "fzf is required but not installed" {
		t.Errorf("error = %q, want %q", got, "fzf is required but not installed")
	}
}

func TestRunFuncType(t *testing.T) {
	// Verify RunFunc signature is compatible with Run
	var fn RunFunc = Run
	_ = fn
}
