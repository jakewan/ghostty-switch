package overrides

import (
	"bufio"
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const header = "# Managed by ghostty-switch — do not edit manually"

// listValuedKeys are Ghostty config directives that accumulate across
// occurrences (each line appends to a list) rather than scalar last-write-wins.
// Each is preceded in the override file by a clearing line ("key =") so the
// override replaces — rather than appends to — values from the main config
// that loaded earlier. See issue #20.
var listValuedKeys = map[string]struct{}{
	"font-family":             {},
	"font-family-bold":        {},
	"font-family-italic":      {},
	"font-family-bold-italic": {},
	"keybind":                 {},
}

// Read parses the override file into a key-value map. Returns an empty map
// if the file does not exist.
func Read(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return make(map[string]string), nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading override file: %w", err)
	}

	settings := make(map[string]string)
	scanner := bufio.NewScanner(bytes.NewReader(data))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := parseSettingLine(line)
		if ok {
			settings[key] = value
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading override file: %w", err)
	}

	return settings, nil
}

// Write replaces the override file with the given settings. Creates parent
// directories as needed.
func Write(path string, settings map[string]string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating override directory: %w", err)
	}

	var b strings.Builder
	b.WriteString(header)
	b.WriteByte('\n')

	keys := sortedKeys(settings)
	for _, k := range keys {
		if _, isList := listValuedKeys[k]; isList {
			fmt.Fprintf(&b, "%s =\n", k)
		}
		fmt.Fprintf(&b, "%s = %s\n", k, settings[k])
	}

	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return fmt.Errorf("writing override file: %w", err)
	}

	return nil
}

// Update changes the given settings in the override file and keeps the others that
// Read returns. Anything else in the file is lost, such as a comment or all but the
// last line for a repeated key. When Read fails, Update leaves the file as it is.
func Update(path string, updates map[string]string) error {
	settings, err := Read(path)
	if err != nil {
		return err
	}
	maps.Copy(settings, updates)
	return Write(path, settings)
}

// parseSettingLine splits "key = value" into its parts.
func parseSettingLine(line string) (string, string, bool) {
	parts := strings.SplitN(line, "=", 2)
	if len(parts) != 2 {
		return "", "", false
	}

	key := strings.TrimSpace(parts[0])
	value := strings.TrimSpace(parts[1])

	if key == "" {
		return "", "", false
	}

	return key, value, true
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
