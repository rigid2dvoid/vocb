# ADR 0004: English-only Idiom search, edit, and delete; no management UI in Vocab

- Status: Accepted
- Date: 2026-12-26

## Context

The two modes protect different kinds of memory work.

In Vocab Mode, the absence of a list and a search box is intentional. Trying
to recall whether a word has already been captured is part of the practice.
The only management the mode needs is resolving a duplicate: change the old
meaning or return to the draft.

In Idiom Mode, phrases are visible and repetition is legitimate because the
same expression can carry different nuances. A list without search becomes
unusable quickly, and entries need to be correctable and removable.

The field that identifies a phrase is English. Meanings may be written in any
language, so searching them by default would produce unpredictable results.

## Decision

### Idiom search

- Search is available only in Idiom Mode. `/` focuses the search input.
- Matching is a case-insensitive substring check against the **English side
  only**. It uses Unicode-aware lowercasing in Go and does not search
  `meaning`, apply fuzzy matching, or fold accents.
- Filtering happens in memory over the loaded idiom list. The list is small
  enough for a personal notebook, and in-memory filtering gives immediate
  live results without adding query syntax to SQLite.
- Typing filters as it goes. `Enter` keeps the current query and returns to
  normal list navigation; `Escape` clears the query and closes search.
- Navigation, edit, and delete operate on the filtered list. If an edit makes
  the selected entry stop matching, it disappears from the filtered view but
  remains saved, and the interface says it is hidden by the current search.

### Idiom edit and delete

- `e` opens the selected idiom as an editable `english = meaning` line. Both
  sides may change. There is no duplicate check, and `Enter` saves immediately.
- `d` opens a confirmation showing the selected entry. Only the configured
  confirm key removes it; the default is `y`. `n` or `Escape` cancels, and No
  is the safe default. Deletion is permanent and has no undo.
- After an edit or delete, selection follows the edited entry when possible,
  otherwise it clamps to a valid row.

### Vocab boundaries

- Vocab has no list, no search, no general edit, and no delete action.
- Its only edit path is the duplicate prompt. There, `e` changes the old
  meaning while freezing the English anchor; `n` or `Escape` keeps the old
  entry and returns the user's untouched draft to capture.

## Alternatives considered

- **Search meanings too.** Convenient for some notes, but it makes the
  meaning side part of the matching rules, which conflicts with the rule that
  only English is the anchor.
- **SQL `LIKE` filtering.** SQLite's built-in case-insensitive matching is
  limited for non-ASCII English. Filtering the loaded slice in Go is simpler
  and consistent.
- **Soft delete with an undo history.** Safer, but adds recovery UI and a
  second state for every entry that the project does not need. A clear
  confirmation is the chosen guard.
- **A Vocab browser or bulk editor.** It would undermine the recall-first
  design and make Vocab behave like a generic dictionary.

## Consequences

- Idiom search never finds a phrase by its translation. Users search for the
  English word or phrase they remember.
- Hard deletes require confirmation but cannot be recovered inside vocb; a
  backup is a copy of the SQLite file.
- Editing an idiom under an active filter can make it vanish from view. The
  status line explains this instead of silently clearing the filter.
- Vocab typos in English cannot be corrected in v1; the exact-match rule and
  the absence of a list are deliberate constraints, not missing wiring.
