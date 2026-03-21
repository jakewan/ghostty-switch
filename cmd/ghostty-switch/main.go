package main

import (
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"sort"

	"github.com/jakewan/ghostty-switch/internal/config"
	"github.com/jakewan/ghostty-switch/internal/font"
	"github.com/jakewan/ghostty-switch/internal/fzf"
	"github.com/jakewan/ghostty-switch/internal/overrides"
	"github.com/jakewan/ghostty-switch/internal/profile"
	"github.com/jakewan/ghostty-switch/internal/theme"
)

const usage = `Usage: ghostty-switch <command> [options]

Commands:
  profile <name>   Apply a named profile
  profile --list   List available profiles
  theme [--all]    Interactive theme picker (fzf)
  font             Interactive font picker (fzf)
  current          Show current override file contents

Options:
  --config PATH    Path to config file (default: $XDG_CONFIG_HOME/ghostty-switch/config.yml)
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	// Global config flag — must appear before the subcommand
	configPath := ""
	for i, arg := range os.Args[1:] {
		if arg == "--config" && i+2 < len(os.Args) {
			configPath = os.Args[i+2]
			// Remove --config and its value from args
			os.Args = append(os.Args[:i+1], os.Args[i+3:]...)
			break
		}
	}

	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	subcmd := os.Args[1]

	// Handle help before loading config
	switch subcmd {
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	}

	cfg, err := loadConfig(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	switch subcmd {
	case "profile":
		runProfile(cfg)
	case "theme":
		runTheme(cfg)
	case "font":
		runFont(cfg)
	case "current":
		runCurrent(cfg)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", subcmd)
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}
}

func loadConfig(explicit string) (*config.Config, error) {
	path := explicit
	if path == "" {
		var err error
		path, err = config.DefaultConfigPath()
		if err != nil {
			return nil, err
		}
	}

	return config.Load(path)
}

func runProfile(cfg *config.Config) {
	fs := flag.NewFlagSet("profile", flag.ExitOnError)
	listFlag := fs.Bool("list", false, "list available profiles")
	_ = fs.Parse(os.Args[2:])

	if *listFlag {
		profile.List(cfg.Profiles, os.Stdout)
		return
	}

	args := fs.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: ghostty-switch profile <name> | --list")
		os.Exit(1)
	}

	name := args[0]
	settings, ok := cfg.Profiles[name]
	if !ok {
		fmt.Fprintf(os.Stderr, "error: unknown profile %q\n", name)
		fmt.Fprintln(os.Stderr, "Available profiles:")
		profile.List(cfg.Profiles, os.Stderr)
		os.Exit(1)
	}

	if err := profile.Apply(cfg.OverrideFile, settings); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Applied profile: %s\n", name)
	fmt.Println("Reload Ghostty with Ctrl+Shift+, to apply.")
}

func runTheme(cfg *config.Config) {
	if err := fzf.RequireBinary(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fs := flag.NewFlagSet("theme", flag.ExitOnError)
	allFlag := fs.Bool("all", false, "browse all Ghostty themes")
	_ = fs.Parse(os.Args[2:])

	selected, err := theme.Browse(theme.Options{
		CuratedPath: cfg.CuratedThemes,
		All:         *allFlag,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if selected == "" {
		fmt.Println("No theme selected.")
		return
	}

	// Read-merge-write to preserve non-theme settings
	existing, err := overrides.Read(cfg.OverrideFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	merged := overrides.Merge(existing, map[string]string{"theme": selected})

	if err := overrides.Write(cfg.OverrideFile, merged); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Theme set to: %s\n", selected)
	fmt.Println("Reload Ghostty with Ctrl+Shift+, to apply.")
}

func runFont(cfg *config.Config) {
	if err := fzf.RequireBinary(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	result, err := font.Browse(font.Options{Fonts: cfg.Fonts})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if result == nil {
		fmt.Println("No font selected.")
		return
	}

	// Read-merge-write to preserve non-font settings
	existing, err := overrides.Read(cfg.OverrideFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	merged := overrides.Merge(existing, result)

	if err := overrides.Write(cfg.OverrideFile, merged); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Font set to: %s %spt\n", result["font-family"], result["font-size"])
	fmt.Println("Reload Ghostty with Ctrl+Shift+, to apply.")
}

func runCurrent(cfg *config.Config) {
	settings, err := overrides.Read(cfg.OverrideFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if len(settings) == 0 {
		fmt.Println("No overrides currently set.")
		return
	}

	// Print in sorted order for deterministic output
	keys := slices.Collect(maps.Keys(settings))
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%s = %s\n", k, settings[k])
	}
}
