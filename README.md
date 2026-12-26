# vocb

**Vocabulary & Idiom Capture Buffer** — a keyboard-first terminal notebook for
English learners.

[![CI](https://github.com/rigid2dvoid/vocb/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/rigid2dvoid/vocb/actions/workflows/ci.yml)
[![License: GPL-3.0-only](https://img.shields.io/badge/license-GPL--3.0--only-blue.svg)](LICENSE)
[![Go 1.26+](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Nix flake](https://img.shields.io/badge/Nix-flake-5277C3?logo=nixos&logoColor=white)](flake.nix)

![vocb demo](docs/assets/demo.gif)

vocb is a small, fast TUI for writing down English words and idioms together
with what they mean to you. English is always the anchor. The other side is
free-form: use Indonesian, Spanish, Japanese, or any mix that helps you.
There is no audio, no quiz schedule, no account, and no cloud.

It is built around one idea: a notebook should get out of the way. Open a
terminal, type `english = meaning`, press `Enter`, and keep going.

## Two modes, two jobs

| | `VOCAB MODE` | `IDIOM MODE` |
| --- | --- | --- |
| For | Single words and short terms | Phrases and idioms, including near-duplicates with different nuances |
| Duplicate check | Yes, on the English side | No; repeated wording is allowed |
| Search | Intentionally absent | Yes, on the English side |
| Entry list | Not shown | Shown, with edit and delete |

The modes are meant to feel different because they train different habits.

## How you use it

The recording above is vocb running against throwaway data. Here is the same
flow in words.

### Capture a word in Vocab Mode

1. Run `vocb`. It opens in `-- VOCAB MODE --` with the input ready.
2. Type `serendipity = kebetulan` and press `Enter`.
3. The word is saved and the input is ready for the next one.

The duplicate check looks at the English side only, and it is exact. `run` and
`Run` are different words; `run = berlari` and `run = lari` are the same entry.
Spaces around `=` are just syntax.

If that English word is already in your notebook, vocb shows the existing
entry next to your draft:

- Press `e` to **Edit** the existing meaning. The English word stays fixed.
- Press `n` (or `Esc`) for **No**. The old entry is untouched and your draft is
  still in the input, ready to change or discard.

Vocab Mode deliberately has no list and no search. Trying to remember whether
you already captured a word is part of the practice.

### Work with idioms in Idiom Mode

Press `Esc` to leave the input, then press `H` or `L` to switch to
`-- IDIOM MODE --`. The capture input is ready again.

1. Type `break the ice = mencairkan suasana` and press `Enter`. Idioms are
   saved without duplicate checks.
2. Press `Esc` to browse the list. Move with `j` and `k`.
3. Press `/` and type English text to filter. The search ignores letter case
   and looks at the English side only—never at the meaning. Press `Enter` to
   keep the filter and keep browsing, or `Esc` to clear it.
4. Press `e` to edit the selected idiom, or `d` to delete it. Delete asks for
   confirmation; `y` confirms, `n` or `Esc` cancels.

If an edit makes an idiom stop matching the active search, it leaves the
filtered list but stays saved. The status line tells you that happened.

### Find your way around

While you are typing, every printable key is text. Press `Esc` to reach the
command layer:

| Key | What it does |
| --- | --- |
| `i` | Go back to the capture input |
| `/` | Search English idioms (Idiom Mode only) |
| `j` / `k` | Move through the idiom list |
| `e` / `d` | Edit / delete the selected idiom |
| `H` / `L` | Switch between Vocab and Idiom Mode |
| `?` | Open help and the full key list |
| `q` | Quit |

`Enter` and `Esc` in an input, `Esc` as No or Cancel in prompts, and `Ctrl+C`
anywhere are always fixed. Command keys for capture, search, edit, delete,
mode switching, help, and quit can be changed in the optional config file. See
[Keybindings and configuration](docs/keybindings.md).

## Capsules

A capsule is a plain-text prompt you hand to an AI assistant so its answer
comes back in a format vocb can import. Capsules are not data and vocb never
runs them or talks to an AI; it only reads the file you choose to import.

The project ships one capsule: **[Download capsules.txt](https://raw.githubusercontent.com/rigid2dvoid/vocb/main/capsules/capsules.txt)**.
It turns notes you already have into an import document. It is one text file
with no setup. See [how to use it and what it expects](capsules/README.md).

1. Give `capsules.txt` to your AI assistant, then provide your notes.
2. The assistant returns only `[vocab]` and `[idiom]` sections. It is told to
   leave your English exactly as written and to use the closest meaning you
   intended. You remain the editor.
3. Save the answer as a text file, check it, then preview and import:

   ```sh
   vocb import --dry-run vocab-import.txt
   vocb import vocab-import.txt
   ```

Import only appends entries. Existing Vocab entries are never overwritten:
exact English duplicates are skipped and reported, while Idiom entries are
always added. A malformed file aborts the whole import with line numbers.
There is no review section; every item lands under `[vocab]` or `[idiom]`, and
you revise what the assistant guessed.

## Install

### Nix

```sh
nix run github:rigid2dvoid/vocb
```

Install it into your profile:

```sh
nix profile install github:rigid2dvoid/vocb
```

The flake also exposes `packages.<system>.default` and a development shell:

```sh
nix develop github:rigid2dvoid/vocb
```

### Go

Requires Go 1.26 or newer:

```sh
go install github.com/rigid2dvoid/vocb/cmd/vocb@latest
```

### GitHub Releases

Linux `amd64` and `arm64` tarballs are published with `SHA256SUMS`. Download
the archive and `SHA256SUMS` from the releases page, verify, then unpack and
put `vocb` somewhere on your `PATH`.

### From source

```sh
git clone git@github.com:rigid2dvoid/vocb.git
cd vocb
go build -o vocb ./cmd/vocb
```

## Your data

Everything stays on your machine.

| What | Where |
| --- | --- |
| Notebook database | `$XDG_DATA_HOME/vocb/vocb.db` (fallback `~/.local/share/vocb/vocb.db`) |
| Optional config | `$XDG_CONFIG_HOME/vocb/config.toml` (fallback `~/.config/vocb/config.toml`) |

If an XDG variable is unset or relative, the fallback is used. The data
directory is private to your user, and the database file is readable and
writable only by you. vocb does not create a config file for you; start from
[`docs/config.example.toml`](docs/config.example.toml) if you want one.

To back up, copy `vocb.db` while vocb is closed. There is no sync service and
no account to lose.

A few edges are deliberate:

- English is compared exactly for Vocab duplicates: case, punctuation, and
  interior spacing matter. Meanings are never compared.
- Idiom search is case-insensitive, English-only, and literal substring
  matching. It does not search meanings or tolerate typos.
- Vocab has no list, search, general edit, or delete. Only Idiom entries can
  be edited or removed from their list.
- The interface needs at least 76 × 24 terminal cells.

## Stack

Go, [Bubble Tea](https://github.com/charmbracelet/bubbletea) with Bubbles and
Lip Gloss for the TUI, a pure-Go SQLite driver for local storage, and TOML for
optional settings. The result is a single binary with no C toolchain
requirement. The reasoning behind these choices is recorded in
[the architecture decisions](docs/adr/README.md).

## License

GPL-3.0-only. See [LICENSE](LICENSE).
