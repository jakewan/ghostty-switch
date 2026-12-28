package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"runtime"
	"slices"
	"sort"
	"strings"

	"github.com/jakewan/ghostty-switch/internal/config"
	"github.com/jakewan/ghostty-switch/internal/font"
	"github.com/jakewan/ghostty-switch/internal/fzf"
	"github.com/jakewan/ghostty-switch/internal/overrides"
	"github.com/jakewan/ghostty-switch/internal/profile"
	"github.com/jakewan/ghostty-switch/internal/reload"
	"github.com/jakewan/ghostty-switch/internal/theme"
)

type subcommandHandler func(cfg *config.Config, args []string)

var subcommands = map[string]subcommandHandler{
	"profile": runProfile,
	"theme":   runTheme,
	"font":    runFont,
	"current": runCurrent,
	"reset":   runReset,
}

const usage = `Usage: ghostty-switch [--config PATH] <command> [options]

Commands:
  profile <name>   Apply a named profile
  profile --list   List available profiles
  theme [--all]    Interactive theme picker (fzf)
  font             Interactive font picker (fzf)
  current          Show current override file contents
  reset            Clear all overrides

Global options, given before the command:
  --config PATH    Path to config file (default: $XDG_CONFIG_HOME/ghostty-switch/config.yml,
                   or ~/.config/ghostty-switch/config.yml when that is unset or not absolute)
`

func main() {
	globalFlags := flag.NewFlagSet("ghostty-switch", flag.ContinueOnError)
	configFlag := globalFlags.String("config", "", "path to config file")
	globalFlags.Usage = func() {} // suppress default; we print our own

	if err := globalFlags.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Print(usage)
			return
		}
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	remaining := globalFlags.Args()

	// Asking for help wins over any mistake but a global flag that did not parse,
	// so look for it before checking or loading anything else.
	if asksForHelp(remaining) {
		fmt.Print(usage)
		return
	}

	// Detect when --config swallows a subcommand name as its value
	if _, ok := subcommands[*configFlag]; *configFlag != "" && ok {
		fmt.Fprintf(os.Stderr, "error: --config value %q looks like a subcommand — did you forget the config path?\n", *configFlag)
		fmt.Fprintf(os.Stderr, "  try: ghostty-switch --config <path> %s ...\n", *configFlag)
		fmt.Fprintf(os.Stderr, "  or, for a config file named %q: ghostty-switch --config ./%s <command>\n\n", *configFlag, *configFlag)
		os.Exit(1)
	}

	if len(remaining) < 1 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	subcmd := remaining[0]
	subcmdArgs := remaining[1:]

	// Only check for misplaced global flags on recognized subcommands,
	// so unknown commands still get the "unknown command" error.
	if _, ok := subcommands[subcmd]; ok {
		checkForMisplacedGlobalFlags(subcmd, beforeBareDashes(subcmdArgs))
	}

	rejectEmptyConfigPath(globalFlags)

	cfg, err := loadConfig(*configFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	handler, ok := subcommands[subcmd]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", subcmd)
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}
	handler(cfg, dropLateBareDashes(subcmdArgs))
}

// beforeBareDashes returns the args that can be options: those before a bare --,
// which marks everything after it as a plain argument. Any of them that looks like
// an option is one while no subcommand has a flag that takes a value.
func beforeBareDashes(args []string) []string {
	if i := slices.Index(args, "--"); i >= 0 {
		return args[:i]
	}
	return args
}

// dropLateBareDashes removes a bare -- that follows a plain argument. The flag
// package has stopped looking for flags by then, so it would leave the -- to be
// taken for an argument itself.
func dropLateBareDashes(args []string) []string {
	options := beforeBareDashes(args)
	if len(options) == len(args) || !slices.ContainsFunc(options, isPlainArg) {
		return args
	}
	return slices.Concat(options, args[len(options)+1:])
}

// isPlainArg reports whether the flag package stops at arg instead of parsing it
// as a flag.
func isPlainArg(arg string) bool {
	return len(arg) < 2 || arg[0] != '-'
}

// asksForHelp reports whether args, a subcommand and what follows it, ask for
// help. An unknown subcommand doesn't count, so that it is reported as unknown.
func asksForHelp(args []string) bool {
	if len(args) == 0 {
		return false
	}
	if args[0] == "help" || isHelpFlag(args[0]) {
		return true
	}
	_, known := subcommands[args[0]]
	return known && slices.ContainsFunc(beforeBareDashes(args[1:]), isHelpFlag)
}

// isHelpFlag accepts what the flag package takes for a request for help, which
// includes one with a value, whatever the value is.
func isHelpFlag(arg string) bool {
	name, _, _ := strings.Cut(arg, "=")
	switch name {
	case "-h", "--h", "-help", "--help":
		return true
	}
	return false
}

// checkForMisplacedGlobalFlags exits with a hint if a global flag is anywhere in
// args.
func checkForMisplacedGlobalFlags(subcmd string, args []string) {
	globalFlagNames := []string{"--config", "-config"}
	for _, arg := range args {
		for _, gf := range globalFlagNames {
			if arg == gf || strings.HasPrefix(arg, gf+"=") {
				fmt.Fprintf(os.Stderr, "error: %s is a global flag and must appear before the %q subcommand\n", gf, subcmd)
				fmt.Fprintf(os.Stderr, "  try: ghostty-switch %s <value> %s ...\n\n", gf, subcmd)
				os.Exit(1)
			}
		}
	}
}

// rejectEmptyConfigPath exits with an error if --config was given an empty value,
// as a script with an unset variable gives it. loadConfig would take that for no
// --config at all and use the default config.
func rejectEmptyConfigPath(globalFlags *flag.FlagSet) {
	globalFlags.Visit(func(f *flag.Flag) {
		if f.Name == "config" && strings.TrimSpace(f.Value.String()) == "" {
			fmt.Fprintln(os.Stderr, "error: --config was given an empty path")
			fmt.Fprintln(os.Stderr, "Give it a path, or leave it out to use the default config.")
			os.Exit(1)
		}
	})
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

// parseFlags parses a subcommand's flags. The flag sets use flag.ExitOnError, so
// Parse exits by itself on a bad flag; the check keeps that outcome if one ever
// stops doing so.
func parseFlags(fs *flag.FlagSet, args []string) {
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
}

// rejectExtraArgs exits with an error if fs was left with more than allowed
// arguments. Flag parsing stops at the first plain argument, so a flag after one
// is caught here too.
func rejectExtraArgs(fs *flag.FlagSet, allowed int) {
	if fs.NArg() <= allowed {
		return
	}
	fmt.Fprintf(os.Stderr, "error: unexpected argument %q for %q\n", fs.Arg(allowed), fs.Name())
	fmt.Fprintln(os.Stderr, `Run "ghostty-switch --help" for usage.`)
	os.Exit(1)
}

func runProfile(cfg *config.Config, args []string) {
	fs := flag.NewFlagSet("profile", flag.ExitOnError)
	listFlag := fs.Bool("list", false, "list available profiles")
	parseFlags(fs, args)

	if *listFlag {
		rejectExtraArgs(fs, 0)
		if err := profile.List(cfg.Profiles, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	positional := fs.Args()
	if len(positional) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: ghostty-switch profile <name> | --list")
		os.Exit(1)
	}

	rejectExtraArgs(fs, 1)

	name := positional[0]
	settings, ok := cfg.Profiles[name]
	if !ok {
		fmt.Fprintf(os.Stderr, "error: unknown profile %q\n", name)
		fmt.Fprintln(os.Stderr, "Available profiles:")
		if err := profile.List(cfg.Profiles, os.Stderr); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
		}
		os.Exit(1)
	}

	if err := profile.Apply(cfg.OverrideFile, settings); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Applied profile: %s\n", name)
	reloadGhostty()
}

func runTheme(cfg *config.Config, args []string) {
	fs := flag.NewFlagSet("theme", flag.ExitOnError)
	allFlag := fs.Bool("all", false, "browse all Ghostty themes")
	parseFlags(fs, args)
	rejectExtraArgs(fs, 0)

	if err := fzf.RequireBinary(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	var themes []string
	if !*allFlag {
		var err error
		themes, err = cfg.CuratedThemes.Resolve()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	}

	selected, err := theme.Browse(theme.Options{
		CuratedThemes: themes,
		All:           *allFlag,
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
	reloadGhostty()
}

func runFont(cfg *config.Config, args []string) {
	fs := flag.NewFlagSet("font", flag.ExitOnError)
	parseFlags(fs, args)
	rejectExtraArgs(fs, 0)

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
	reloadGhostty()
}

func runCurrent(cfg *config.Config, args []string) {
	fs := flag.NewFlagSet("current", flag.ExitOnError)
	parseFlags(fs, args)
	rejectExtraArgs(fs, 0)

	settings, err := overrides.Read(cfg.OverrideFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if err := printCurrent(os.Stdout, settings); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

// printCurrent prints settings to w, one per line, or a message when there are
// none. It stops at the first failed write and returns the error.
func printCurrent(w io.Writer, settings map[string]string) error {
	if len(settings) == 0 {
		if _, err := fmt.Fprintln(w, "No overrides currently set."); err != nil {
			return fmt.Errorf("printing current overrides: %w", err)
		}
		return nil
	}

	// Print in sorted order for deterministic output
	keys := slices.Collect(maps.Keys(settings))
	sort.Strings(keys)
	for _, k := range keys {
		if _, err := fmt.Fprintf(w, "%s = %s\n", k, settings[k]); err != nil {
			return fmt.Errorf("printing current overrides: %w", err)
		}
	}
	return nil
}

func runReset(cfg *config.Config, args []string) {
	fs := flag.NewFlagSet("reset", flag.ExitOnError)
	parseFlags(fs, args)
	rejectExtraArgs(fs, 0)

	// Clear and reload without checking whether anything is set. The file can't
	// answer that: Ghostty may not have reloaded since an earlier reset, and it
	// applies lines that overrides.Read skips, such as a bare key, which turns an
	// on/off setting on (see parseIntoField in Ghostty's src/cli/args.zig).
	// Stopping there would leave those settings in effect.
	//
	// Empty the file rather than remove it. Ghostty reports an error for a
	// config-file that doesn't exist unless its path starts with "?" (see
	// loadRecursiveFiles in Ghostty's src/config/Config.zig), so removing it would
	// give anyone without the "?" an error on every reload. Removing it would also
	// break a symlink kept there.
	if err := overrides.Write(cfg.OverrideFile, nil); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Cleared all overrides.")
	reloadGhostty()
}

// reloadGhostty asks the Ghostty this command runs in to pick up a change that
// was just written. The change is already saved, so when Ghostty can't be asked,
// this says how to reload by hand rather than failing.
func reloadGhostty() {
	err := reload.Request(reload.Options{
		Program: os.Getenv("TERM_PROGRAM"),
		Version: os.Getenv("TERM_PROGRAM_VERSION"),
		Parent:  os.Getppid(),
		Lookup:  reload.Lookup,
		Signal:  reload.Signal,
	})
	if err != nil {
		fmt.Println(reloadHint(runtime.GOOS))
		return
	}
	fmt.Println("Asked Ghostty to reload its config.")
}

// reloadHint returns the instruction shown when Ghostty was not reloaded, naming
// Ghostty's default reload_config keybind for goos.
func reloadHint(goos string) string {
	modifier := "Ctrl"
	if goos == "darwin" {
		modifier = "Cmd"
	}
	return "Reload Ghostty with " + modifier + "+Shift+, to apply."
}
