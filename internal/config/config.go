package config

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Font defines a named font configuration for interactive selection.
type Font struct {
	Name   string `yaml:"name"`
	Family string `yaml:"family"`
	Size   int    `yaml:"size"`
}

// CuratedThemes supports two YAML forms: a scalar string (file path to a
// curated themes file) or a sequence (inline list of theme names).
type CuratedThemes struct {
	Path   string   // populated when YAML value is a scalar string
	Themes []string // populated when YAML value is a sequence
}

// UnmarshalYAML handles both scalar (file path) and sequence (inline list)
// forms of the curated-themes config field.
func (ct *CuratedThemes) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		ct.Path = value.Value
		return nil
	case yaml.SequenceNode:
		return value.Decode(&ct.Themes)
	default:
		return fmt.Errorf("curated-themes must be a file path (string) or a list of theme names")
	}
}

// Resolve returns the list of curated theme names. When Path is set, it reads
// from the file (skipping comments and blank lines). When Themes is set, it
// returns the inline list directly. Returns nil when neither is configured.
func (ct *CuratedThemes) Resolve() ([]string, error) {
	if len(ct.Themes) > 0 {
		return ct.Themes, nil
	}
	if ct.Path != "" {
		return readCuratedFile(ct.Path)
	}
	return nil, nil
}

// IsSet reports whether curated themes are configured in either form.
func (ct *CuratedThemes) IsSet() bool {
	return ct.Path != "" || len(ct.Themes) > 0
}

func readCuratedFile(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("opening curated themes: %w", err)
	}

	var themes []string
	scanner := bufio.NewScanner(bytes.NewReader(data))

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

// Config represents the ghostty-switch YAML configuration.
type Config struct {
	OverrideFile  string                       `yaml:"override-file"`
	CuratedThemes CuratedThemes                `yaml:"curated-themes"`
	Fonts         []Font                       `yaml:"fonts"`
	Profiles      map[string]map[string]string `yaml:"profiles"`
}

// Load reads and parses the YAML config from the given path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	cfg.normalize()

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("validating config: %w", err)
	}

	cfg.expandPaths()

	return &cfg, nil
}

// DefaultConfigPath returns the default path for the ghostty-switch YAML config
// file: $XDG_CONFIG_HOME/ghostty-switch/config.yml, with ~/.config standing in
// when the variable is unset, empty, or relative, following the XDG Base
// Directory Specification.
//
// It avoids os.UserConfigDir, which on macOS ignores XDG_CONFIG_HOME and returns
// ~/Library/Application Support. This is a terminal tool whose config is edited
// by hand, so it uses the same location on every platform.
func DefaultConfigPath() (string, error) {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(configDir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("unable to determine config directory: %w", err)
		}
		configDir = filepath.Join(home, ".config")
	}

	return filepath.Join(configDir, "ghostty-switch", "config.yml"), nil
}

// normalize trims whitespace from string fields so validation can rely on
// simple empty-string checks.
func (c *Config) normalize() {
	c.OverrideFile = strings.TrimSpace(c.OverrideFile)
	c.CuratedThemes.Path = strings.TrimSpace(c.CuratedThemes.Path)
	if len(c.CuratedThemes.Themes) > 0 {
		filtered := c.CuratedThemes.Themes[:0]
		for _, t := range c.CuratedThemes.Themes {
			t = strings.TrimSpace(t)
			if t != "" {
				filtered = append(filtered, t)
			}
		}
		c.CuratedThemes.Themes = filtered
	}
	for i := range c.Fonts {
		c.Fonts[i].Name = strings.TrimSpace(c.Fonts[i].Name)
		c.Fonts[i].Family = strings.TrimSpace(c.Fonts[i].Family)
	}
}

func (c *Config) validate() error {
	if c.OverrideFile == "" {
		return fmt.Errorf("override-file is required")
	}

	seenFontNames := make(map[string]bool, len(c.Fonts))
	for _, f := range c.Fonts {
		if f.Name == "" {
			return fmt.Errorf("font entry missing name")
		}
		if seenFontNames[f.Name] {
			return fmt.Errorf("duplicate font name %q", f.Name)
		}
		seenFontNames[f.Name] = true
		if f.Family == "" {
			return fmt.Errorf("font %q missing family", f.Name)
		}
		if f.Size <= 0 {
			return fmt.Errorf("font %q has invalid size %d", f.Name, f.Size)
		}
	}

	return nil
}

// expandPaths replaces ~ with the user's home directory in file paths.
func (c *Config) expandPaths() {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}

	c.OverrideFile = expandTilde(c.OverrideFile, home)
	c.CuratedThemes.Path = expandTilde(c.CuratedThemes.Path, home)
}

func expandTilde(path, home string) string {
	if len(path) >= 2 && path[:2] == "~/" {
		return filepath.Join(home, path[2:])
	}
	return path
}
