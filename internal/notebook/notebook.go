// Package notebook contains the capture rules for vocb.
//
// English is the anchor of every entry. The other side is free-form text that
// may be written in any language. Only the English side participates in Vocab
// duplicate checks and Idiom search.
package notebook

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Parsing and validation errors. TUI messages are built from these sentinels.
var (
	ErrMissingEquals = errors.New("missing '='")
	ErrEmptyEnglish  = errors.New("English side is empty")
	ErrEmptyMeaning  = errors.New("meaning side is empty")
	ErrNotFound      = errors.New("entry not found")
)

// VocabEntry is one captured English word or single term and its meaning.
type VocabEntry struct {
	ID        int64
	English   string
	Meaning   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// IdiomEntry is one captured English phrase or idiom and its meaning.
type IdiomEntry struct {
	ID        int64
	English   string
	Meaning   string
	CreatedAt time.Time
}

// CaptureResult reports whether a Vocab capture created a new entry or found
// an existing English anchor. On a duplicate, Entry is the existing entry.
type CaptureResult struct {
	Entry     VocabEntry
	Duplicate bool
}

// EntryInput is a validated English/meaning pair waiting to be imported.
type EntryInput struct {
	English string
	Meaning string
}

// ImportResult reports what a bulk import added and skipped.
type ImportResult struct {
	VocabAdded   int
	VocabSkipped int
	IdiomsAdded  int
}

// Repository is the persistence contract used by Notebook.
type Repository interface {
	InsertVocab(ctx context.Context, english, meaning string, at time.Time) (entry VocabEntry, duplicate bool, err error)
	UpdateVocabMeaning(ctx context.Context, id int64, meaning string, at time.Time) (VocabEntry, error)
	CountVocab(ctx context.Context) (int, error)

	InsertIdiom(ctx context.Context, english, meaning string, at time.Time) (IdiomEntry, error)
	ListIdioms(ctx context.Context) ([]IdiomEntry, error)
	UpdateIdiom(ctx context.Context, id int64, english, meaning string) (IdiomEntry, error)
	DeleteIdiom(ctx context.Context, id int64) error

	Import(ctx context.Context, vocab, idioms []EntryInput, at time.Time, dryRun bool) (ImportResult, error)
}

// Notebook applies the capture rules on top of a Repository.
type Notebook struct {
	repo Repository
	now  func() time.Time
}

// New creates a Notebook backed by repo.
func New(repo Repository) *Notebook {
	return &Notebook{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

// ParseEntry splits a capture line on the first '='. Outer whitespace is
// trimmed because it belongs to the "english = meaning" syntax, not the value.
// Case, interior whitespace and all other characters are preserved.
func ParseEntry(line string) (english, meaning string, err error) {
	sep := strings.IndexByte(line, '=')
	if sep < 0 {
		return "", "", ErrMissingEquals
	}
	english = strings.TrimSpace(line[:sep])
	meaning = strings.TrimSpace(line[sep+1:])
	if english == "" {
		return "", "", ErrEmptyEnglish
	}
	if meaning == "" {
		return "", "", ErrEmptyMeaning
	}
	return english, meaning, nil
}

func cleanMeaning(meaning string) (string, error) {
	meaning = strings.TrimSpace(meaning)
	if meaning == "" {
		return "", ErrEmptyMeaning
	}
	return meaning, nil
}

// CaptureVocab adds a word unless its English side already exists exactly.
// The database constraint is the source of truth, so concurrent instances
// cannot create duplicate English anchors.
func (n *Notebook) CaptureVocab(ctx context.Context, line string) (CaptureResult, error) {
	english, meaning, err := ParseEntry(line)
	if err != nil {
		return CaptureResult{}, err
	}
	entry, duplicate, err := n.repo.InsertVocab(ctx, english, meaning, n.now())
	if err != nil {
		return CaptureResult{}, err
	}
	return CaptureResult{Entry: entry, Duplicate: duplicate}, nil
}

// UpdateVocabMeaning changes the meaning of an existing Vocab entry. The
// English anchor is intentionally immutable.
func (n *Notebook) UpdateVocabMeaning(ctx context.Context, id int64, meaning string) (VocabEntry, error) {
	meaning, err := cleanMeaning(meaning)
	if err != nil {
		return VocabEntry{}, err
	}
	return n.repo.UpdateVocabMeaning(ctx, id, meaning, n.now())
}

// CountVocab returns the number of captured Vocab entries.
func (n *Notebook) CountVocab(ctx context.Context) (int, error) {
	return n.repo.CountVocab(ctx)
}

// CaptureIdiom adds an idiom without duplicate checking.
func (n *Notebook) CaptureIdiom(ctx context.Context, line string) (IdiomEntry, error) {
	english, meaning, err := ParseEntry(line)
	if err != nil {
		return IdiomEntry{}, err
	}
	return n.repo.InsertIdiom(ctx, english, meaning, n.now())
}

// ListIdioms returns all idioms, newest first.
func (n *Notebook) ListIdioms(ctx context.Context) ([]IdiomEntry, error) {
	return n.repo.ListIdioms(ctx)
}

// UpdateIdiom replaces both fields of an existing idiom.
func (n *Notebook) UpdateIdiom(ctx context.Context, id int64, line string) (IdiomEntry, error) {
	english, meaning, err := ParseEntry(line)
	if err != nil {
		return IdiomEntry{}, err
	}
	return n.repo.UpdateIdiom(ctx, id, english, meaning)
}

// DeleteIdiom removes an idiom permanently.
func (n *Notebook) DeleteIdiom(ctx context.Context, id int64) error {
	return n.repo.DeleteIdiom(ctx, id)
}

// Import adds a bulk batch of entries. Vocab duplicates are skipped by the
// repository; idioms are always appended. When dryRun is true the repository
// reports what would happen without committing anything.
func (n *Notebook) Import(ctx context.Context, vocab, idioms []EntryInput, dryRun bool) (ImportResult, error) {
	for i, entry := range vocab {
		if err := validateImportEntry(entry); err != nil {
			return ImportResult{}, fmt.Errorf("vocab entry %d: %w", i+1, err)
		}
	}
	for i, entry := range idioms {
		if err := validateImportEntry(entry); err != nil {
			return ImportResult{}, fmt.Errorf("idiom entry %d: %w", i+1, err)
		}
	}
	return n.repo.Import(ctx, vocab, idioms, n.now(), dryRun)
}

func validateImportEntry(entry EntryInput) error {
	if strings.TrimSpace(entry.English) == "" {
		return ErrEmptyEnglish
	}
	if strings.TrimSpace(entry.Meaning) == "" {
		return ErrEmptyMeaning
	}
	return nil
}

// FilterIdioms returns idioms whose English side contains query. Matching is
// case-insensitive and never looks at Meaning. The input order is preserved.
func FilterIdioms(entries []IdiomEntry, query string) []IdiomEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return entries
	}
	out := make([]IdiomEntry, 0, len(entries))
	for _, entry := range entries {
		if strings.Contains(strings.ToLower(entry.English), q) {
			out = append(out, entry)
		}
	}
	return out
}
