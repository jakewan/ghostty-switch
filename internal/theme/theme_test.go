package theme

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// stubGhostty makes a shell script with the given body the only ghostty on PATH,
// or leaves PATH with none if body is empty.
func stubGhostty(t *testing.T, body string) {
	t.Helper()
	dir := t.TempDir()
	if body != "" {
		if err := os.WriteFile(filepath.Join(dir, "ghostty"), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
}

func TestBrowseCurated(t *testing.T) {
	mockFzf := func(items []string, prompt, header string) (string, error) {
		if len(items) != 3 {
			t.Errorf("expected 3 items, got %d: %v", len(items), items)
		}
		if prompt != "Theme: " {
			t.Errorf("prompt = %q, want \"Theme: \"", prompt)
		}
		if header != "Current theme: Nord" {
			t.Errorf("header = %q, want \"Current theme: Nord\"", header)
		}
		return "Nord", nil
	}

	selected, err := Browse(Options{
		CuratedThemes: []string{"Nord", "TokyoNight", "Gruvbox Dark"},
		Header:        func() string { return "Current theme: Nord" },
		FzfRun:        mockFzf,
	})
	if err != nil {
		t.Fatalf("Browse: %v", err)
	}
	if selected != "Nord" {
		t.Errorf("selected = %q, want \"Nord\"", selected)
	}
}

func TestBrowseAllUsesAllPrompt(t *testing.T) {
	var capturedPrompt string
	mockFzf := func(_ []string, prompt, _ string) (string, error) {
		capturedPrompt = prompt
		return "SomeTheme", nil
	}
	stubGhostty(t, "echo 'Nord (resources)'\n")

	if _, err := Browse(Options{
		All:    true,
		FzfRun: mockFzf,
	}); err != nil {
		t.Fatalf("Browse: %v", err)
	}

	if capturedPrompt != "Theme (all): " {
		t.Errorf("prompt = %q, want \"Theme (all): \"", capturedPrompt)
	}
}

func TestBrowseCancelledReturnsEmpty(t *testing.T) {
	mockFzf := func(_ []string, _, _ string) (string, error) {
		return "", nil
	}

	selected, err := Browse(Options{
		CuratedThemes: []string{"Nord"},
		FzfRun:        mockFzf,
	})
	if err != nil {
		t.Fatalf("Browse: %v", err)
	}
	if selected != "" {
		t.Errorf("selected = %q, want empty", selected)
	}
}

func TestBrowseEmptyCuratedThemes(t *testing.T) {
	mockFzf := func(_ []string, _, _ string) (string, error) {
		t.Fatal("fzf should not be called")
		return "", nil
	}

	_, err := Browse(Options{
		Header: func() string {
			t.Error("the header was asked for with nothing to show it with")
			return ""
		},
		FzfRun: mockFzf,
	})
	if err == nil {
		t.Fatal("expected error for empty curated themes")
	}
	if got := err.Error(); got != "curated-themes not configured (set curated-themes in config or use --all)" {
		t.Errorf("error = %q, want curated-themes not configured message", got)
	}
}

func TestCurrent(t *testing.T) {
	tests := []struct {
		name      string
		ghostty   string
		overrides string
		want      string
		wantKnown bool
	}{
		{
			name:      "Ghostty reports a theme",
			ghostty:   "echo 'window-theme = dark'\necho 'theme = Nord'\n",
			overrides: "theme = Dracula\n",
			want:      "Nord",
			wantKnown: true,
		},
		{
			name:      "Ghostty reports no theme",
			ghostty:   "echo 'window-theme = dark'\n",
			overrides: "theme = Dracula\n",
			wantKnown: true,
		},
		{
			name:      "ghostty fails",
			ghostty:   "echo 'theme = Nord'\nexit 1\n",
			overrides: "theme = Dracula\n",
			want:      "Dracula",
			wantKnown: true,
		},
		{
			name:      "no ghostty",
			overrides: "theme = Dracula\n",
			want:      "Dracula",
			wantKnown: true,
		},
		{
			name:      "no ghostty, no theme in the override file",
			overrides: "font-size = 14\n",
		},
		{
			name:      "no ghostty, empty theme in the override file",
			overrides: "theme =\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stubGhostty(t, tt.ghostty)
			path := filepath.Join(t.TempDir(), "overrides")
			if err := os.WriteFile(path, []byte(tt.overrides), 0o644); err != nil {
				t.Fatal(err)
			}

			got, known := Current(path)
			if got != tt.want || known != tt.wantKnown {
				t.Errorf("Current = %q, %v, want %q, %v", got, known, tt.want, tt.wantKnown)
			}
		})
	}
}

func TestCurrentWithUnreadableOverrides(t *testing.T) {
	stubGhostty(t, "")

	if got, known := Current(t.TempDir()); got != "" || known {
		t.Errorf("Current = %q, %v, want nothing known", got, known)
	}
}

// TestConfiguredThemeGivesUp pins the time limit. The sleep keeps the script's
// output open after the script itself is stopped. The command after it matters: a
// shell may replace itself with its last command, leaving no child to do that.
func TestConfiguredThemeGivesUp(t *testing.T) {
	stubGhostty(t, "echo 'theme = Nord'\n/bin/sleep 5\necho done\n")

	start := time.Now()
	// Long enough for the script to reach its sleep, or this tests nothing.
	got, err := configuredTheme(2 * time.Second)
	if err == nil {
		t.Errorf("configuredTheme = %q, want an error", got)
	}
	if took := time.Since(start); took > 3500*time.Millisecond {
		t.Errorf("configuredTheme took %v, want it to stop soon after its limit", took)
	}
}
