package profile

import (
	"fmt"
	"io"
	"sort"

	"github.com/jakewan/ghostty-switch/internal/overrides"
)

// Apply writes all settings from the named profile to the override file,
// replacing any existing content.
func Apply(overridePath string, settings map[string]string) error {
	return overrides.Write(overridePath, settings)
}

// List prints available profile names and their settings summary to w.
func List(profiles map[string]map[string]string, w io.Writer) error {
	names := make([]string, 0, len(profiles))
	for name := range profiles {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		p := profiles[name]
		theme := p["theme"]
		font := p["font-family"]

		summary := name
		if theme != "" {
			summary += fmt.Sprintf("  theme=%s", theme)
		}
		if font != "" {
			summary += fmt.Sprintf("  font=%s", font)
		}

		if _, err := fmt.Fprintln(w, summary); err != nil {
			return fmt.Errorf("listing profiles: %w", err)
		}
	}

	return nil
}
