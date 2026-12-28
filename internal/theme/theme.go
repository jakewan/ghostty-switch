package theme

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/jakewan/ghostty-switch/internal/fzf"
	"github.com/jakewan/ghostty-switch/internal/overrides"
)

// showConfigLimit is how long Ghostty gets to report its config. The theme it
// reports is only a hint, so a slow answer must not hold up the picker for long.
const showConfigLimit = 2 * time.Second

// outputGrace is how much longer to wait for output that a child of ghostty still
// holds open once ghostty itself has ended.
const outputGrace = 100 * time.Millisecond

// Options configures theme browsing behavior.
type Options struct {
	// CuratedThemes is the resolved list of curated theme names.
	CuratedThemes []string
	// All selects from all Ghostty themes instead of the curated list.
	All bool
	// Header returns a line to show with the list, or an empty string for none.
	// It is only called once there is a list to show, since finding what to say
	// can be slow. It may be nil.
	Header func() string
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
		if len(opts.CuratedThemes) == 0 {
			return "", fmt.Errorf("curated-themes not configured (set curated-themes in config or use --all)")
		}
		items = opts.CuratedThemes
	}

	if len(items) == 0 {
		return "", fmt.Errorf("no themes found")
	}

	prompt := "Theme: "
	if opts.All {
		prompt = "Theme (all): "
	}

	header := ""
	if opts.Header != nil {
		header = opts.Header()
	}

	return run(items, prompt, header)
}

// Current returns the theme Ghostty is configured to use, which is empty when no
// theme is set. known is false when there is no telling.
//
// It asks Ghostty first because overrideFile doesn't show a theme set in the user's
// own Ghostty config. When Ghostty can't answer, it takes the theme from
// overrideFile.
func Current(overrideFile string) (name string, known bool) {
	name, err := configuredTheme(showConfigLimit)
	if err == nil {
		return name, true
	}

	settings, err := overrides.Read(overrideFile)
	if err != nil {
		return "", false
	}
	name = settings["theme"]
	return name, name != ""
}

// configuredTheme returns the theme in Ghostty's config files, or an empty string
// if they set none. It stops ghostty after limit, and returns within outputGrace of
// that.
//
// Ghostty's own help says +show-config prints the settings that differ from the
// defaults, so no theme line is taken to mean no theme. If that changed, the picker
// would say there is none when there is one.
//
// The name is what the config says, not proof that the theme loaded: in Ghostty
// 1.4.0, loadTheme in src/config/Config.zig keeps a name it can't find.
func configuredTheme(limit time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()

	cmd := exec.CommandContext(ctx, "ghostty", "+show-config")
	// Without this, Output would wait for as long as a child that outlives ghostty
	// holds its output open.
	cmd.WaitDelay = outputGrace
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("running ghostty +show-config: %w", err)
	}

	for line := range strings.SplitSeq(string(out), "\n") {
		key, value, _ := strings.Cut(line, "=")
		if strings.TrimSpace(key) == "theme" {
			return strings.TrimSpace(value), nil
		}
	}
	return "", nil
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
