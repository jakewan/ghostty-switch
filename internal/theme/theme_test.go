package theme

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBrowseCurated(t *testing.T) {
	dir := t.TempDir()
	curatedPath := filepath.Join(dir, "themes-curated")

	content := "# Cool tones\nNord\nTokyoNight\n\n# Warm\nGruvbox Dark\n"
	if err := os.WriteFile(curatedPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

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
		CuratedPath: curatedPath,
		FzfRun:      mockFzf,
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

	_, _ = Browse(Options{
		All:    true,
		FzfRun: mockFzf,
	})

	if capturedPrompt != "Theme (all): " {
		t.Errorf("prompt = %q, want \"Theme (all): \"", capturedPrompt)
	}
}

func TestBrowseCancelledReturnsEmpty(t *testing.T) {
	dir := t.TempDir()
	curatedPath := filepath.Join(dir, "themes-curated")
	if err := os.WriteFile(curatedPath, []byte("Nord\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	mockFzf := func(_ []string, _ string) (string, error) {
		return "", nil
	}

	selected, err := Browse(Options{
		CuratedPath: curatedPath,
		FzfRun:      mockFzf,
	})
	if err != nil {
		t.Fatalf("Browse: %v", err)
	}
	if selected != "" {
		t.Errorf("selected = %q, want empty", selected)
	}
}

func TestBrowseMissingCuratedFile(t *testing.T) {
	mockFzf := func(_ []string, _ string) (string, error) {
		t.Fatal("fzf should not be called")
		return "", nil
	}

	_, err := Browse(Options{
		CuratedPath: "/nonexistent/themes",
		FzfRun:      mockFzf,
	})
	if err == nil {
		t.Fatal("expected error for missing curated file")
	}
}

func TestBrowseEmptyCuratedPath(t *testing.T) {
	mockFzf := func(_ []string, _ string) (string, error) {
		t.Fatal("fzf should not be called")
		return "", nil
	}

	_, err := Browse(Options{
		CuratedPath: "",
		FzfRun:      mockFzf,
	})
	if err == nil {
		t.Fatal("expected error for empty curated path")
	}
	if got := err.Error(); got != "curated-themes path not configured (set curated-themes in config or use --all)" {
		t.Errorf("error = %q, want curated-themes not configured message", got)
	}
}

func TestReadCuratedThemes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "themes")

	content := "# Comment\n\nNord\nTokyoNight\n# Another\nGruvbox Dark\n\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	themes, err := readCuratedThemes(path)
	if err != nil {
		t.Fatalf("readCuratedThemes: %v", err)
	}

	expected := []string{"Nord", "TokyoNight", "Gruvbox Dark"}
	if len(themes) != len(expected) {
		t.Fatalf("expected %d themes, got %d", len(expected), len(themes))
	}
	for i, want := range expected {
		if themes[i] != want {
			t.Errorf("themes[%d] = %q, want %q", i, themes[i], want)
		}
	}
}
