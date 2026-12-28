package overrides

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadNonexistent(t *testing.T) {
	settings, err := Read("/nonexistent/path")
	if err != nil {
		t.Fatalf("expected no error for missing file, got: %v", err)
	}
	if len(settings) != 0 {
		t.Errorf("expected empty map, got %d entries", len(settings))
	}
}

func TestReadWriteRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "overrides")

	original := map[string]string{
		"theme":       "Nord",
		"font-family": "Mono",
		"font-size":   "14",
	}

	if err := Write(path, original); err != nil {
		t.Fatalf("Write: %v", err)
	}

	got, err := Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	for k, v := range original {
		if got[k] != v {
			t.Errorf("key %q = %q, want %q", k, got[k], v)
		}
	}
}

func TestWriteCreatesParentDirs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "dir", "overrides")

	if err := Write(path, map[string]string{"theme": "Nord"}); err != nil {
		t.Fatalf("Write: %v", err)
	}

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file not created: %v", err)
	}
}

func TestWriteIncludesHeader(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "overrides")

	if err := Write(path, map[string]string{"theme": "Nord"}); err != nil {
		t.Fatalf("Write: %v", err)
	}

	data := readFile(t, path)
	if !strings.HasPrefix(data, header) {
		t.Error("written file does not start with header comment")
	}
}

func TestWriteSortsKeys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "overrides")

	settings := map[string]string{
		"theme":              "Nord",
		"font-size":          "14",
		"font-family":        "Mono",
		"background-opacity": "0.9",
	}

	if err := Write(path, settings); err != nil {
		t.Fatalf("Write: %v", err)
	}

	data := readFile(t, path)
	lines := strings.Split(strings.TrimSpace(data), "\n")

	// Skip header line
	settingLines := lines[1:]
	for i := 1; i < len(settingLines); i++ {
		if settingLines[i] < settingLines[i-1] {
			t.Errorf("keys not sorted: %q before %q", settingLines[i-1], settingLines[i])
		}
	}
}

func TestReadSkipsCommentsAndBlanks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "overrides")

	content := "# comment\n\ntheme = Nord\n\n# another comment\nfont-size = 14\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	if len(got) != 2 {
		t.Errorf("expected 2 entries, got %d", len(got))
	}
	if got["theme"] != "Nord" {
		t.Errorf("theme = %q, want \"Nord\"", got["theme"])
	}
}

func TestWriteEmitsClearingLineForListValuedKeys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "overrides")

	settings := map[string]string{
		"font-family": "MartianMono Nerd Font",
		"font-size":   "14",
		"theme":       "Nord",
	}

	if err := Write(path, settings); err != nil {
		t.Fatalf("Write: %v", err)
	}

	content := readFile(t, path)

	// Clearing line must precede the value line, consecutive, for list-valued keys.
	wantPair := "font-family =\nfont-family = MartianMono Nerd Font\n"
	if !strings.Contains(content, wantPair) {
		t.Errorf("expected output to contain clearing+value pair %q, got:\n%s", wantPair, content)
	}

	// Scalar keys must not get a clearing line.
	for _, scalar := range []string{"font-size", "theme"} {
		bare := scalar + " =\n"
		if strings.Contains(content, bare) {
			t.Errorf("scalar key %q must not have a clearing line; got:\n%s", scalar, content)
		}
	}
}

func TestWriteEmitsClearingLineForEachListValuedKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "overrides")

	settings := map[string]string{
		"font-family":             "Mono",
		"font-family-bold":        "Mono Bold",
		"font-family-italic":      "Mono Italic",
		"font-family-bold-italic": "Mono Bold Italic",
		"keybind":                 "ctrl+a=copy_to_clipboard",
	}

	if err := Write(path, settings); err != nil {
		t.Fatalf("Write: %v", err)
	}

	content := readFile(t, path)

	for k, v := range settings {
		want := k + " =\n" + k + " = " + v + "\n"
		if !strings.Contains(content, want) {
			t.Errorf("expected clearing+value pair for %q (%q), got:\n%s", k, want, content)
		}
	}
}

func TestReadWriteRoundTripPreservesListValuedKeys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "overrides")

	original := map[string]string{
		"font-family": "MartianMono Nerd Font",
		"keybind":     "ctrl+a=copy_to_clipboard",
		"theme":       "Nord",
	}

	if err := Write(path, original); err != nil {
		t.Fatalf("Write: %v", err)
	}

	got, err := Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	if len(got) != len(original) {
		t.Errorf("expected %d entries, got %d: %v", len(original), len(got), got)
	}
	for k, v := range original {
		if got[k] != v {
			t.Errorf("key %q = %q, want %q", k, got[k], v)
		}
	}
}

func TestUpdate(t *testing.T) {
	updates := map[string]string{"theme": "Zen", "font-family": "Mono"}

	tests := []struct {
		name   string
		before string // empty for no file
		want   string
	}{
		{
			name:   "replaces and adds settings, and keeps the rest",
			before: "font-size = 14\ntheme = Nord\n",
			want:   "font-family =\nfont-family = Mono\nfont-size = 14\ntheme = Zen\n",
		},
		{
			name: "creates a missing file",
			want: "font-family =\nfont-family = Mono\ntheme = Zen\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "overrides")
			if tt.before != "" {
				if err := os.WriteFile(path, []byte(tt.before), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := Update(path, updates); err != nil {
				t.Fatal(err)
			}
			if got, want := readFile(t, path), header+"\n"+tt.want; got != want {
				t.Errorf("override file = %q, want %q", got, want)
			}
		})
	}
}

// TestUpdateKeepsUnreadableFile pins that settings Update could not read are not
// lost by writing the file without them.
func TestUpdateKeepsUnreadableFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "overrides")
	// Read fails on a line longer than its scanner accepts, while the file can
	// still be written.
	before := "font-size = 14\nkeybind = " + strings.Repeat("x", bufio.MaxScanTokenSize) + "\n"
	if err := os.WriteFile(path, []byte(before), 0o644); err != nil {
		t.Fatal(err)
	}

	err := Update(path, map[string]string{"theme": "Zen"})
	if err == nil || !strings.HasPrefix(err.Error(), "reading override file: ") {
		t.Errorf("error = %v, want one starting %q", err, "reading override file: ")
	}
	if readFile(t, path) != before {
		t.Error("override file changed after a failed read")
	}
}

func TestReadNamesTheFailedRead(t *testing.T) {
	// A directory opens but cannot be read as a file.
	_, err := Read(t.TempDir())
	if err == nil || !strings.HasPrefix(err.Error(), "reading override file: ") {
		t.Errorf("error = %v, want one starting %q", err, "reading override file: ")
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading override file: %v", err)
	}
	return string(data)
}
