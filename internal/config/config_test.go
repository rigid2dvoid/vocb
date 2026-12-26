package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rigid2dvoid/vocb/internal/keymap"
)

func TestLoadMissingFileIsSilent(t *testing.T) {
	result := Load(filepath.Join(t.TempDir(), "config.toml"))
	if len(result.Warnings) != 0 || len(result.Overrides) != 0 {
		t.Fatalf("missing config result = %#v, want empty", result)
	}
}

func TestLoadValidConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	content := `
[keys.normal]
quit = "ctrl+q"
help = "h"

[keys.delete]
confirm = "x"
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	result := Load(path)
	if len(result.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", result.Warnings)
	}
	if result.Overrides["normal"]["quit"] != "ctrl+q" || result.Overrides["normal"]["help"] != "h" {
		t.Fatalf("normal overrides = %#v", result.Overrides["normal"])
	}
	if result.Overrides["delete"]["confirm"] != "x" {
		t.Fatalf("delete overrides = %#v", result.Overrides["delete"])
	}
}

func TestDocumentedExampleConfigIsValid(t *testing.T) {
	result := Load(filepath.Join("..", "..", "docs", "config.example.toml"))
	if len(result.Warnings) != 0 {
		t.Fatalf("example config warnings: %v", result.Warnings)
	}
	if _, errs := keymap.Apply(result.Overrides); len(errs) != 0 {
		t.Fatalf("example config keymap errors: %v", errs)
	}
}

func TestLoadInvalidConfigFallsBackWithWarning(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "malformed toml",
			content: `[keys.normal` + "\n" + `quit = "q"`,
			want:    "cannot parse",
		},
		{
			name:    "wrong value type",
			content: "[keys.normal]\nquit = 1\n",
			want:    "cannot parse",
		},
		{
			name:    "unknown top-level key",
			content: "theme = \"dark\"\n",
			want:    "unknown config keys",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.toml")
			if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
				t.Fatal(err)
			}
			result := Load(path)
			if len(result.Overrides) != 0 {
				t.Fatalf("invalid config should not return overrides: %#v", result.Overrides)
			}
			if len(result.Warnings) == 0 || !strings.Contains(result.Warnings[0], tt.want) {
				t.Fatalf("warnings = %v, want one containing %q", result.Warnings, tt.want)
			}
		})
	}
}

func TestResolvePathsXDG(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "cfg"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "dat"))

	paths, err := ResolvePaths()
	if err != nil {
		t.Fatalf("ResolvePaths: %v", err)
	}
	if got, want := paths.ConfigFile, filepath.Join(home, "cfg", "vocb", "config.toml"); got != want {
		t.Errorf("ConfigFile = %q, want %q", got, want)
	}
	if got, want := paths.DBFile, filepath.Join(home, "dat", "vocb", "vocb.db"); got != want {
		t.Errorf("DBFile = %q, want %q", got, want)
	}
}

func TestResolvePathsDefaultsAndRelativeXDAreIgnored(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "relative/config")
	t.Setenv("XDG_DATA_HOME", "relative/data")

	paths, err := ResolvePaths()
	if err != nil {
		t.Fatalf("ResolvePaths: %v", err)
	}
	if got, want := paths.ConfigFile, filepath.Join(home, ".config", "vocb", "config.toml"); got != want {
		t.Errorf("ConfigFile = %q, want %q", got, want)
	}
	if got, want := paths.DBFile, filepath.Join(home, ".local", "share", "vocb", "vocb.db"); got != want {
		t.Errorf("DBFile = %q, want %q", got, want)
	}
}
