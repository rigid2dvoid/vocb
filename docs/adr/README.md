# Architecture decision records

These records explain the non-obvious choices behind vocb: what problem each
decision addresses, what was chosen, and what follows from it. They describe
the project at a conceptual level; the source remains the source of truth.

| ADR | Decision |
| --- | --- |
| [0001](0001-tui-stack-and-input-model.md) | Bubble Tea v2 with an input-first, context-based state machine |
| [0002](0002-english-anchor-and-storage.md) | English as the anchor, free-form meaning, and local SQLite storage |
| [0003](0003-contextual-keybindings.md) | Context-scoped actions with a validated TOML override file |
| [0004](0004-idiom-search-and-management.md) | English-only Idiom search, edit, and delete; no management UI in Vocab |
| [0005](0005-packaging-and-distribution.md) | Pure-Go builds, a thin Nix flake, and GitHub release artifacts |
| [0006](0006-capsules-and-import.md) | Capsules as AI-facing prompts and an explicit append-only import boundary |
