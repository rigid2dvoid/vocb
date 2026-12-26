# ADR 0002: English as the anchor, free-form meaning, and local SQLite storage

- Status: Accepted
- Date: 2026-12-26

## Context

vocb is aimed at people learning English. A learner may write the meaning in
Indonesian, Spanish, Japanese, or any other language, and may mix languages
between entries. The project's first user happens to be Indonesian; the data
model should not encode that accident.

Two different operations depend on text values:

1. Vocab duplicate detection must be strict and predictable.
2. Idiom search should be convenient and only needs to find the English phrase.

The data is personal and local, must survive restarts, and should be easy to
back up as a single file. Installation through Go tooling, a Nix flake, and
release binaries should not require a C compiler.

## Decision

### Data model

- `english` is the anchor of every entry. It participates in Vocab duplicate
  checks and Idiom search.
- The other field is named `meaning`, not `indonesia`. It is free-form text in
  any language. No language tag is stored, no spell check is applied, and it
  never triggers a duplicate or search match.
- The input syntax is `english = meaning`. The line is split at the first `=`.
  Whitespace immediately around the separator and at the outer edges is
  treated as syntax and trimmed. After that, values are preserved exactly:
  no case folding, no typo correction, no Unicode normalization, and no
  collapsing of interior whitespace.
- In Vocab Mode the trimmed `english` value is unique with SQLite's binary
  collation. `Run` and `run` are therefore different anchors.
- In Idiom Mode there is no uniqueness constraint at all.

### Persistence

- One SQLite database stores two tables, `vocab_entries` and `idiom_entries`,
  with the fields described in the project proposal. The pronunciation or
  second-language label is intentionally absent.
- The database lives at `$XDG_DATA_HOME/vocb/vocb.db` (default
  `~/.local/share/vocb/vocb.db`). The application creates its directory with
  mode `0700` and the database with mode `0600`.
- Timestamps are stored as UTC RFC 3339 text. Vocab entries have `created_at`
  and `updated_at`; Idiom entries have only `created_at`.
- Schema changes use an ordered migration list and `PRAGMA user_version`.
  Version 1 creates both tables.
- The driver is `modernc.org/sqlite`, a pure-Go implementation. The process
  keeps one database connection with a busy timeout. Multiple processes can
  still open the database; SQLite serializes writes.
- A Vocab insert uses `ON CONFLICT(english) DO NOTHING` inside a transaction.
  If no row was inserted, the existing row is read and returned as the
  duplicate. The unique index, not a prior SELECT, decides whether an entry
  exists.
- Editing a duplicate changes only the old entry's meaning and `updated_at`.
  The English anchor is immutable in that flow.

## Alternatives considered

- **A JSON or JSON Lines file.** Easy to inspect, but uniqueness, atomic
  updates, and later queries would have to be implemented by hand.
- **A CGO SQLite driver.** Fast and common, but adds a C toolchain to builds
  and complicates reproducible packaging. The pure-Go driver is sufficient
  for a local notebook.
- **Keeping the column name `indonesia`.** Shorter for the first user, but
  misleading for every other learner and for mixed-language notes.
- **Case-insensitive duplicates or Unicode normalization.** Easier matching,
  but it would break the explicit exact-match rule and make two visually
  similar strings silently collide.

## Consequences

- Leading or trailing spaces cannot be part of a stored value; interior
  spaces, punctuation, and letter case are preserved.
- Two Vocab entries that differ only by letter case can coexist. Users who
  want a corrected capitalization can create a new entry and, because Vocab
  has no general delete UI, keep both. This is the cost of exact matching.
- The meanings have no language metadata, so search cannot be restricted by
  language and meanings are never searchable.
- The database is a single local file suitable for copying while vocb is
  closed. It is not a sync format or a multi-user store.
