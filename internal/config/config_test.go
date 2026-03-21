package config

import (
	"os"
	"path/filepath"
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
