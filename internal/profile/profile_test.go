package profile

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jakewan/ghostty-switch/internal/overrides"
)

func TestApply(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "overrides")

	settings := map[string]string{
		"theme":       "Nord",
		"font-family": "Mono",
		"font-size":   "14",
	}

	if err := Apply(path, settings); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	got, err := overrides.Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	for k, v := range settings {
		if got[k] != v {
			t.Errorf("key %q = %q, want %q", k, got[k], v)
		}
	}
}

func TestApplyReplacesExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "overrides")

	// Write initial settings
	initial := map[string]string{"theme": "Nord", "font-size": "14"}
	if err := Apply(path, initial); err != nil {
		t.Fatalf("Apply initial: %v", err)
	}

	// Apply new profile (should replace entirely)
	newProfile := map[string]string{"theme": "Zen"}
	if err := Apply(path, newProfile); err != nil {
		t.Fatalf("Apply new: %v", err)
	}

	got, err := overrides.Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	if got["theme"] != "Zen" {
		t.Errorf("theme = %q, want \"Zen\"", got["theme"])
	}
	if _, exists := got["font-size"]; exists {
		t.Error("font-size should not persist from previous profile")
	}
}

func TestList(t *testing.T) {
	profiles := map[string]map[string]string{
		"daily": {
			"theme":       "Nord",
			"font-family": "Mono",
		},
		"focus": {
			"theme": "Zen",
		},
		"minimal": {},
	}

	var buf bytes.Buffer
	if err := List(profiles, &buf); err != nil {
		t.Fatalf("List: %v", err)
	}

	output := buf.String()
	lines := strings.Split(strings.TrimSpace(output), "\n")

	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d: %q", len(lines), output)
	}

	// Sorted order: daily, focus, minimal
	if !strings.Contains(lines[0], "daily") {
		t.Errorf("first line should contain 'daily': %q", lines[0])
	}
	if !strings.Contains(lines[0], "theme=Nord") {
		t.Errorf("daily should show theme: %q", lines[0])
	}
	if !strings.Contains(lines[0], "font=Mono") {
		t.Errorf("daily should show font: %q", lines[0])
	}
	if !strings.Contains(lines[1], "focus") {
		t.Errorf("second line should contain 'focus': %q", lines[1])
	}
	if lines[2] != "minimal" {
		t.Errorf("third line should be just 'minimal': %q", lines[2])
	}
}
