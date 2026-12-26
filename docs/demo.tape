# Regenerate docs/assets/demo.gif from the real TUI.
#
# Requirements:
#   - a vocb binary at ./vocb
#   - VHS (https://github.com/charmbracelet/vhs)
#
# Run from the repository root:
#   vhs docs/demo.tape

Output docs/assets/demo.gif

Require bash

Set Shell "bash"
Set FontFamily "DejaVu Sans Mono"
Set FontSize 16
Set Width 1000
Set Height 680
Set Padding 20
Set LineHeight 1.2
Set Framerate 12
Set Theme "Catppuccin Mocha"
Set TypingSpeed 20ms

# Use throwaway XDG directories so the recording never touches real notes.
Hide
Type "export XDG_DATA_HOME=$(mktemp -d) XDG_CONFIG_HOME=$(mktemp -d); clear"
Enter
Sleep 250ms
Type "./vocb"
Enter
Sleep 900ms
Show

# Vocab Mode: capture two words, then meet the duplicate prompt.
Type "serendipity = kebetulan"
Sleep 200ms
Enter
Sleep 450ms
Type "resilient = tangguh"
Sleep 200ms
Enter
Sleep 450ms
Type "serendipity = keberuntungan"
Sleep 200ms
Enter
Sleep 1100ms
Type "n"
Sleep 450ms

# Leave capture, switch to Idiom Mode.
Escape
Sleep 250ms
Type "L"
Sleep 350ms

# Idiom Mode: duplicates are allowed, newest first.
Type "break the ice = mencairkan suasana"
Sleep 150ms
Enter
Sleep 350ms
Type "once in a blue moon = jarang sekali"
Sleep 150ms
Enter
Sleep 350ms
Type "hit the books = belajar giat"
Sleep 150ms
Enter
Sleep 350ms
Escape
Sleep 300ms

# English-only, case-insensitive search, then the edit view for the match.
Type "/"
Type "BLUE"
Sleep 1000ms
Enter
Sleep 350ms
Type "e"
Sleep 1000ms
Escape
Sleep 300ms

# Help always mirrors the active keymap.
Type "?"
Sleep 1900ms
Type "?"
Sleep 500ms
