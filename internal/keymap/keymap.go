// Package keymap defines configurable keyboard actions for vocb.
//
// Bindings are scoped by context so a key can mean different things in normal
// navigation, the duplicate prompt, and the delete confirmation. The capture,
// search, and edit text inputs keep Enter and Esc fixed.
package keymap

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Context groups actions that cannot collide with each other.
type Context string

const (
	Normal    Context = "normal"
	Duplicate Context = "duplicate"
	Delete    Context = "delete"
)

// Action is a logical command. Its key can be changed without touching the TUI.
type Action string

const (
	ActionInput        Action = "input"
	ActionSearch       Action = "search"
	ActionNext         Action = "next"
	ActionPrevious     Action = "previous"
	ActionEdit         Action = "edit"
	ActionDelete       Action = "delete"
	ActionModePrevious Action = "mode_previous"
	ActionModeNext     Action = "mode_next"
	ActionHelp         Action = "help"
	ActionQuit         Action = "quit"
	ActionCancel       Action = "cancel"
	ActionConfirm      Action = "confirm"
)

var orderedContexts = []Context{Normal, Duplicate, Delete}

var orderedActions = map[Context][]Action{
	Normal: {
		ActionInput,
		ActionSearch,
		ActionNext,
		ActionPrevious,
		ActionEdit,
		ActionDelete,
		ActionModePrevious,
		ActionModeNext,
		ActionHelp,
		ActionQuit,
	},
	Duplicate: {ActionEdit, ActionCancel},
	Delete:    {ActionConfirm, ActionCancel},
}

var defaults = map[Context]map[Action]string{
	Normal: {
		ActionInput:        "i",
		ActionSearch:       "/",
		ActionNext:         "j",
		ActionPrevious:     "k",
		ActionEdit:         "e",
		ActionDelete:       "d",
		ActionModePrevious: "H",
		ActionModeNext:     "L",
		ActionHelp:         "?",
		ActionQuit:         "q",
	},
	Duplicate: {
		ActionEdit:   "e",
		ActionCancel: "n",
	},
	Delete: {
		ActionConfirm: "y",
		ActionCancel:  "n",
	},
}

// Keymap maps every action in every context to one key. It is immutable after
// construction; Apply returns a new value.
type Keymap struct {
	bindings map[Context]map[Action]string
}

// Default returns the built-in LazyVim-inspired bindings.
func Default() Keymap {
	return clone(defaults)
}

func clone(src map[Context]map[Action]string) Keymap {
	out := Keymap{bindings: make(map[Context]map[Action]string, len(src))}
	for ctx, actions := range src {
		out.bindings[ctx] = make(map[Action]string, len(actions))
		for action, key := range actions {
			out.bindings[ctx][action] = key
		}
	}
	return out
}

// Key returns the configured key for an action.
func (k Keymap) Key(ctx Context, action Action) string {
	return k.bindings[ctx][action]
}

// Action resolves a key in a context. Duplicate keys are rejected by Apply, so
// the result is always unique.
func (k Keymap) Action(ctx Context, key string) (Action, bool) {
	for _, action := range orderedActions[ctx] {
		if k.bindings[ctx][action] == key {
			return action, true
		}
	}
	return "", false
}

// Display returns a human-readable label for the key bound to an action.
func (k Keymap) Display(ctx Context, action Action) string {
	return DisplayKey(k.bindings[ctx][action])
}

// Apply overlays config overrides on the defaults. Overrides are validated as
// a whole: if anything is invalid, defaults and all errors are returned so the
// caller can launch with a safe keymap and a warning.
func Apply(overrides map[string]map[string]string) (Keymap, []error) {
	if len(overrides) == 0 {
		return Default(), nil
	}

	out := Default()
	var errs []error

	contexts := make([]string, 0, len(overrides))
	for name := range overrides {
		contexts = append(contexts, name)
	}
	sort.Strings(contexts)

	for _, name := range contexts {
		ctx := Context(name)
		if _, ok := orderedActions[ctx]; !ok {
			errs = append(errs, fmt.Errorf("keys.%s: unknown context", name))
			continue
		}
		actions := overrides[name]
		names := make([]string, 0, len(actions))
		for action := range actions {
			names = append(names, action)
		}
		sort.Strings(names)
		for _, actionName := range names {
			action := Action(actionName)
			if !knownAction(ctx, action) {
				errs = append(errs, fmt.Errorf("keys.%s.%s: unknown action", name, actionName))
				continue
			}
			key, err := NormalizeKey(actions[actionName])
			if err != nil {
				errs = append(errs, fmt.Errorf("keys.%s.%s: %w", name, actionName, err))
				continue
			}
			if key == "ctrl+c" || key == "esc" {
				errs = append(errs, fmt.Errorf("keys.%s.%s: %q is reserved", name, actionName, key))
				continue
			}
			out.bindings[ctx][action] = key
		}
	}

	for _, ctx := range orderedContexts {
		seen := make(map[string]Action, len(orderedActions[ctx]))
		for _, action := range orderedActions[ctx] {
			key := out.bindings[ctx][action]
			if previous, ok := seen[key]; ok {
				errs = append(errs, fmt.Errorf(
					"keys.%s: %q is bound to both %s and %s",
					ctx, DisplayKey(key), previous, action,
				))
				continue
			}
			seen[key] = action
		}
	}

	if len(errs) > 0 {
		return Default(), errs
	}
	return out, nil
}

func knownAction(ctx Context, action Action) bool {
	for _, candidate := range orderedActions[ctx] {
		if candidate == action {
			return true
		}
	}
	return false
}

var namedKeys = map[string]bool{
	"enter": true, "esc": true, "tab": true, "space": true,
	"backspace": true, "delete": true, "insert": true,
	"home": true, "end": true, "pgup": true, "pgdown": true,
	"up": true, "down": true, "left": true, "right": true,
	"f1": true, "f2": true, "f3": true, "f4": true,
	"f5": true, "f6": true, "f7": true, "f8": true,
	"f9": true, "f10": true, "f11": true, "f12": true,
}

var modifiers = []string{"ctrl", "alt", "shift", "meta", "hyper", "super"}

// NormalizeKey validates a configured key and converts it to the notation
// emitted by Bubble Tea. Single printable characters keep their case; named
// keys and modifier combinations are normalized to lowercase.
func NormalizeKey(raw string) (string, error) {
	if raw == "" {
		return "", fmt.Errorf("key cannot be empty")
	}
	if raw == " " {
		return "space", nil
	}
	if strings.ContainsAny(raw, "\n\r\t") {
		return "", fmt.Errorf("invalid key %q", raw)
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("invalid key %q", raw)
	}
	if utf8.RuneCountInString(trimmed) == 1 {
		r, _ := utf8.DecodeRuneInString(trimmed)
		if unicode.IsControl(r) {
			return "", fmt.Errorf("invalid key %q", raw)
		}
		return trimmed, nil
	}

	lower := strings.ToLower(trimmed)
	switch lower {
	case "escape":
		return "esc", nil
	case "return":
		return "enter", nil
	}
	if namedKeys[lower] {
		return lower, nil
	}

	parts := strings.Split(lower, "+")
	if len(parts) < 2 {
		return "", fmt.Errorf("unknown key %q", raw)
	}
	base := parts[len(parts)-1]
	if !namedKeys[base] && utf8.RuneCountInString(base) != 1 {
		return "", fmt.Errorf("unknown key %q", raw)
	}
	used := make(map[string]bool)
	for _, mod := range parts[:len(parts)-1] {
		valid := false
		for _, known := range modifiers {
			if mod == known {
				valid = true
				break
			}
		}
		if !valid {
			return "", fmt.Errorf("unknown modifier %q in %q", mod, raw)
		}
		if used[mod] {
			return "", fmt.Errorf("duplicate modifier %q in %q", mod, raw)
		}
		used[mod] = true
	}

	var b strings.Builder
	for _, mod := range modifiers {
		if used[mod] {
			b.WriteString(mod)
			b.WriteByte('+')
		}
	}
	b.WriteString(base)
	return b.String(), nil
}

// DisplayKey formats a normalized key for help and footer hints.
func DisplayKey(key string) string {
	if utf8.RuneCountInString(key) == 1 {
		return key
	}
	switch key {
	case "space":
		return "Space"
	case "esc":
		return "Esc"
	case "enter":
		return "Enter"
	case "tab":
		return "Tab"
	case "backspace":
		return "Backspace"
	case "delete":
		return "Delete"
	case "insert":
		return "Insert"
	case "home":
		return "Home"
	case "end":
		return "End"
	case "pgup":
		return "PgUp"
	case "pgdown":
		return "PgDn"
	case "up":
		return "↑"
	case "down":
		return "↓"
	case "left":
		return "←"
	case "right":
		return "→"
	}
	if len(key) >= 2 && key[0] == 'f' {
		if _, err := fmt.Sscanf(key[1:], "%d", new(int)); err == nil {
			return strings.ToUpper(key)
		}
	}
	if !strings.Contains(key, "+") {
		return strings.ToUpper(key)
	}
	parts := strings.Split(key, "+")
	for i, part := range parts {
		if i < len(parts)-1 {
			switch part {
			case "ctrl":
				parts[i] = "Ctrl"
			case "alt":
				parts[i] = "Alt"
			case "shift":
				parts[i] = "Shift"
			case "meta":
				parts[i] = "Meta"
			case "hyper":
				parts[i] = "Hyper"
			case "super":
				parts[i] = "Super"
			}
			continue
		}
		if utf8.RuneCountInString(part) == 1 {
			parts[i] = strings.ToUpper(part)
		} else {
			parts[i] = DisplayKey(part)
		}
	}
	return strings.Join(parts, "+")
}
