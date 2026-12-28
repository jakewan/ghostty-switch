package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// standInReport is set in the environment of a copy of this test binary to make
// it act as Ghostty. It names the file that copy reports to.
const standInReport = "GHOSTTY_SWITCH_TEST_STAND_IN_REPORT"

// standInPID tells the stub ps which process is the stand-in.
const standInPID = "GHOSTTY_SWITCH_TEST_STAND_IN_PID"

func TestMain(m *testing.M) {
	if report := os.Getenv(standInReport); report != "" {
		if err := runStandIn(report, os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "stand-in:", err)
			os.Exit(1)
		}
		return
	}

	// When these tests run inside Ghostty, the binary under test would inherit
	// these and ask the developer's own terminal to reload.
	for _, name := range []string{"TERM_PROGRAM", "TERM_PROGRAM_VERSION"} {
		if err := os.Unsetenv(name); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}

// runStandIn runs args as a child process, as Ghostty runs a shell, and writes
// one line to report for each SIGUSR2 it receives.
func runStandIn(report string, args []string) error {
	signals := make(chan os.Signal, 8)
	signal.Notify(signals, syscall.SIGUSR2)

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(entry string) bool {
		return strings.HasPrefix(entry, standInReport+"=")
	}), fmt.Sprintf("%s=%d", standInPID, os.Getpid()))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}

	// A signal is already pending when its sender exits, so this only allows
	// for the Go runtime handing it over.
	var received strings.Builder
	settled := time.After(500 * time.Millisecond)
	for {
		select {
		case <-signals:
			received.WriteString("SIGUSR2\n")
		case <-settled:
			return os.WriteFile(report, []byte(received.String()), 0o644)
		}
	}
}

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

func TestCLICurrentReportsWriteFailure(t *testing.T) {
	bin := buildBinary(t)

	tests := []struct {
		name      string
		overrides string
	}{
		{name: "settings present", overrides: "font-size = 14\ntheme = Nord\n"},
		{name: "no overrides set"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			overridePath := filepath.Join(dir, "overrides")
			configPath := writeTestConfig(t, dir, overridePath)
			if err := os.WriteFile(overridePath, []byte(tt.overrides), 0o644); err != nil {
				t.Fatal(err)
			}

			assertReportsWriteFailure(t, "error: printing current overrides", bin, "--config", configPath, "current")
		})
	}
}

// failAfterWriter accepts a number of writes, then refuses the rest.
type failAfterWriter struct {
	remaining int
}

var errWriteRefused = errors.New("write refused")

func (w *failAfterWriter) Write(p []byte) (int, error) {
	if w.remaining == 0 {
		return 0, errWriteRefused
	}
	w.remaining--
	return len(p), nil
}

func TestPrintCurrentReportsCutOffOutput(t *testing.T) {
	settings := map[string]string{"font-size": "14", "theme": "Nord"}

	err := printCurrent(&failAfterWriter{remaining: 1}, settings)

	if !errors.Is(err, errWriteRefused) {
		t.Errorf("printCurrent = %v, want %v", err, errWriteRefused)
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

func TestCLIProfileListReportsWriteFailure(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	configPath := writeTestConfig(t, dir, filepath.Join(dir, "overrides"))

	assertReportsWriteFailure(t, "error: listing profiles", bin, "--config", configPath, "profile", "--list")
}

// assertReportsWriteFailure runs a command whose standard output refuses every
// write, and checks that it exits 1 with wantStderr in its error output.
func assertReportsWriteFailure(t *testing.T, wantStderr, bin string, args ...string) {
	t.Helper()

	// A file opened read-only refuses every write.
	path := filepath.Join(t.TempDir(), "stdout")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	readOnly, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if cerr := readOnly.Close(); cerr != nil {
			t.Errorf("closing read-only file: %v", cerr)
		}
	})

	var stderr strings.Builder
	cmd := exec.Command(bin, args...)
	cmd.Stdout = readOnly
	cmd.Stderr = &stderr
	err = cmd.Run()

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		t.Errorf("run = %v, want exit status 1", err)
	}
	if !strings.Contains(stderr.String(), wantStderr) {
		t.Errorf("stderr = %q, want it to contain %q", stderr.String(), wantStderr)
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

func TestCLIResetClearsOverrides(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	configPath := writeChangeConfig(t, dir)

	if out, err := exec.Command(bin, "--config", configPath, "reset").CombinedOutput(); err != nil {
		t.Fatalf("reset: %v\n%s", err, out)
	}

	data, err := os.ReadFile(filepath.Join(dir, "overrides"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != overridesHeader {
		t.Errorf("override file = %q, want only the header", data)
	}

	out, err := exec.Command(bin, "--config", configPath, "current").CombinedOutput()
	if err != nil {
		t.Fatalf("current: %v\n%s", err, out)
	}
	if got, want := string(out), "No overrides currently set.\n"; got != want {
		t.Errorf("current after reset = %q, want %q", got, want)
	}
}

// TestCLIResetWhateverTheFileHolds pins that reset clears the file and sees to
// the reload even when no override can be read from it. Ghostty may still be
// showing overrides cleared earlier, and it applies a line such as a bare key
// that this tool does not read as a setting.
func TestCLIResetWhateverTheFileHolds(t *testing.T) {
	bin := buildBinary(t)

	tests := []struct {
		name    string
		missing bool
		content string
	}{
		{name: "missing file", missing: true},
		{name: "empty file"},
		{name: "already reset", content: overridesHeader},
		{name: "bare key", content: "background-blur\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			overridePath := filepath.Join(dir, "overrides")
			configPath := writeTestConfig(t, dir, overridePath)
			if !tt.missing {
				if err := os.WriteFile(overridePath, []byte(tt.content), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			out, err := exec.Command(bin, "--config", configPath, "reset").CombinedOutput()
			if err != nil {
				t.Fatalf("reset: %v\n%s", err, out)
			}
			if got, want := string(out), "Cleared all overrides.\n"+platformHint()+"\n"; got != want {
				t.Errorf("output = %q, want %q", got, want)
			}

			data, err := os.ReadFile(overridePath)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != overridesHeader {
				t.Errorf("override file = %q, want only the header", data)
			}
		})
	}
}

// TestCLIResetKeepsSymlink pins that an override file linked from elsewhere, as
// dotfile managers do, is cleared through the link rather than unlinked.
func TestCLIResetKeepsSymlink(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte(overridesBefore), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "overrides")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	if out, err := exec.Command(bin, "--config", writeTestConfig(t, dir, link), "reset").CombinedOutput(); err != nil {
		t.Fatalf("reset: %v\n%s", err, out)
	}

	if got, err := os.Readlink(link); err != nil || got != target {
		t.Errorf("override file links to %q (%v), want %q", got, err, target)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != overridesHeader {
		t.Errorf("link target = %q, want only the header", data)
	}
}

func TestCLIResetReportsFailure(t *testing.T) {
	bin := buildBinary(t)

	tests := []struct {
		name    string
		prepare func(t *testing.T, overridePath string)
	}{
		{
			name: "a directory",
			prepare: func(t *testing.T, overridePath string) {
				t.Helper()
				if err := os.Mkdir(overridePath, 0o755); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "read-only file",
			prepare: func(t *testing.T, overridePath string) {
				t.Helper()
				if os.Geteuid() == 0 {
					t.Skip("root can write to a read-only file")
				}
				if err := os.WriteFile(overridePath, []byte(overridesBefore), 0o444); err != nil {
					t.Fatal(err)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			overridePath := filepath.Join(dir, "overrides")
			tt.prepare(t, overridePath)

			var stdout, stderr strings.Builder
			cmd := exec.Command(bin, "--config", writeTestConfig(t, dir, overridePath), "reset")
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()

			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
				t.Errorf("run = %v, want exit status 1", err)
			}
			if want := "error: writing override file"; !strings.Contains(stderr.String(), want) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), want)
			}
			if stdout.String() != "" {
				t.Errorf("stdout = %q, want nothing", stdout.String())
			}
		})
	}
}

// TestCLIThemeShowsCurrent pins what the theme picker says about the theme in use,
// and that finding it never keeps the picker from working.
func TestCLIThemeShowsCurrent(t *testing.T) {
	bin := buildBinary(t)

	// reports is a ghostty whose +show-config prints lines.
	reports := func(lines string) string {
		return "case $1 in\n" +
			"+show-config) printf '" + lines + "' ;;\n" +
			"+list-themes) printf 'Zenburn (resources)\\nNord (resources)\\n' ;;\n" +
			"*) exit 1 ;;\nesac\n"
	}

	tests := []struct {
		name string
		// ghostty is the body of the stand-in for ghostty, or empty for none.
		ghostty   string
		overrides string
		args      []string
		want      string // the header, or empty for none
	}{
		{
			name:      "Ghostty's answer wins over the override file",
			ghostty:   reports(`font-size = 14\ntheme = Nord\n`),
			overrides: "theme = Dracula\n",
			want:      "Current theme: Nord",
		},
		{
			name:    "a theme for light and one for dark",
			ghostty: reports(`theme = light:Nord,dark:Zenburn\n`),
			want:    "Current theme: light:Nord,dark:Zenburn",
		},
		{
			name:      "Ghostty has no theme",
			ghostty:   reports(`font-size = 14\n`),
			overrides: "theme = Dracula\n",
			want:      "Current theme: none",
		},
		{
			name:    "a setting whose name only ends in theme",
			ghostty: reports(`window-theme = dark\n`),
			want:    "Current theme: none",
		},
		{
			name:    "every theme",
			ghostty: reports(`theme = Nord\n`),
			args:    []string{"--all"},
			want:    "Current theme: Nord",
		},
		{
			name:      "no ghostty, theme in the override file",
			overrides: "theme = Dracula\n",
			want:      "Current theme: Dracula",
		},
		{
			name:      "ghostty fails, theme in the override file",
			ghostty:   "echo 'theme = Nord'\nexit 1\n",
			overrides: "theme = Dracula\n",
			want:      "Current theme: Dracula",
		},
		{
			name:    "a theme that can't be passed to fzf",
			ghostty: reports(`theme = No\000rd\n`),
		},
		{
			name:      "no ghostty, no theme in the override file",
			overrides: "font-size = 14\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			configPath := writeChangeConfig(t, dir)
			if err := os.WriteFile(filepath.Join(dir, "overrides"), []byte(tt.overrides), 0o644); err != nil {
				t.Fatal(err)
			}
			stubDir := stubFzf(t)
			if tt.ghostty != "" {
				writeStub(t, stubDir, "ghostty", tt.ghostty)
			} else if err := os.Remove(filepath.Join(stubDir, "ghostty")); err != nil {
				t.Fatal(err)
			}

			out := runPicker(t, bin, dir, configPath, stubDir, append([]string{"theme"}, tt.args...)...)

			if !strings.Contains(out, "Theme set to: ") {
				t.Errorf("output = %q, want the selected theme", out)
			}
			if got := fzfHeader(t, dir); got != tt.want {
				t.Errorf("header = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestCLIThemeWithNothingToPick pins that a config without themes is reported
// without asking Ghostty anything first, since that can be slow.
func TestCLIThemeWithNothingToPick(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yml")
	config := "override-file: " + filepath.Join(dir, "overrides") + "\n"
	if err := os.WriteFile(configPath, []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	stubDir := stubFzf(t)
	writeStub(t, stubDir, "ghostty", "echo asked > \"$HOME/ghostty-asked\"\n")

	cmd := exec.Command(bin, "--config", configPath, "theme")
	cmd.Env = []string{"HOME=" + dir, "PATH=" + stubDir}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Error("exit status = 0, want a failure")
	}
	if !strings.Contains(string(out), "curated-themes not configured") {
		t.Errorf("output = %q, want it to say no themes are configured", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "ghostty-asked")); !os.IsNotExist(err) {
		t.Errorf("ghostty was run (stat: %v), want it left alone", err)
	}
}

// TestCLIFontHasNoHeader pins that the font picker is not given the theme.
func TestCLIFontHasNoHeader(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	configPath := writeChangeConfig(t, dir)
	stubDir := stubFzf(t)
	writeStub(t, stubDir, "ghostty", "echo 'theme = Nord'\n")

	runPicker(t, bin, dir, configPath, stubDir, "font")

	if got := fzfHeader(t, dir); got != "" {
		t.Errorf("header = %q, want none", got)
	}
}

// runPicker runs bin with args, dir as its HOME and only stubDir on PATH, and
// returns what it printed.
func runPicker(t *testing.T, bin, dir, configPath, stubDir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(bin, append([]string{"--config", configPath}, args...)...)
	cmd.Env = []string{"HOME=" + dir, "PATH=" + stubDir}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
	return string(out)
}

// fzfHeader returns the header the stand-in for fzf was given, or an empty string
// if it was given none.
func fzfHeader(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "fzf-args"))
	if err != nil {
		t.Fatal(err)
	}
	args := strings.Split(string(data), "\n")
	i := slices.Index(args, "--header")
	if i < 0 {
		return ""
	}
	if args[i+1] == "" {
		t.Error("fzf was given an empty header")
	}
	return args[i+1]
}

// TestCLIPickerReportsUnreadableOverrides pins that the commands that keep the
// other settings give up when they can't read them.
func TestCLIPickerReportsUnreadableOverrides(t *testing.T) {
	bin := buildBinary(t)
	stubDir := stubFzf(t)

	for _, name := range []string{"theme", "font"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			configPath := writeChangeConfig(t, dir)
			overridePath := filepath.Join(dir, "overrides")
			if err := os.Remove(overridePath); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(overridePath, 0o755); err != nil {
				t.Fatal(err)
			}

			var stdout, stderr strings.Builder
			cmd := exec.Command(bin, "--config", configPath, name)
			cmd.Env = []string{"HOME=" + dir, "PATH=" + stubDir}
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()

			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
				t.Errorf("run = %v, want exit status 1", err)
			}
			if want := "error: reading override file"; !strings.Contains(stderr.String(), want) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), want)
			}
			if stdout.String() != "" {
				t.Errorf("stdout = %q, want nothing", stdout.String())
			}
			// Reading the arguments fails the test if the picker never ran.
			if got := fzfHeader(t, dir); got != "" {
				t.Errorf("header = %q, want none", got)
			}
		})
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

// TestCLIConfigFlagEmpty pins that an empty --config, as a script with an unset
// variable passes, is not taken as a request for the default config.
func TestCLIConfigFlagEmpty(t *testing.T) {
	bin := buildBinary(t)
	stubDir := stubFzf(t)

	tests := []struct {
		name string
		args []string
	}{
		{"profile", []string{"--config", "", "profile", "dark"}},
		{"with equals", []string{"--config=", "profile", "dark"}},
		{"only spaces", []string{"--config", "  ", "profile", "dark"}},
		{"theme", []string{"--config", "", "theme"}},
		{"font", []string{"--config", "", "font"}},
		{"current", []string{"--config", "", "current"}},
		{"reset", []string{"--config", "", "reset"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runWithDefaultConfig(t, bin, stubDir, tt.args...)
			got.assertRejected(t, 1, "error: --config was given an empty path\n")
		})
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
	for _, name := range []string{"theme", "profile", "font", "current", "reset"} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			cmd := exec.Command(bin, "--config", name)
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()

			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
				t.Errorf("run = %v, want exit status 1", err)
			}
			if stdout.String() != "" {
				t.Errorf("stdout = %q, want nothing", stdout.String())
			}
			output := stderr.String()
			if !strings.Contains(output, "looks like a subcommand") {
				t.Errorf("expected subcommand-swallowed warning, got: %s", output)
			}
			for _, want := range []string{
				"ghostty-switch --config <path> " + name + " ...\n",
				"ghostty-switch --config ./" + name + " <command>\n",
			} {
				if !strings.Contains(output, want) {
					t.Errorf("output = %q, want it to contain %q", output, want)
				}
			}
		})
	}
}

// TestCLIConfigFileNamedAfterSubcommand pins that the way around the refusal that
// its message gives does work.
func TestCLIConfigFileNamedAfterSubcommand(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	if err := os.Rename(writeChangeConfig(t, dir), filepath.Join(dir, "reset")); err != nil {
		t.Fatal(err)
	}

	bare := exec.Command(bin, "--config", "reset", "current")
	bare.Dir = dir
	out, err := bare.CombinedOutput()
	if err == nil {
		t.Errorf("--config reset: expected non-zero exit, got: %s", out)
	}
	if want := "--config ./reset <command>"; !strings.Contains(string(out), want) {
		t.Errorf("--config reset: output = %q, want it to contain %q", out, want)
	}

	withDir := exec.Command(bin, "--config", "./reset", "current")
	withDir.Dir = dir
	out, err = withDir.CombinedOutput()
	if err != nil {
		t.Fatalf("--config ./reset: %v\n%s", err, out)
	}
	if want := "theme = Before\n"; !strings.Contains(string(out), want) {
		t.Errorf("--config ./reset: output = %q, want it to contain %q", out, want)
	}
}

func TestCLIGlobalFlagAfterSubcommand(t *testing.T) {
	bin := buildBinary(t)
	stubDir := stubFzf(t)

	tests := []struct {
		name string
		args []string
	}{
		{"double-dash", []string{"profile", "--config", "path"}},
		{"single-dash", []string{"profile", "-config", "path"}},
		{"double-dash-equals", []string{"profile", "--config=path"}},
		{"single-dash-equals", []string{"profile", "-config=path"}},
		{"after a profile name", []string{"profile", "dark", "--config", "path"}},
		{"after a profile name, with equals", []string{"profile", "dark", "--config=path"}},
		{"after another flag", []string{"profile", "--list", "--config", "path"}},
		{"theme, after an argument", []string{"theme", "extra", "--config", "path"}},
		{"font, after an argument", []string{"font", "extra", "--config", "path"}},
		{"current, after an argument", []string{"current", "extra", "--config", "path"}},
		{"reset", []string{"reset", "--config", "path"}},
		{"reset, after an argument", []string{"reset", "extra", "--config", "path"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runWithDefaultConfig(t, bin, stubDir, tt.args...)
			got.assertRejected(t, 1, "must appear before")
		})
	}
}

// TestCLIRejectsUnusedArguments pins that a command given something it can't use
// says so and changes nothing, rather than acting on the part it understood.
func TestCLIRejectsUnusedArguments(t *testing.T) {
	bin := buildBinary(t)
	stubDir := stubFzf(t)

	extra := func(arg, command string) string {
		return fmt.Sprintf("error: unexpected argument %q for %q\nRun \"ghostty-switch --help\" for usage.\n", arg, command)
	}

	tests := []struct {
		name     string
		args     []string
		exitCode int
		stderr   string
	}{
		{"profile, second name", []string{"profile", "dark", "extra"}, 1, extra("extra", "profile")},
		{"profile, flag after the name", []string{"profile", "dark", "--list"}, 1, extra("--list", "profile")},
		{"profile, name after --list", []string{"profile", "--list", "dark"}, 1, extra("dark", "profile")},
		{"profile, --config after a bare --", []string{"profile", "dark", "--", "--config"}, 1, extra("--config", "profile")},
		{"profile, second bare --", []string{"profile", "dark", "--", "--"}, 1, extra("--", "profile")},
		{"profile, name after --list and a bare --", []string{"profile", "--list", "--", "dark"}, 1, extra("dark", "profile")},
		{"theme", []string{"theme", "extra"}, 1, extra("extra", "theme")},
		{"theme, flag after the argument", []string{"theme", "extra", "--all"}, 1, extra("extra", "theme")},
		{"theme, argument after --all", []string{"theme", "--all", "extra"}, 1, extra("extra", "theme")},
		{"font", []string{"font", "extra"}, 1, extra("extra", "font")},
		{"current", []string{"current", "extra"}, 1, extra("extra", "current")},
		{"reset", []string{"reset", "extra"}, 1, extra("extra", "reset")},
		{"font, unknown flag", []string{"font", "--bogus"}, 2, "flag provided but not defined: -bogus"},
		{"current, unknown flag", []string{"current", "--bogus"}, 2, "flag provided but not defined: -bogus"},
		{"reset, unknown flag", []string{"reset", "--bogus"}, 2, "flag provided but not defined: -bogus"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runWithDefaultConfig(t, bin, stubDir, tt.args...)
			got.assertRejected(t, tt.exitCode, tt.stderr)
		})
	}
}

// TestCLIRejectsUnusedArgumentsWithoutFzf pins that a typing mistake is reported
// as one even when the picker could not have run.
func TestCLIRejectsUnusedArgumentsWithoutFzf(t *testing.T) {
	bin := buildBinary(t)
	for _, command := range []string{"theme", "font"} {
		t.Run(command, func(t *testing.T) {
			got := runWithDefaultConfig(t, bin, t.TempDir(), command, "extra")
			got.assertRejected(t, 1, "unexpected argument")
		})
	}
}

// TestCLIBareDashesEndOptions pins that what follows a bare -- is a plain
// argument, even when it looks like an option.
func TestCLIBareDashesEndOptions(t *testing.T) {
	bin := buildBinary(t)
	for _, name := range []string{"--config", "--help"} {
		t.Run(name, func(t *testing.T) {
			got := runWithDefaultConfig(t, bin, t.TempDir(), "profile", "--", name)
			got.assertRejected(t, 1, fmt.Sprintf("unknown profile %q", name))
		})
	}
}

// TestCLIBareDashesAreNotAnArgument pins that a bare -- only marks where options
// end, so a command that is otherwise valid still works with one. One before the
// command ends the global options and leaves the command's own alone.
func TestCLIBareDashesAreNotAnArgument(t *testing.T) {
	bin := buildBinary(t)
	stubDir := stubFzf(t)

	tests := []struct {
		args []string
		want string
	}{
		{[]string{"profile", "dark", "--"}, "Applied profile: dark"},
		{[]string{"profile", "--", "dark"}, "Applied profile: dark"},
		{[]string{"profile", "--list", "--"}, "dark  theme=Nord"},
		{[]string{"--", "profile", "--list"}, "dark  theme=Nord"},
		{[]string{"theme", "--"}, "Theme set to: Nord"},
		{[]string{"font", "--"}, "Font set to: JetBrains Mono 14pt"},
		{[]string{"current", "--"}, "theme = Before"},
		{[]string{"reset", "--"}, "Cleared all overrides."},
	}

	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			got := runWithDefaultConfig(t, bin, stubDir, tt.args...)
			if got.exitCode != 0 || !strings.HasPrefix(got.stdout, tt.want+"\n") || got.stderr != "" {
				t.Errorf("exit %d, stdout %q, stderr %q; want exit 0 and stdout starting %q", got.exitCode, got.stdout, got.stderr, tt.want)
			}
		})
	}
}

// TestCLIHelpAfterCommand pins that asking for help never runs the command,
// whatever else is on the line, and works before a config exists.
func TestCLIHelpAfterCommand(t *testing.T) {
	bin := buildBinary(t)
	stubDir := stubFzf(t)

	tests := [][]string{
		{"profile", "--help"},
		{"profile", "-h"},
		{"profile", "-help"},
		{"profile", "dark", "--help"},
		{"profile", "dark", "-h"},
		{"profile", "--config", "path", "--help"},
		{"--config", "", "profile", "--help"},
		{"--config=theme", "current", "--help"},
		{"--config", "theme", "profile", "dark", "--help"},
		{"--config", "theme", "help"},
		{"profile", "--help=true"},
		{"profile", "dark", "-h=true"},
		{"theme", "--help"},
		{"theme", "extra", "--help"},
		{"font", "--help"},
		{"current", "--help"},
		{"reset", "--help"},
		{"reset", "extra", "--help"},
	}

	for _, args := range tests {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			got := runWithDefaultConfig(t, bin, stubDir, args...)
			if got.exitCode != 0 || got.stdout != usage || got.stderr != "" {
				t.Errorf("exit %d, stdout %q, stderr %q; want exit 0 and only the usage text on stdout", got.exitCode, got.stdout, got.stderr)
			}
			if got.overrides != overridesBefore {
				t.Errorf("override file changed to %q", got.overrides)
			}
		})
	}

	for _, help := range []string{"--help", "--help=true"} {
		t.Run("without a config, "+help, func(t *testing.T) {
			cmd := exec.Command(bin, "profile", "dark", help)
			cmd.Env = []string{"HOME=" + t.TempDir()}
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("profile dark %s: %v\n%s", help, err, out)
			}
			if string(out) != usage {
				t.Errorf("output = %q, want the usage text", out)
			}
		})
	}
}

// overridesBefore is what the override file holds after writeChangeConfig.
const overridesBefore = "theme = Before\n"

// overridesHeader is what the override file holds after a reset.
const overridesHeader = "# Managed by ghostty-switch — do not edit manually\n"

type cliResult struct {
	stdout, stderr string
	exitCode       int
	overrides      string
}

// runWithDefaultConfig runs bin with a scratch HOME whose default config is the
// one writeChangeConfig writes. The commands these tests give it would change
// settings if they were wrongly accepted, so nothing from the developer's own
// environment is passed on.
func runWithDefaultConfig(t *testing.T, bin, pathDir string, args ...string) cliResult {
	t.Helper()
	home := t.TempDir()
	configDir := filepath.Join(home, ".config", "ghostty-switch")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeChangeConfig(t, configDir)
	overridePath := filepath.Join(configDir, "overrides")

	var stdout, stderr strings.Builder
	cmd := exec.Command(bin, args...)
	cmd.Dir = home
	cmd.Env = []string{"HOME=" + home, "PATH=" + pathDir}
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	var exitErr *exec.ExitError
	if err := cmd.Run(); err != nil && !errors.As(err, &exitErr) {
		t.Fatal(err)
	}

	after, err := os.ReadFile(overridePath)
	if err != nil {
		t.Fatal(err)
	}
	return cliResult{stdout.String(), stderr.String(), cmd.ProcessState.ExitCode(), string(after)}
}

// assertRejected checks that the command failed with exitCode and wantStderr,
// and did nothing else.
func (r cliResult) assertRejected(t *testing.T, exitCode int, wantStderr string) {
	t.Helper()
	if r.exitCode != exitCode {
		t.Errorf("exit status = %d, want %d", r.exitCode, exitCode)
	}
	if !strings.Contains(r.stderr, wantStderr) {
		t.Errorf("stderr = %q, want it to contain %q", r.stderr, wantStderr)
	}
	if r.stdout != "" {
		t.Errorf("stdout = %q, want nothing", r.stdout)
	}
	if r.overrides != overridesBefore {
		t.Errorf("override file changed to %q", r.overrides)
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

// changeCommands lists every command that writes the override file, with the
// line it prints and the settings it leaves below the header, starting from
// overridesBefore.
var changeCommands = []struct {
	name     string
	args     []string
	applied  string
	settings string
}{
	{"profile", []string{"profile", "dark"}, "Applied profile: dark", "theme = Nord\n"},
	{"theme", []string{"theme"}, "Theme set to: Nord", "theme = Nord\n"},
	{"font", []string{"font"}, "Font set to: JetBrains Mono 14pt", "font-family =\nfont-family = JetBrains Mono\nfont-size = 14\ntheme = Before\n"},
	{"reset", []string{"reset"}, "Cleared all overrides.", ""},
}

// writeChangeConfig writes a config that every entry in changeCommands works
// with, and returns its path. Its override file is dir/overrides, which starts
// out holding overridesBefore.
func writeChangeConfig(t *testing.T, dir string) string {
	t.Helper()
	configPath := filepath.Join(dir, "config.yml")
	content := "override-file: " + filepath.Join(dir, "overrides") + "\n" +
		"curated-themes:\n  - Nord\n" +
		"fonts:\n  - name: JetBrains\n    family: JetBrains Mono\n    size: 14\n" +
		"profiles:\n  dark:\n    theme: Nord\n"
	if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "overrides"), []byte(overridesBefore), 0o644); err != nil {
		t.Fatal(err)
	}
	return configPath
}

// stubFzf writes a stand-in for fzf that selects the first item, and returns
// the directory to put on PATH. It writes the arguments it was given, one per
// line, to fzf-args in HOME. The directory also gets a ghostty that fails, so that
// no test asks an installed one about the developer's own config.
func stubFzf(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeStub(t, dir, "fzf", "printf '%s\\n' \"$@\" > \"$HOME/fzf-args\"\nread -r first\nprintf '%s\\n' \"$first\"\n")
	writeStub(t, dir, "ghostty", "exit 1\n")
	return dir
}

// writeStub writes a shell script named name to dir, replacing one already there.
func writeStub(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
}

// stubPs adds a stand-in for ps to dir. It copies the override file as it stands
// at each lookup, which comes before any signal, to at-lookup beside it. It
// passes a lookup of the stand-in to the real ps and refuses any other, so the
// binary under test cannot find a real Ghostty running these tests.
func stubPs(t *testing.T, dir string) {
	t.Helper()
	stub := "#!/bin/sh\n" +
		"cat \"$HOME/overrides\" >> \"$HOME/at-lookup\"\n" +
		"for pid; do :; done\n" +
		"[ \"$pid\" = \"$" + standInPID + "\" ] || exit 1\n" +
		"exec /bin/ps \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "ps"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
}

// platformHint is the manual reload instruction for the platform running the
// tests.
func platformHint() string {
	if runtime.GOOS == "darwin" {
		return "Reload Ghostty with Cmd+Shift+, to apply."
	}
	return "Reload Ghostty with Ctrl+Shift+, to apply."
}

// TestCLIReloadHint pins that every command that writes the override file names
// the reload shortcut for the platform it runs on when it is not running in
// Ghostty.
func TestCLIReloadHint(t *testing.T) {
	bin := buildBinary(t)
	stubDir := stubFzf(t)

	for _, tt := range changeCommands {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cmd := exec.Command(bin, append([]string{"--config", writeChangeConfig(t, dir)}, tt.args...)...)
			cmd.Env = []string{"HOME=" + dir, "PATH=" + stubDir}
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%s: %v\n%s", tt.name, err, out)
			}
			if got, want := string(out), tt.applied+"\n"+platformHint()+"\n"; got != want {
				t.Errorf("output = %q, want %q", got, want)
			}
		})
	}
}

// TestCLIReloadsGhostty runs each command as a child of a process named ghostty
// that records the reload signals it receives.
func TestCLIReloadsGhostty(t *testing.T) {
	bin := buildBinary(t)
	stubDir := stubFzf(t)
	stubPs(t, stubDir)
	standIn := filepath.Join(t.TempDir(), "ghostty")
	copyTestBinary(t, standIn)

	environments := []struct {
		name    string
		env     []string
		signals int
		message string
	}{
		{
			name:    "supported version",
			env:     []string{"TERM_PROGRAM=ghostty", "TERM_PROGRAM_VERSION=1.2.0"},
			signals: 1,
			message: "Asked Ghostty to reload its config.",
		},
		{
			name:    "version that the signal would kill",
			env:     []string{"TERM_PROGRAM=ghostty", "TERM_PROGRAM_VERSION=1.1.3"},
			message: platformHint(),
		},
		{
			name:    "no Ghostty variables",
			message: platformHint(),
		},
	}

	for _, env := range environments {
		for _, tt := range changeCommands {
			t.Run(env.name+"/"+tt.name, func(t *testing.T) {
				t.Parallel()
				dir := t.TempDir()
				args := append([]string{bin, "--config", writeChangeConfig(t, dir)}, tt.args...)
				out, received := runInStandIn(t, standIn, stubDir, dir, env.env, args)
				if want := tt.applied + "\n" + env.message + "\n"; out != want {
					t.Errorf("output = %q, want %q", out, want)
				}
				if received != env.signals {
					t.Errorf("Ghostty received %d reload signals, want %d", received, env.signals)
				}
				if env.signals == 0 {
					return
				}
				saved, err := os.ReadFile(filepath.Join(dir, "at-lookup"))
				if err != nil {
					t.Fatal(err)
				}
				if want := overridesHeader + tt.settings; string(saved) != want {
					t.Errorf("override file held %q before Ghostty was signaled, want %q", saved, want)
				}
			})
		}
	}
}

// TestCLIResetReloadsAgain pins that a reload missed after one reset can be had
// by running reset again, when the override file has nothing left to clear.
func TestCLIResetReloadsAgain(t *testing.T) {
	bin := buildBinary(t)
	stubDir := t.TempDir()
	stubPs(t, stubDir)
	standIn := filepath.Join(t.TempDir(), "ghostty")
	copyTestBinary(t, standIn)
	dir := t.TempDir()
	configPath := writeChangeConfig(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "overrides"), []byte(overridesHeader), 0o644); err != nil {
		t.Fatal(err)
	}

	env := []string{"TERM_PROGRAM=ghostty", "TERM_PROGRAM_VERSION=1.2.0"}
	out, received := runInStandIn(t, standIn, stubDir, dir, env, []string{bin, "--config", configPath, "reset"})

	if want := "Cleared all overrides.\nAsked Ghostty to reload its config.\n"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
	if received != 1 {
		t.Errorf("Ghostty received %d reload signals, want 1", received)
	}
}

// runInStandIn runs args as a child of standIn, with dir as its HOME and env
// added to its environment. It returns the output and how many reload signals
// the stand-in received.
func runInStandIn(t *testing.T, standIn, stubDir, dir string, env, args []string) (string, int) {
	t.Helper()
	report := filepath.Join(dir, "report")
	cmd := exec.Command(standIn, args...)
	cmd.Env = append([]string{
		"HOME=" + dir,
		"PATH=" + stubDir + ":/usr/bin:/bin",
		standInReport + "=" + report,
	}, env...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
	data, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	return string(out), strings.Count(string(data), "\n")
}

// copyTestBinary copies the running test binary to path. Its new name is what
// makes it look like Ghostty to the binary under test.
func copyTestBinary(t *testing.T, path string) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o755); err != nil {
		t.Fatal(err)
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
