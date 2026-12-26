# Keybindings and configuration

vocb opens in **Vocab Mode** with the capture input focused. Type
`english = meaning` and press `Enter`. Printable keys belong to the input until
you press `Esc`; `Esc` opens normal navigation, where the command keys below
are active.

## Default bindings

### Normal navigation

Active after leaving an input with `Esc`.

| Key | Action | Where |
| --- | --- | --- |
| `i` | Focus the capture input | Both modes |
| `/` | Search English idioms | Idiom Mode only |
| `j` / `k` | Move down / up the Idiom list | Idiom Mode only |
| `e` | Edit the selected idiom | Idiom Mode only |
| `d` | Delete the selected idiom (asks first) | Idiom Mode only |
| `H` / `L` | Switch mode | Both modes |
| `?` | Open help | Both modes |
| `q` | Quit | Both modes |

`/` in Vocab Mode explains that search is intentionally unavailable; it does
not open a search box. Vocab has no list, general edit, or delete command.

### Prompts

| Context | Key | Action |
| --- | --- | --- |
| Vocab duplicate | `e` | Edit the existing meaning; English stays fixed |
| Vocab duplicate | `n` or `Esc` | Keep the existing entry and return to your draft |
| Delete idiom | `y` | Delete permanently |
| Delete idiom | `n` or `Esc` | Cancel |

### Fixed keys

These keys are not configurable:

- `Enter` submits the capture, search, or edit input.
- `Esc` leaves the capture, search, or edit input. In search it clears the
  query; in edit it cancels the change.
- `Esc` always acts as No in the duplicate prompt and Cancel in the delete
  prompt.
- `Ctrl+C` quits from anywhere, including while typing.
- `?`, `q`, and `Esc` close the help overlay.

## Configuration file

The optional file is:

```text
$XDG_CONFIG_HOME/vocb/config.toml
```

If `XDG_CONFIG_HOME` is unset or relative, the fallback is
`~/.config/vocb/config.toml`. vocb does not create this file for you. Start
from [`docs/config.example.toml`](config.example.toml) and copy it into place.

Bindings are grouped by context:

| Context | Actions |
| --- | --- |
| `normal` | `input`, `search`, `next`, `previous`, `edit`, `delete`, `mode_previous`, `mode_next`, `help`, `quit` |
| `duplicate` | `edit`, `cancel` |
| `delete` | `confirm`, `cancel` |

A key may be reused across contexts, but the same key cannot be assigned to
two actions in one context.

### Example

```toml
[keys.normal]
input = "a"
search = "/"
next = "down"
previous = "up"
edit = "e"
delete = "d"
mode_previous = "1"
mode_next = "2"
help = "h"
quit = "ctrl+q"

[keys.duplicate]
edit = "e"
cancel = "n"

[keys.delete]
confirm = "x"
cancel = "n"
```

With two modes, both `mode_previous` and `mode_next` switch to the other mode.
They are separate actions so each key can be changed independently.

### Key syntax

- A single printable character is written as itself. Case matters: `"H"` and
  `"h"` are different keys, and shifted symbols are written as the character
  they produce (`"?"`, `"/"`, `"H"`).
- Named keys are lowercase: `enter`, `tab`, `space`, `backspace`, `delete`,
  `insert`, `home`, `end`, `pgup`, `pgdown`, `up`, `down`, `left`, `right`,
  `f1` through `f12`.
- Modifiers are joined with `+`: `"ctrl+q"`, `"alt+j"`, `"ctrl+shift+a"`.
  Modifier order is normalized to `ctrl`, `alt`, `shift`, `meta`, `hyper`,
  `super`.
- `space` may also be written as `" "`.
- Multi-key sequences such as `gg` or `space v` are not supported.
- `esc` and `ctrl+c` are reserved and cannot be bound.

### When the file is wrong

Overrides are validated as a whole. If the TOML is malformed, has unknown
top-level keys, names an unknown context or action, uses an invalid key, tries
to bind a reserved key, or assigns one key twice in a context, vocb ignores the
whole override set, keeps the defaults, and shows a warning above the footer.
The app remains usable while you fix the file.

A missing config file is normal and produces no warning.
