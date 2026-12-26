package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr string
	}{
		{
			name: "valid config with all fields",
			yaml: `
override-file: /tmp/ghostty/overrides
curated-themes: /tmp/ghostty/themes-curated
fonts:
  - name: "Ubuntu Mono (14)"
    family: "UbuntuMono Nerd Font"
    size: 14
profiles:
  default:
    theme: Selenized Dark
    font-family: "UbuntuMono Nerd Font"
`,
		},
		{
			name: "valid minimal config",
			yaml: `
override-file: /tmp/ghostty/overrides
`,
		},
		{
			name:    "missing override-file",
			yaml:    `curated-themes: /tmp/themes`,
			wantErr: "override-file is required",
		},
		{
			name: "font missing name",
			yaml: `
override-file: /tmp/overrides
fonts:
  - family: "Mono"
    size: 14
`,
			wantErr: "font entry missing name",
		},
		{
			name: "font missing family",
			yaml: `
override-file: /tmp/overrides
fonts:
  - name: "Test"
    size: 14
`,
			wantErr: `font "Test" missing family`,
		},
		{
			name: "font invalid size",
			yaml: `
override-file: /tmp/overrides
fonts:
  - name: "Test"
    family: "Mono"
    size: 0
`,
			wantErr: `font "Test" has invalid size 0`,
		},
		{
			name:    "whitespace-only override-file",
			yaml:    "override-file: \"  \"\n",
			wantErr: "override-file is required",
		},
		{
			name: "whitespace-only font name",
			yaml: `
override-file: /tmp/overrides
fonts:
  - name: "  "
    family: "Mono"
    size: 14
`,
			wantErr: "font entry missing name",
		},
		{
			name: "whitespace-only font family",
			yaml: `
override-file: /tmp/overrides
fonts:
  - name: "Test"
    family: "  "
    size: 14
`,
			wantErr: `font "Test" missing family`,
		},
		{
			name: "duplicate font name",
			yaml: `
override-file: /tmp/overrides
fonts:
  - name: "Mono"
    family: "JetBrains Mono"
    size: 14
  - name: "Mono"
    family: "Fira Code"
    size: 12
`,
			wantErr: `duplicate font name "Mono"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "config.yml")

			if err := os.WriteFile(path, []byte(tt.yaml), 0o644); err != nil {
				t.Fatal(err)
			}

			cfg, err := Load(path)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.wantErr)
				}
				if !containsStr(err.Error(), tt.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if cfg == nil {
				t.Fatal("expected non-nil config")
			}
		})
	}
}

func TestExpandTilde(t *testing.T) {
	home := "/home/testuser"

	tests := []struct {
		input string
		want  string
	}{
		{"~/foo/bar", "/home/testuser/foo/bar"},
		{"/absolute/path", "/absolute/path"},
		{"relative/path", "relative/path"},
		{"~", "~"},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := expandTilde(tt.input, home)
			if got != tt.want {
				t.Errorf("expandTilde(%q, %q) = %q, want %q", tt.input, home, got, tt.want)
			}
		})
	}
}

func TestLoadParsesValues(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")

	yaml := `
override-file: /tmp/overrides
curated-themes: /tmp/themes
fonts:
  - name: Mono
    family: "Test Mono"
    size: 14
  - name: Sans
    family: "Test Sans"
    size: 16
profiles:
  daily:
    theme: Nord
    font-size: "14"
  focus:
    theme: Zen
    window-padding-x: "20"
`

	if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.OverrideFile != "/tmp/overrides" {
		t.Errorf("OverrideFile = %q, want /tmp/overrides", cfg.OverrideFile)
	}

	if cfg.CuratedThemes.Path != "/tmp/themes" {
		t.Errorf("CuratedThemes.Path = %q, want /tmp/themes", cfg.CuratedThemes.Path)
	}

	if len(cfg.Fonts) != 2 {
		t.Fatalf("expected 2 fonts, got %d", len(cfg.Fonts))
	}

	if cfg.Fonts[0].Family != "Test Mono" {
		t.Errorf("Fonts[0].Family = %q, want \"Test Mono\"", cfg.Fonts[0].Family)
	}

	if len(cfg.Profiles) != 2 {
		t.Fatalf("expected 2 profiles, got %d", len(cfg.Profiles))
	}

	if cfg.Profiles["daily"]["theme"] != "Nord" {
		t.Errorf("Profiles[daily][theme] = %q, want \"Nord\"", cfg.Profiles["daily"]["theme"])
	}

	if cfg.Profiles["focus"]["window-padding-x"] != "20" {
		t.Errorf("Profiles[focus][window-padding-x] = %q, want \"20\"", cfg.Profiles["focus"]["window-padding-x"])
	}
}

func TestCuratedThemesUnmarshal(t *testing.T) {
	tests := []struct {
		name       string
		yaml       string
		wantPath   string
		wantThemes []string
		wantErr    string
	}{
		{
			name: "scalar string sets Path",
			yaml: `
override-file: /tmp/overrides
curated-themes: /tmp/themes-curated
`,
			wantPath: "/tmp/themes-curated",
		},
		{
			name: "YAML sequence sets Themes",
			yaml: `
override-file: /tmp/overrides
curated-themes:
  - Nord
  - TokyoNight
  - Gruvbox Dark
`,
			wantThemes: []string{"Nord", "TokyoNight", "Gruvbox Dark"},
		},
		{
			name: "omitted field leaves both empty",
			yaml: `
override-file: /tmp/overrides
`,
		},
		{
			name: "mapping value returns error",
			yaml: `
override-file: /tmp/overrides
curated-themes:
  dark: Nord
  light: TokyoNight
`,
			wantErr: "curated-themes must be a file path (string) or a list of theme names",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "config.yml")
			if err := os.WriteFile(path, []byte(tt.yaml), 0o644); err != nil {
				t.Fatal(err)
			}

			cfg, err := Load(path)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.wantErr)
				}
				if !containsStr(err.Error(), tt.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if cfg.CuratedThemes.Path != tt.wantPath {
				t.Errorf("Path = %q, want %q", cfg.CuratedThemes.Path, tt.wantPath)
			}

			if len(cfg.CuratedThemes.Themes) != len(tt.wantThemes) {
				t.Fatalf("Themes len = %d, want %d", len(cfg.CuratedThemes.Themes), len(tt.wantThemes))
			}
			for i, want := range tt.wantThemes {
				if cfg.CuratedThemes.Themes[i] != want {
					t.Errorf("Themes[%d] = %q, want %q", i, cfg.CuratedThemes.Themes[i], want)
				}
			}
		})
	}
}

func TestCuratedThemesResolve(t *testing.T) {
	t.Run("resolves from file path", func(t *testing.T) {
		dir := t.TempDir()
		themesFile := filepath.Join(dir, "themes")
		content := "# Comment\n\nNord\nTokyoNight\n# Another\nGruvbox Dark\n\n"
		if err := os.WriteFile(themesFile, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}

		ct := CuratedThemes{Path: themesFile}
		got, err := ct.Resolve()
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}

		want := []string{"Nord", "TokyoNight", "Gruvbox Dark"}
		if len(got) != len(want) {
			t.Fatalf("got %d themes, want %d", len(got), len(want))
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("got[%d] = %q, want %q", i, got[i], want[i])
			}
		}
	})

	t.Run("resolves from inline list", func(t *testing.T) {
		ct := CuratedThemes{Themes: []string{"Nord", "Gruvbox Dark"}}
		got, err := ct.Resolve()
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}

		if len(got) != 2 || got[0] != "Nord" || got[1] != "Gruvbox Dark" {
			t.Errorf("got %v, want [Nord, Gruvbox Dark]", got)
		}
	})

	t.Run("returns nil when not configured", func(t *testing.T) {
		ct := CuratedThemes{}
		got, err := ct.Resolve()
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if got != nil {
			t.Errorf("got %v, want nil", got)
		}
	})

	t.Run("returns error for missing file", func(t *testing.T) {
		ct := CuratedThemes{Path: "/nonexistent/themes"}
		_, err := ct.Resolve()
		if err == nil {
			t.Fatal("expected error for missing file")
		}
	})
}

func TestCuratedThemesIsSet(t *testing.T) {
	tests := []struct {
		name string
		ct   CuratedThemes
		want bool
	}{
		{"with path", CuratedThemes{Path: "/tmp/themes"}, true},
		{"with themes", CuratedThemes{Themes: []string{"Nord"}}, true},
		{"empty", CuratedThemes{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.ct.IsSet(); got != tt.want {
				t.Errorf("IsSet() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNormalizeCuratedThemes(t *testing.T) {
	t.Run("trims path whitespace", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "config.yml")
		if err := os.WriteFile(path, []byte("override-file: /tmp/overrides\ncurated-themes: \"  /tmp/themes  \"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(path)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.CuratedThemes.Path != "/tmp/themes" {
			t.Errorf("Path = %q, want \"/tmp/themes\"", cfg.CuratedThemes.Path)
		}
	})

	t.Run("trims and filters inline list entries", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "config.yml")
		yaml := `
override-file: /tmp/overrides
curated-themes:
  - "  Nord  "
  - ""
  - "  "
  - Gruvbox Dark
`
		if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(path)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []string{"Nord", "Gruvbox Dark"}
		if len(cfg.CuratedThemes.Themes) != len(want) {
			t.Fatalf("Themes len = %d, want %d: %v", len(cfg.CuratedThemes.Themes), len(want), cfg.CuratedThemes.Themes)
		}
		for i, w := range want {
			if cfg.CuratedThemes.Themes[i] != w {
				t.Errorf("Themes[%d] = %q, want %q", i, cfg.CuratedThemes.Themes[i], w)
			}
		}
	})
}

func TestExpandPathsCuratedThemes(t *testing.T) {
	t.Run("expands tilde in path mode", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "config.yml")
		if err := os.WriteFile(path, []byte("override-file: /tmp/overrides\ncurated-themes: ~/themes\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(path)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// Should not start with ~ after expansion
		if len(cfg.CuratedThemes.Path) >= 2 && cfg.CuratedThemes.Path[:2] == "~/" {
			t.Errorf("tilde not expanded: %q", cfg.CuratedThemes.Path)
		}
	})

	t.Run("does not expand tilde in list entries", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "config.yml")
		yaml := `
override-file: /tmp/overrides
curated-themes:
  - "~/Not A Path"
`
		if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(path)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(cfg.CuratedThemes.Themes) != 1 || cfg.CuratedThemes.Themes[0] != "~/Not A Path" {
			t.Errorf("Themes = %v, want [\"~/Not A Path\"]", cfg.CuratedThemes.Themes)
		}
	})
}

func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && contains(s, substr))
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestResolveNamesTheFailedRead(t *testing.T) {
	// A directory opens but cannot be read as a file.
	ct := CuratedThemes{Path: t.TempDir()}
	_, err := ct.Resolve()
	if err == nil || !strings.HasPrefix(err.Error(), "reading curated themes: ") {
		t.Errorf("error = %v, want one starting %q", err, "reading curated themes: ")
	}
}
