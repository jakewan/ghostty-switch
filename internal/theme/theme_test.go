package theme

import (
	"os/exec"
	"testing"
)

func TestBrowseCurated(t *testing.T) {
	mockFzf := func(items []string, prompt string) (string, error) {
		if len(items) != 3 {
			t.Errorf("expected 3 items, got %d: %v", len(items), items)
		}
		if prompt != "Theme: " {
			t.Errorf("prompt = %q, want \"Theme: \"", prompt)
		}
		return "Nord", nil
	}

	selected, err := Browse(Options{
		CuratedThemes: []string{"Nord", "TokyoNight", "Gruvbox Dark"},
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
	mockFzf := func(items []string, prompt string) (string, error) {
		capturedPrompt = prompt
		return "SomeTheme", nil
	}

	// We can't easily test listAllThemes without ghostty installed,
	// but we can test the prompt behavior by providing a curated path
	// that won't be used in --all mode. This test will fail in CI
	// without ghostty. Skip if ghostty is not available.
	if _, err := exec.LookPath("ghostty"); err != nil {
		t.Skip("ghostty not installed, skipping --all test")
	}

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
	mockFzf := func(_ []string, _ string) (string, error) {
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
	mockFzf := func(_ []string, _ string) (string, error) {
		t.Fatal("fzf should not be called")
		return "", nil
	}

	_, err := Browse(Options{
		FzfRun: mockFzf,
	})
	if err == nil {
		t.Fatal("expected error for empty curated themes")
	}
	if got := err.Error(); got != "curated-themes not configured (set curated-themes in config or use --all)" {
		t.Errorf("error = %q, want curated-themes not configured message", got)
	}
}
