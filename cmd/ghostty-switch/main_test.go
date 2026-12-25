package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// buildBinary builds the ghostty-switch binary into the test temp directory
// and returns the path to the binary.
func buildBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ghostty-switch")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = "."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}
	return bin
}

// writeTestConfig creates a minimal YAML config in dir and returns the path.
func writeTestConfig(t *testing.T, dir string, overridePath string) string {
	t.Helper()
	configPath := filepath.Join(dir, "config.yml")
	content := "override-file: " + overridePath + "\n" +
		"profiles:\n" +
		"  dark:\n" +
		"    theme: Nord\n" +
		"    font-family: JetBrains Mono\n" +
		"  light:\n" +
		"    theme: Gruvbox Light\n"
	if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return configPath
}

func TestCLINoArgs(t *testing.T) {
	bin := buildBinary(t)
	cmd := exec.Command(bin)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected non-zero exit with no args")
	}
	if !strings.Contains(string(out), "Usage:") {
		t.Errorf("expected usage output, got: %s", out)
	}
}

func TestCLIHelp(t *testing.T) {
	bin := buildBinary(t)

	for _, arg := range []string{"-h", "--help", "help"} {
		t.Run(arg, func(t *testing.T) {
			cmd := exec.Command(bin, arg)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%s: %v\n%s", arg, err, out)
			}
			if !strings.Contains(string(out), "Usage:") {
				t.Errorf("expected usage output, got: %s", out)
			}
		})
	}
}

func TestCLIUnknownCommand(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	overridePath := filepath.Join(dir, "overrides")
	configPath := writeTestConfig(t, dir, overridePath)

	cmd := exec.Command(bin, "--config", configPath, "bogus")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected non-zero exit for unknown command")
	}
	if !strings.Contains(string(out), "unknown command: bogus") {
		t.Errorf("expected unknown command message, got: %s", out)
	}
}

func TestCLICurrentEmpty(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	overridePath := filepath.Join(dir, "overrides")
	configPath := writeTestConfig(t, dir, overridePath)

	cmd := exec.Command(bin, "--config", configPath, "current")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("current: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "No overrides currently set.") {
		t.Errorf("expected 'No overrides' message, got: %s", out)
	}
}

func TestCLICurrentSorted(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	overridePath := filepath.Join(dir, "overrides")
	configPath := writeTestConfig(t, dir, overridePath)

	// Write an override file with multiple keys
	content := "# Managed by ghostty-switch\ntheme = Nord\nfont-family = JetBrains Mono\nfont-size = 14\n"
	if err := os.WriteFile(overridePath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(bin, "--config", configPath, "current")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("current: %v\n%s", err, out)
	}

	// Output should be sorted alphabetically by key
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d: %v", len(lines), lines)
	}

	expected := []string{
		"font-family = JetBrains Mono",
		"font-size = 14",
		"theme = Nord",
	}
	for i, want := range expected {
		if lines[i] != want {
			t.Errorf("line %d = %q, want %q", i, lines[i], want)
		}
	}
}

func TestCLIProfileList(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	overridePath := filepath.Join(dir, "overrides")
	configPath := writeTestConfig(t, dir, overridePath)

	cmd := exec.Command(bin, "--config", configPath, "profile", "--list")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("profile --list: %v\n%s", err, out)
	}

	output := string(out)
	if !strings.Contains(output, "dark") || !strings.Contains(output, "light") {
		t.Errorf("expected profile names, got: %s", output)
	}
}

func TestCLIProfileApply(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	overridePath := filepath.Join(dir, "overrides")
	configPath := writeTestConfig(t, dir, overridePath)

	cmd := exec.Command(bin, "--config", configPath, "profile", "dark")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("profile dark: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "Applied profile: dark") {
		t.Errorf("expected applied message, got: %s", out)
	}

	// Verify override file was written
	data, err := os.ReadFile(overridePath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "theme = Nord") {
		t.Errorf("override file missing theme, got: %s", data)
	}
}

func TestCLIProfileApplyClearsListValuedKeys(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	overridePath := filepath.Join(dir, "overrides")
	configPath := writeTestConfig(t, dir, overridePath)

	cmd := exec.Command(bin, "--config", configPath, "profile", "dark")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("profile dark: %v\n%s", err, out)
	}

	data, err := os.ReadFile(overridePath)
	if err != nil {
		t.Fatal(err)
	}

	// The dark profile sets font-family, which Ghostty treats as list-valued.
	// The override file must emit a clearing line before the value line so the
	// override replaces — rather than appends to — the main config's font-family.
	wantPair := "font-family =\nfont-family = JetBrains Mono\n"
	if !strings.Contains(string(data), wantPair) {
		t.Errorf("override file missing clearing+value pair %q, got:\n%s", wantPair, data)
	}
}

func TestCLIConfigFlagWithoutValue(t *testing.T) {
	bin := buildBinary(t)
	cmd := exec.Command(bin, "--config")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected non-zero exit when --config has no value")
	}
	if !strings.Contains(string(out), "Usage:") {
		t.Errorf("expected usage output, got: %s", out)
	}
}

func TestCLIConfigFlagSwallowsSubcommand(t *testing.T) {
	bin := buildBinary(t)
	// When "theme" (a valid subcommand name) follows --config, it is consumed
	// as the config value. The CLI should detect this and emit an actionable error.
	cmd := exec.Command(bin, "--config", "theme")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected non-zero exit when --config swallows a subcommand name")
	}
	output := string(out)
	if !strings.Contains(output, "looks like a subcommand") {
		t.Errorf("expected subcommand-swallowed warning, got: %s", output)
	}
}

func TestCLIConfigSwallowsSubcommandWithTrailing(t *testing.T) {
	bin := buildBinary(t)
	// ghostty-switch --config theme current: --config eats "theme",
	// dispatches "current" with a bad config path. Should detect the
	// swallowed subcommand name before reaching config load.
	cmd := exec.Command(bin, "--config", "theme", "current")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected non-zero exit when --config swallows a subcommand name")
	}
	output := string(out)
	if !strings.Contains(output, "looks like a subcommand") {
		t.Errorf("expected subcommand-swallowed warning, got: %s", output)
	}
}

func TestCLIConfigSwallowsSubcommandAllNames(t *testing.T) {
	bin := buildBinary(t)
	for _, name := range []string{"theme", "profile", "font", "current"} {
		t.Run(name, func(t *testing.T) {
			cmd := exec.Command(bin, "--config", name)
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("expected non-zero exit when --config swallows %q", name)
			}
			output := string(out)
			if !strings.Contains(output, "looks like a subcommand") {
				t.Errorf("expected subcommand-swallowed warning, got: %s", output)
			}
		})
	}
}

func TestCLIGlobalFlagAfterSubcommand(t *testing.T) {
	bin := buildBinary(t)

	tests := []struct {
		name string
		args []string
	}{
		{"double-dash", []string{"profile", "--config", "path"}},
		{"single-dash", []string{"profile", "-config", "path"}},
		{"double-dash-equals", []string{"profile", "--config=path"}},
		{"single-dash-equals", []string{"profile", "-config=path"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(bin, tt.args...)
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatal("expected non-zero exit when global flag appears after subcommand")
			}
			output := string(out)
			if !strings.Contains(output, "must appear before") {
				t.Errorf("expected misplaced-flag warning, got: %s", output)
			}
		})
	}
}

func TestCLIUnknownCommandNotMaskedByFlagCheck(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	overridePath := filepath.Join(dir, "overrides")
	configPath := writeTestConfig(t, dir, overridePath)

	// "bogus --config path" should report "unknown command: bogus",
	// not a misplaced-flag error.
	cmd := exec.Command(bin, "--config", configPath, "bogus", "--config", "other")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected non-zero exit for unknown command")
	}
	output := string(out)
	if !strings.Contains(output, "unknown command: bogus") {
		t.Errorf("expected unknown command message, got: %s", output)
	}
}

func TestCLIProfileUnknown(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	overridePath := filepath.Join(dir, "overrides")
	configPath := writeTestConfig(t, dir, overridePath)

	cmd := exec.Command(bin, "--config", configPath, "profile", "nonexistent")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected non-zero exit for unknown profile")
	}
	if !strings.Contains(string(out), "unknown profile") {
		t.Errorf("expected unknown profile error, got: %s", out)
	}
}

// TestCLIDefaultConfigPath runs the binary without --config and identifies the
// file it read by the profile name it lists. Each case plants decoys in the
// locations that must lose.
func TestCLIDefaultConfigPath(t *testing.T) {
	bin := buildBinary(t)

	const (
		homeConfig   = "home/.config"
		xdgConfig    = "xdg"
		appSupport   = "home/Library/Application Support"
		relativeBase = "relative"
	)

	tests := []struct {
		name string
		// xdg returns the XDG_CONFIG_HOME entry for the environment; nil
		// leaves the variable unset.
		xdg func(root string) string
		// files maps a base directory under the test root to the profile
		// its config defines.
		files map[string]string
		want  string
	}{
		{
			name:  "absolute XDG_CONFIG_HOME is used over ~/.config",
			xdg:   func(root string) string { return filepath.Join(root, xdgConfig) },
			files: map[string]string{xdgConfig: "from-xdg", homeConfig: "from-home", appSupport: "from-app-support"},
			want:  "from-xdg",
		},
		{
			name:  "unset XDG_CONFIG_HOME falls back to ~/.config",
			files: map[string]string{homeConfig: "from-home", appSupport: "from-app-support"},
			want:  "from-home",
		},
		{
			name:  "empty XDG_CONFIG_HOME falls back to ~/.config",
			xdg:   func(string) string { return "" },
			files: map[string]string{homeConfig: "from-home", appSupport: "from-app-support"},
			want:  "from-home",
		},
		{
			name:  "relative XDG_CONFIG_HOME is ignored",
			xdg:   func(string) string { return relativeBase },
			files: map[string]string{relativeBase: "from-relative", homeConfig: "from-home", appSupport: "from-app-support"},
			want:  "from-home",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			for base, profileName := range tt.files {
				dir := filepath.Join(root, base, "ghostty-switch")
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				content := "override-file: " + filepath.Join(root, "overrides") + "\n" +
					"profiles:\n  " + profileName + ":\n    theme: Nord\n"
				if err := os.WriteFile(filepath.Join(dir, "config.yml"), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			cmd := exec.Command(bin, "profile", "--list")
			cmd.Dir = root
			cmd.Env = []string{"HOME=" + filepath.Join(root, "home")}
			if tt.xdg != nil {
				cmd.Env = append(cmd.Env, "XDG_CONFIG_HOME="+tt.xdg(root))
			}

			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("profile --list: %v\n%s", err, out)
			}
			if !strings.Contains(string(out), tt.want) {
				t.Errorf("listed profiles = %q, want %q", out, tt.want)
			}
		})
	}
}

// TestCLIIgnoresApplicationSupportConfig pins that a config present only in the
// macOS Application Support directory is not picked up as a fallback.
func TestCLIIgnoresApplicationSupportConfig(t *testing.T) {
	bin := buildBinary(t)
	home := t.TempDir()
	oldDir := filepath.Join(home, "Library", "Application Support", "ghostty-switch")
	if err := os.MkdirAll(oldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestConfig(t, oldDir, filepath.Join(home, "overrides"))

	cmd := exec.Command(bin, "profile", "--list")
	cmd.Env = []string{"HOME=" + home}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected non-zero exit, got: %s", out)
	}
	if want := filepath.Join(home, ".config", "ghostty-switch", "config.yml"); !strings.Contains(string(out), want) {
		t.Errorf("error should name %s, got: %s", want, out)
	}
}

// TestCLIReloadHint pins that every command that writes the override file names
// the reload shortcut that works on the platform it runs on.
func TestCLIReloadHint(t *testing.T) {
	bin := buildBinary(t)

	want := "Reload Ghostty with Ctrl+Shift+, to apply."
	if runtime.GOOS == "darwin" {
		want = "Reload Ghostty with Cmd+Shift+, to apply."
	}

	// Stand in for fzf with a script that selects the first item.
	stubDir := t.TempDir()
	stub := "#!/bin/sh\nread -r first\nprintf '%s\\n' \"$first\"\n"
	if err := os.WriteFile(filepath.Join(stubDir, "fzf"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		args    []string
		applied string
	}{
		{"profile", []string{"profile", "dark"}, "Applied profile: dark"},
		{"theme", []string{"theme"}, "Theme set to: Nord"},
		{"font", []string{"font"}, "Font set to: JetBrains Mono 14pt"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			configPath := filepath.Join(dir, "config.yml")
			content := "override-file: " + filepath.Join(dir, "overrides") + "\n" +
				"curated-themes:\n  - Nord\n" +
				"fonts:\n  - name: JetBrains\n    family: JetBrains Mono\n    size: 14\n" +
				"profiles:\n  dark:\n    theme: Nord\n"
			if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}

			cmd := exec.Command(bin, append([]string{"--config", configPath}, tt.args...)...)
			cmd.Env = []string{"HOME=" + dir, "PATH=" + stubDir}
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%s: %v\n%s", tt.name, err, out)
			}
			if got, want := string(out), tt.applied+"\n"+want+"\n"; got != want {
				t.Errorf("output = %q, want %q", got, want)
			}
		})
	}
}

// TestReloadHint covers both platforms' shortcuts regardless of where the
// tests run.
func TestReloadHint(t *testing.T) {
	tests := []struct {
		goos string
		want string
	}{
		{"darwin", "Reload Ghostty with Cmd+Shift+, to apply."},
		{"linux", "Reload Ghostty with Ctrl+Shift+, to apply."},
	}

	for _, tt := range tests {
		t.Run(tt.goos, func(t *testing.T) {
			if got := reloadHint(tt.goos); got != tt.want {
				t.Errorf("reloadHint(%q) = %q, want %q", tt.goos, got, tt.want)
			}
		})
	}
}
