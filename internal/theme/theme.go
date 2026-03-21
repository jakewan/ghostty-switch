package theme

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/jakewan/ghostty-switch/internal/fzf"
)

// Options configures theme browsing behavior.
type Options struct {
	// CuratedPath is the path to the curated themes file.
	CuratedPath string
	// All selects from all Ghostty themes instead of the curated list.
	All bool
	// FzfRun allows injecting a mock fzf function for testing.
	FzfRun fzf.RunFunc
}

// Browse launches an interactive theme selector and returns the chosen theme.
// Returns empty string if the user cancelled.
func Browse(opts Options) (string, error) {
	run := opts.FzfRun
	if run == nil {
		run = fzf.Run
	}

	var items []string
	var err error

	if opts.All {
		items, err = listAllThemes()
		if err != nil {
			return "", err
		}
	} else {
		if opts.CuratedPath == "" {
			return "", fmt.Errorf("curated-themes path not configured (set curated-themes in config or use --all)")
		}
		items, err = readCuratedThemes(opts.CuratedPath)
		if err != nil {
			return "", err
		}
	}

	if len(items) == 0 {
		return "", fmt.Errorf("no themes found")
	}

	prompt := "Theme: "
	if opts.All {
		prompt = "Theme (all): "
	}

	return run(items, prompt)
}

// listAllThemes runs ghostty +list-themes and parses the output.
func listAllThemes() ([]string, error) {
	cmd := exec.Command("ghostty", "+list-themes")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("running ghostty +list-themes: %w", err)
	}

	var themes []string
	for line := range strings.SplitSeq(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Strip " (resources)" suffix from theme names
		line = strings.TrimSuffix(line, " (resources)")
		themes = append(themes, line)
	}

	return themes, nil
}

// readCuratedThemes reads theme names from the curated file, skipping
// comments and blank lines.
func readCuratedThemes(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening curated themes: %w", err)
	}
	defer func() { _ = f.Close() }()

	var themes []string
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		themes = append(themes, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading curated themes: %w", err)
	}

	return themes, nil
}
