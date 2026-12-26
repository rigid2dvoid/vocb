package keymap

import (
	"strings"
	"testing"
)

func TestDefaults(t *testing.T) {
	k := Default()
	tests := []struct {
		ctx  Context
		key  string
		want Action
	}{
		{Normal, "i", ActionInput},
		{Normal, "/", ActionSearch},
		{Normal, "j", ActionNext},
		{Normal, "k", ActionPrevious},
		{Normal, "e", ActionEdit},
		{Normal, "d", ActionDelete},
		{Normal, "H", ActionModePrevious},
		{Normal, "L", ActionModeNext},
		{Normal, "?", ActionHelp},
		{Normal, "q", ActionQuit},
		{Duplicate, "e", ActionEdit},
		{Duplicate, "n", ActionCancel},
		{Delete, "y", ActionConfirm},
		{Delete, "n", ActionCancel},
	}
	for _, tt := range tests {
		got, ok := k.Action(tt.ctx, tt.key)
		if !ok || got != tt.want {
			t.Errorf("Action(%s, %q) = (%q, %v), want (%q, true)", tt.ctx, tt.key, got, ok, tt.want)
		}
	}
	if _, ok := k.Action(Normal, "z"); ok {
		t.Error("unbound key should not resolve")
	}
}

func TestApplyOverrides(t *testing.T) {
	k, errs := Apply(map[string]map[string]string{
		"normal": {
			"quit":  "ctrl+q",
			"input": "a",
			"help":  "h",
		},
		"delete": {"confirm": "x"},
	})
	if len(errs) > 0 {
		t.Fatalf("Apply unexpected errors: %v", errs)
	}
	if got := k.Key(Normal, ActionQuit); got != "ctrl+q" {
		t.Fatalf("quit key = %q, want ctrl+q", got)
	}
	if action, ok := k.Action(Normal, "a"); !ok || action != ActionInput {
		t.Fatalf("a should resolve to input, got (%q, %v)", action, ok)
	}
	if got := k.Key(Delete, ActionConfirm); got != "x" {
		t.Fatalf("delete confirm = %q, want x", got)
	}
	if got := k.Key(Normal, ActionSearch); got != "/" {
		t.Fatalf("unspecified actions should keep defaults, got %q", got)
	}
}

func TestApplyRejectsConflictsAsAWhole(t *testing.T) {
	k, errs := Apply(map[string]map[string]string{
		"normal": {
			"quit":  "x",
			"input": "x",
			"help":  "z",
		},
	})
	if len(errs) == 0 {
		t.Fatal("expected a conflict error")
	}
	if !strings.Contains(errs[0].Error(), "bound to both") {
		t.Fatalf("unexpected error: %v", errs[0])
	}
	if got := k.Key(Normal, ActionQuit); got != "q" {
		t.Fatalf("failed Apply should return defaults, quit = %q", got)
	}
	if got := k.Key(Normal, ActionHelp); got != "?" {
		t.Fatalf("valid override should not partially apply, help = %q", got)
	}
}

func TestApplyRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]map[string]string
		want      string
	}{
		{
			name:      "unknown context",
			overrides: map[string]map[string]string{"insert": {"quit": "x"}},
			want:      "unknown context",
		},
		{
			name:      "unknown action",
			overrides: map[string]map[string]string{"normal": {"jump": "J"}},
			want:      "unknown action",
		},
		{
			name:      "unknown key",
			overrides: map[string]map[string]string{"normal": {"quit": "hyperjump"}},
			want:      "unknown key",
		},
		{
			name:      "empty key",
			overrides: map[string]map[string]string{"normal": {"quit": ""}},
			want:      "cannot be empty",
		},
		{
			name:      "reserved ctrl c",
			overrides: map[string]map[string]string{"normal": {"quit": "ctrl+c"}},
			want:      "reserved",
		},
		{
			name:      "reserved esc",
			overrides: map[string]map[string]string{"duplicate": {"cancel": "esc"}},
			want:      "reserved",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k, errs := Apply(tt.overrides)
			if len(errs) == 0 {
				t.Fatal("expected an error")
			}
			if !strings.Contains(errs[0].Error(), tt.want) {
				t.Fatalf("error = %q, want it to contain %q", errs[0], tt.want)
			}
			if got := k.Key(Normal, ActionQuit); got != "q" {
				t.Fatalf("failed Apply should return defaults, quit = %q", got)
			}
		})
	}
}

func TestNormalizeKey(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{" ", "space"},
		{"space", "space"},
		{"escape", "esc"},
		{"return", "enter"},
		{"H", "H"},
		{"?", "?"},
		{"CTRL+SHIFT+a", "ctrl+shift+a"},
		{"shift+ctrl+a", "ctrl+shift+a"},
		{"  ctrl+s  ", "ctrl+s"},
		{"F2", "f2"},
		{"down", "down"},
	}
	for _, tt := range tests {
		got, err := NormalizeKey(tt.in)
		if err != nil {
			t.Errorf("NormalizeKey(%q) unexpected error: %v", tt.in, err)
			continue
		}
		if got != tt.want {
			t.Errorf("NormalizeKey(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}

	for _, bad := range []string{"", "\n", "hyperjump", "ctrl+ctrl+a", "ctrl+", "word"} {
		if _, err := NormalizeKey(bad); err == nil {
			t.Errorf("NormalizeKey(%q) should fail", bad)
		}
	}
}

func TestDisplayKey(t *testing.T) {
	tests := map[string]string{
		"H":            "H",
		"?":            "?",
		"space":        "Space",
		"enter":        "Enter",
		"esc":          "Esc",
		"ctrl+s":       "Ctrl+S",
		"ctrl+shift+a": "Ctrl+Shift+A",
		"up":           "↑",
		"f2":           "F2",
	}
	for key, want := range tests {
		if got := DisplayKey(key); got != want {
			t.Errorf("DisplayKey(%q) = %q, want %q", key, got, want)
		}
	}
}
