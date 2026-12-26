# ADR 0006: Capsules as AI-facing text and an explicit import boundary

- Status: Accepted
- Date: 2026-12-27

## Context

Learners already have material: word lists, scattered notes, rough drafts, or
transcripts. Getting that material into vocb one capture at a time is slow.
An AI assistant can reshape it, but general assistants tend to correct
spelling, normalize capitalization, translate meanings, or add explanations.
For a personal notebook, those corrections erase the learner's own starting
point. The learner wants to revise the material themselves.

Two ways to bridge the gap were considered:

- Let users drop AI output into the data directory and index it automatically.
  That is implicit: a file appears and the database changes without an
  explicit action, and malformed or partial files become hard to reason about.
- Add a separate import command with a narrow text contract. The user decides
  when data enters, can preview the result, and gets a clear report.

The prompt itself should be usable with any assistant, without an API key,
network call, plugin, or runtime integration inside vocb.

## Decision

### Capsules

- A capsule is a plain-text prompt file. There is one capsule in this project:
  `capsules/capsules.txt`. `capsules/README.md` is the human guide, with a
  direct download link to the text file.
- Capsules are never loaded by the Go program. They are not embedded in the
  binary, versioned into the database, or sent anywhere by vocb. The user
  attaches or pastes the prompt into an AI assistant together with their own
  material.
- The capsule asks the assistant to return only plain text in two sections,
  `[vocab]` and `[idiom]`. Entries are `english = meaning`, one per line.
  There is no `[needs-review]` section; every source item must be placed in
  one of the two sections so the result can be imported without a manual
  pre-pass.
- The **English side is preserved verbatim**: no spelling, typo,
  capitalization, punctuation, or word-order correction. The **meaning side**
  is mapped to the closest meaning the user intended from the material and
  context; minimal rephrasing is allowed there, and meanings stay in the
  language the user used. This split keeps the anchor trustworthy while still
  yielding usable entries.
- The assistant classifies single words and short terms as `[vocab]` and
  multi-word phrases or idioms as `[idiom]`. When unsure it chooses the
  closest fit rather than inventing another section. The user reviews the
  result afterward.
- The prompt is documentation for an AI, not a guarantee. No automated check
  can prove that an assistant preserved the source wording. The capsule and
  its guide tell the user to review the output before importing.

### Import

- `vocb import [--dry-run] <file|->` is the only bridge from capsule output to
  the database. Reading `-` from standard input is supported.
- The importer accepts only blank lines, `[vocab]`/`[idiom]` headers, and
  `english = meaning` lines with spaces around the separator. It is stricter
  than the single-line capture parser: the spaced separator lets an English
  value contain an equals sign without being split at that character.
- The entire document is parsed before the database is opened. Any invalid
  line or unknown section (including `[needs-review]`) rejects the whole file
  with line numbers, so partial imports cannot happen.
- The import calls `Notebook.Import`, which validates every pair and delegates
  to one SQLite transaction in `Store.Import`. Import only appends:
  - exact Vocab duplicates, whether already stored or repeated within the
    file, are skipped and counted;
  - existing meanings are never overwritten;
  - all Idiom entries are inserted, including duplicates.
- `--dry-run` performs the same inserts inside a transaction and rolls it
  back. This reuses the real constraints and gives an exact preview without
  leaving entries behind. It may create an empty database and schema when none
  existed, but it writes no entries.
- There is no watcher, no auto-indexing of a drop folder, and no database
  write from an AI session. The user runs the command.
- No special CI job is added for capsule text. The existing Go test suite
  covers the importer, store transaction, CLI wiring, and documentation
  examples.

## Consequences

- A user can feed a familiar notebook to their AI, review the answer, and
  import the result without touching SQLite or retyping entries.
- Import cannot update an existing Vocab entry. If a generated file contains a
  different meaning for an existing English anchor, that row is skipped; the
  user can edit the old meaning through the normal duplicate flow in the TUI.
- There is no review bucket in the file. Anything the assistant cannot fit
  still lands under `[vocab]` or `[idiom]` using its best reading, and the user
  is responsible for revising it before or after import.
- A malformed file is rejected as a whole. The user fixes the text and tries
  again instead of wondering which rows were applied.
- Imported Idiom order is insertion order, but the list view is newest first,
  so the last idiom in the file appears at the top.
- The capsule text is versioned with the application so the format and the
  importer can evolve together, but the prompt is only prose; updating it does
  not require rebuilding or restarting vocb.
