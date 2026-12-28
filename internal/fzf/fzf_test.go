package fzf

import (
	"os"
	"path/filepath"
	"strings"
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

// stubFzf puts an fzf on PATH that prints output and exits with the given
// status, so Run can be tested without an interactive picker.
func stubFzf(t *testing.T, output, status string) {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\nprintf '%s\\n' '" + output + "'\nexit " + status + "\n"
	if err := os.WriteFile(filepath.Join(dir, "fzf"), []byte(script), 0o755); err != nil {
		t.Fatalf("writing fzf stub: %v", err)
	}
	t.Setenv("PATH", dir)
}

func TestRunExitStatus(t *testing.T) {
	tests := []struct {
		name    string
		output  string
		status  string
		want    string
		wantErr string
	}{
		{name: "selection", output: "Nord", status: "0", want: "Nord"},
		{name: "no match", status: "1"},
		{name: "cancelled", status: "130"},
		{name: "fzf error", status: "2", wantErr: "fzf: exit status 2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stubFzf(t, tt.output, tt.status)

			got, err := Run([]string{"Nord", "Zenburn"}, "Theme: ", "")

			if tt.wantErr == "" && err != nil {
				t.Fatalf("Run: %v", err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("error = %v, want one containing %q", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("selected = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRunHeader(t *testing.T) {
	tests := []struct {
		name   string
		header string
		want   string
	}{
		{name: "given", header: "Current theme: Nord", want: "--prompt|Theme: |--header|Current theme: Nord|"},
		{name: "empty", want: "--prompt|Theme: |"},
		{name: "not allowed in an argument", header: "Current theme: No\x00rd", want: "--prompt|Theme: |"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			// Print the arguments as the selection, so that Run returns them.
			script := "#!/bin/sh\nprintf '%s|' \"$@\"\n"
			if err := os.WriteFile(filepath.Join(dir, "fzf"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir)

			got, err := Run([]string{"Nord"}, "Theme: ", tt.header)
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			if got != tt.want {
				t.Errorf("fzf arguments = %q, want %q", got, tt.want)
			}
		})
	}
}
