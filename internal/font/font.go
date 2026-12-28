package font

import (
	"fmt"
	"strconv"

	"github.com/jakewan/ghostty-switch/internal/config"
	"github.com/jakewan/ghostty-switch/internal/fzf"
)

// Options configures font browsing behavior.
type Options struct {
	Fonts  []config.Font
	FzfRun fzf.RunFunc
}

// Browse launches an interactive font selector and returns the chosen font's
// settings as a key-value map. Returns nil map and nil error if the user
// cancelled.
func Browse(opts Options) (map[string]string, error) {
	run := opts.FzfRun
	if run == nil {
		run = fzf.Run
	}

	if len(opts.Fonts) == 0 {
		return nil, fmt.Errorf("no fonts configured")
	}

	names := make([]string, len(opts.Fonts))
	lookup := make(map[string]config.Font, len(opts.Fonts))
	for i, f := range opts.Fonts {
		names[i] = f.Name
		lookup[f.Name] = f
	}

	selected, err := run(names, "Font: ", "")
	if err != nil {
		return nil, err
	}

	if selected == "" {
		return nil, nil
	}

	font, ok := lookup[selected]
	if !ok {
		return nil, fmt.Errorf("unknown font selection: %q", selected)
	}

	return map[string]string{
		"font-family": font.Family,
		"font-size":   strconv.Itoa(font.Size),
	}, nil
}
