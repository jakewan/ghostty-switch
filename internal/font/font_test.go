package font

import (
	"testing"

	"github.com/jakewan/ghostty-switch/internal/config"
)

func TestBrowse(t *testing.T) {
	fonts := []config.Font{
		{Name: "Ubuntu Mono (14)", Family: "UbuntuMono Nerd Font", Size: 14},
		{Name: "JetBrains (18)", Family: "JetBrains Mono", Size: 18},
	}

	mockFzf := func(items []string, prompt, _ string) (string, error) {
		if len(items) != 2 {
			t.Errorf("expected 2 items, got %d", len(items))
		}
		if prompt != "Font: " {
			t.Errorf("prompt = %q, want \"Font: \"", prompt)
		}
		return "JetBrains (18)", nil
	}

	result, err := Browse(Options{Fonts: fonts, FzfRun: mockFzf})
	if err != nil {
		t.Fatalf("Browse: %v", err)
	}

	if result["font-family"] != "JetBrains Mono" {
		t.Errorf("font-family = %q, want \"JetBrains Mono\"", result["font-family"])
	}
	if result["font-size"] != "18" {
		t.Errorf("font-size = %q, want \"18\"", result["font-size"])
	}
}

func TestBrowseCancelled(t *testing.T) {
	fonts := []config.Font{
		{Name: "Mono", Family: "Mono", Size: 14},
	}

	mockFzf := func(_ []string, _, _ string) (string, error) {
		return "", nil
	}

	result, err := Browse(Options{Fonts: fonts, FzfRun: mockFzf})
	if err != nil {
		t.Fatalf("Browse: %v", err)
	}
	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}
}

func TestBrowseNoFonts(t *testing.T) {
	mockFzf := func(_ []string, _, _ string) (string, error) {
		t.Fatal("fzf should not be called")
		return "", nil
	}

	_, err := Browse(Options{FzfRun: mockFzf})
	if err == nil {
		t.Fatal("expected error for no fonts")
	}
}
