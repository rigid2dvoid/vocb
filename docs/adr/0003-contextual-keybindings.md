# ADR 0003: Context-scoped actions with a validated TOML override file

- Status: Accepted
- Date: 2026-12-26

## Context

The default keys should be familiar to a Neovim/LazyVim user, especially in
normal navigation, but different situations must not share a keymap blindly:
`e` means "edit the selected idiom" in the Idiom list and "edit the existing
meaning" in the Vocab duplicate prompt. The delete confirmation needs its own
safe keys. Users also asked for local customization without editing source.

A broken keybinding file must not make the application impossible to use.

## Decision

- Actions have names (`input`, `search`, `next`, `edit`, `help`, and so on).
  Bindings are grouped into three contexts: `normal`, `duplicate`, and
  `delete`. A key may be reused across contexts but not within one context.
- The optional config file is TOML at `$XDG_CONFIG_HOME/vocb/config.toml`
  (default `~/.config/vocb/config.toml`). It is not created on first run.
- Overrides are merged onto the defaults. They are validated as a whole:
  unknown contexts or actions, invalid key names, reserved keys, and
  duplicate keys within a context reject the entire override set. The app
  then runs with the defaults and shows a persistent warning above the footer.
- `Escape` and `Ctrl+C` cannot be bound. `Enter` and `Escape` in capture,
  search, and edit inputs are fixed, and `Escape` always acts as "No" or
  "Cancel" in prompts. `Enter` may still be assigned to an action in normal
  navigation.
- Defaults are input-first and LazyVim-inspired: `i` focuses capture, `/`
  opens Idiom search, `j`/`k` move through the Idiom list, `e` edits, `d`
  deletes, `H`/`L` switch mode, `?` opens help, and `q` quits from normal
  navigation. The duplicate prompt uses `e`/`n`; delete confirmation uses
  `y`/`n`.
- Bindings support single printable characters, named keys, and modifier
  combinations such as `ctrl+q`. Multi-key sequences and a separate leader
  mode are not supported. Shifted symbols are bound by the character they
  produce (`?`, `H`).
- The footer and help overlay are generated from the active keymap, so custom
  keys are shown rather than the defaults.
- With the two current modes, both mode-switch actions move to the other
  mode. They remain separate actions so either key can be changed, and so more
  modes can be added later without changing the config shape.

## Consequences

- A user can rearrange single-key commands but cannot create Vim-style
  multi-key sequences such as `gg` or `space v`.
- A typo in one binding disables every override and displays a warning; this
  is deliberate so a partially applied, surprising keymap is never active.
- Prompts and text entry keep a small set of fixed keys, which guarantees that
  the user can always submit, cancel, or quit.
- The config parser is intentionally strict about unknown top-level keys.
  Future versions that add options must document those options before users
  can put them in the same file.
