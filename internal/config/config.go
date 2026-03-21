package config

import (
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

// Config represents the ghostty-switch YAML configuration.
type Config struct {
	OverrideFile  string                       `yaml:"override-file"`
	CuratedThemes string                       `yaml:"curated-themes"`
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

// DefaultConfigPath returns the platform-appropriate default path for the
// ghostty-switch YAML config file.
func DefaultConfigPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("unable to determine config directory: %w", err)
	}

	return filepath.Join(configDir, "ghostty-switch", "config.yml"), nil
}

// normalize trims whitespace from string fields so validation can rely on
// simple empty-string checks.
func (c *Config) normalize() {
	c.OverrideFile = strings.TrimSpace(c.OverrideFile)
	c.CuratedThemes = strings.TrimSpace(c.CuratedThemes)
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
	c.CuratedThemes = expandTilde(c.CuratedThemes, home)
}

func expandTilde(path, home string) string {
	if len(path) >= 2 && path[:2] == "~/" {
		return filepath.Join(home, path[2:])
	}
	return path
}
