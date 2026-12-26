# ADR 0001: TUI stack and input-first state machine

- Status: Accepted
- Date: 2026-12-26

## Context

vocb should feel like an editor buffer in the terminal: fast to open, fast to
capture, and controllable without a mouse. The interaction is not a single
form. Depending on what the user is doing, a key such as `e` may be text, may
edit the selected idiom, or may edit a duplicate's meaning. Commands that
would normally be single letters must not steal text while the user is typing.

The project also needs a TUI that is testable without a real terminal and a
single binary that is easy to package.

## Decision

Use Go with Bubble Tea v2, Bubbles v2, and Lip Gloss v2.

- Bubble Tea's update/view loop keeps state transitions explicit and allows
  key sequences and rendered frames to be tested directly.
- Bubbles supplies a single-line text input with editing, paste, and cursor
  behavior. Lip Gloss handles layout, borders, width-aware truncation, and
  styling.
- The application has one root model with two independent pieces of state:
  the active **mode** (Vocab or Idiom) and the active **context**. Contexts are
  capture, normal navigation, search, duplicate prompt, Vocab meaning edit,
  Idiom edit, delete confirmation, and help.
- Startup goes straight to Vocab capture. Escape leaves a text input and
  enters normal navigation. While a text input is focused, printable keys
  (including `?`, `/`, `q`, `H`, and `L`) belong to that input.
- Mode switching, search, editing, deleting, help, and quitting are commands
  in normal navigation. Prompts use direct decision keys, and delete is a
  confirmation prompt rather than an immediate action.
- The interactive session renders in the alternate screen. The full frame is
  laid out to the terminal size, with a minimum usable size of 76 × 24 cells.

## Alternatives considered

- **An immediate-mode widget toolkit with built-in forms.** Less code for a
  generic form, but a poorer fit for an editor-like capture buffer and for
  context-sensitive single-key commands.
- **Plain prompt loops without an alternate screen.** Simple to build, but
  scrolling history would compete with the list, search bar, and help panel.
- **A web interface or a shell script.** Both add a runtime or integration
  surface that a single local TUI does not need.

## Consequences

- The UI is a state machine, so new contexts must be added deliberately and
  covered by model tests.
- `Enter` and `Escape` inside text inputs are fixed; configuration cannot
  remove the only reliable ways to submit, leave, or cancel a text entry.
- Rendering is driven by the root model rather than by widget callbacks. This
  keeps flows such as duplicate resolution and filtered selection in one
  place.
- The project follows the current major versions of the Charm libraries and
  therefore requires a recent Go toolchain.
