// Package store persists vocb entries in a local SQLite database.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite" // pure-Go SQLite driver

	"github.com/rigid2dvoid/vocb/internal/notebook"
)

const schemaVersion = 1

const migrationV1 = `
CREATE TABLE vocab_entries (
	id         INTEGER PRIMARY KEY,
	english    TEXT NOT NULL COLLATE BINARY UNIQUE CHECK (english <> ''),
	meaning    TEXT NOT NULL CHECK (meaning <> ''),
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE idiom_entries (
	id         INTEGER PRIMARY KEY,
	english    TEXT NOT NULL CHECK (english <> ''),
	meaning    TEXT NOT NULL CHECK (meaning <> ''),
	created_at TEXT NOT NULL
);
`

// Store is a SQLite-backed notebook.Repository.
type Store struct {
	db *sql.DB
}

var _ notebook.Repository = (*Store)(nil)

// Open creates the database file if needed and applies migrations. The parent
// directory is created with private permissions.
func Open(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("database path is empty")
	}
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, fmt.Errorf("create data directory: %w", err)
		}
		if err := os.Chmod(dir, 0o700); err != nil {
			return nil, fmt.Errorf("secure data directory: %w", err)
		}
	}

	u := url.URL{Scheme: "file", Path: filepath.ToSlash(path)}
	q := u.Query()
	q.Add("_pragma", "busy_timeout(5000)")
	u.RawQuery = q.Encode()

	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// A single connection keeps PRAGMA state predictable and serializes writes
	// inside one process. SQLite's busy timeout handles other processes.
	db.SetMaxOpenConns(1)

	ctx := context.Background()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("secure database file: %w", err)
	}
	if err := migrate(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func migrate(ctx context.Context, db *sql.DB) error {
	var version int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if version > schemaVersion {
		return fmt.Errorf("database schema version %d is newer than supported version %d", version, schemaVersion)
	}
	if version == schemaVersion {
		return nil
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if version < 1 {
		if _, err := tx.ExecContext(ctx, migrationV1); err != nil {
			return fmt.Errorf("apply schema version 1: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", schemaVersion)); err != nil {
		return fmt.Errorf("store schema version: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration: %w", err)
	}
	return nil
}

// Close releases the database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func parseTime(value string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse stored timestamp %q: %w", value, err)
	}
	return t.UTC(), nil
}

// InsertVocab inserts a new entry or returns the existing entry when the exact
// English value is already present. The unique BINARY index decides conflicts.
func (s *Store) InsertVocab(ctx context.Context, english, meaning string, at time.Time) (notebook.VocabEntry, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return notebook.VocabEntry{}, false, fmt.Errorf("begin vocab insert: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stamp := formatTime(at)
	res, err := tx.ExecContext(ctx,
		`INSERT INTO vocab_entries (english, meaning, created_at, updated_at)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(english) DO NOTHING`,
		english, meaning, stamp, stamp,
	)
	if err != nil {
		return notebook.VocabEntry{}, false, fmt.Errorf("insert vocab: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return notebook.VocabEntry{}, false, fmt.Errorf("inspect vocab insert: %w", err)
	}

	if affected == 0 {
		entry, err := scanVocab(tx.QueryRowContext(ctx,
			`SELECT id, english, meaning, created_at, updated_at
			 FROM vocab_entries WHERE english = ?`,
			english,
		))
		if err != nil {
			return notebook.VocabEntry{}, false, fmt.Errorf("read duplicate vocab: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return notebook.VocabEntry{}, false, fmt.Errorf("commit vocab lookup: %w", err)
		}
		return entry, true, nil
	}

	id, err := res.LastInsertId()
	if err != nil {
		return notebook.VocabEntry{}, false, fmt.Errorf("read vocab id: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return notebook.VocabEntry{}, false, fmt.Errorf("commit vocab insert: %w", err)
	}
	return notebook.VocabEntry{
		ID:        id,
		English:   english,
		Meaning:   meaning,
		CreatedAt: at.UTC(),
		UpdatedAt: at.UTC(),
	}, false, nil
}

// UpdateVocabMeaning updates the meaning and updated_at timestamp.
func (s *Store) UpdateVocabMeaning(ctx context.Context, id int64, meaning string, at time.Time) (notebook.VocabEntry, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return notebook.VocabEntry{}, fmt.Errorf("begin vocab update: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx,
		`UPDATE vocab_entries SET meaning = ?, updated_at = ? WHERE id = ?`,
		meaning, formatTime(at), id,
	)
	if err != nil {
		return notebook.VocabEntry{}, fmt.Errorf("update vocab: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return notebook.VocabEntry{}, fmt.Errorf("inspect vocab update: %w", err)
	}
	if affected == 0 {
		return notebook.VocabEntry{}, notebook.ErrNotFound
	}

	entry, err := scanVocab(tx.QueryRowContext(ctx,
		`SELECT id, english, meaning, created_at, updated_at FROM vocab_entries WHERE id = ?`, id,
	))
	if err != nil {
		return notebook.VocabEntry{}, fmt.Errorf("read updated vocab: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return notebook.VocabEntry{}, fmt.Errorf("commit vocab update: %w", err)
	}
	return entry, nil
}

// CountVocab returns the number of rows in vocab_entries.
func (s *Store) CountVocab(ctx context.Context) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM vocab_entries`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count vocab: %w", err)
	}
	return count, nil
}

// InsertIdiom inserts a new idiom. Idioms are never deduplicated.
func (s *Store) InsertIdiom(ctx context.Context, english, meaning string, at time.Time) (notebook.IdiomEntry, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO idiom_entries (english, meaning, created_at) VALUES (?, ?, ?)`,
		english, meaning, formatTime(at),
	)
	if err != nil {
		return notebook.IdiomEntry{}, fmt.Errorf("insert idiom: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return notebook.IdiomEntry{}, fmt.Errorf("read idiom id: %w", err)
	}
	return notebook.IdiomEntry{
		ID:        id,
		English:   english,
		Meaning:   meaning,
		CreatedAt: at.UTC(),
	}, nil
}

// ListIdioms returns all idioms ordered newest first.
func (s *Store) ListIdioms(ctx context.Context) ([]notebook.IdiomEntry, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, english, meaning, created_at FROM idiom_entries ORDER BY id DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list idioms: %w", err)
	}
	defer rows.Close()

	var entries []notebook.IdiomEntry
	for rows.Next() {
		var (
			entry     notebook.IdiomEntry
			createdAt string
		)
		if err := rows.Scan(&entry.ID, &entry.English, &entry.Meaning, &createdAt); err != nil {
			return nil, fmt.Errorf("scan idiom: %w", err)
		}
		entry.CreatedAt, err = parseTime(createdAt)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate idioms: %w", err)
	}
	return entries, nil
}

// UpdateIdiom replaces the English and meaning fields of an idiom.
func (s *Store) UpdateIdiom(ctx context.Context, id int64, english, meaning string) (notebook.IdiomEntry, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return notebook.IdiomEntry{}, fmt.Errorf("begin idiom update: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx,
		`UPDATE idiom_entries SET english = ?, meaning = ? WHERE id = ?`,
		english, meaning, id,
	)
	if err != nil {
		return notebook.IdiomEntry{}, fmt.Errorf("update idiom: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return notebook.IdiomEntry{}, fmt.Errorf("inspect idiom update: %w", err)
	}
	if affected == 0 {
		return notebook.IdiomEntry{}, notebook.ErrNotFound
	}

	var (
		entry     notebook.IdiomEntry
		createdAt string
	)
	err = tx.QueryRowContext(ctx,
		`SELECT id, english, meaning, created_at FROM idiom_entries WHERE id = ?`, id,
	).Scan(&entry.ID, &entry.English, &entry.Meaning, &createdAt)
	if err != nil {
		return notebook.IdiomEntry{}, fmt.Errorf("read updated idiom: %w", err)
	}
	entry.CreatedAt, err = parseTime(createdAt)
	if err != nil {
		return notebook.IdiomEntry{}, err
	}
	if err := tx.Commit(); err != nil {
		return notebook.IdiomEntry{}, fmt.Errorf("commit idiom update: %w", err)
	}
	return entry, nil
}

// DeleteIdiom removes an idiom permanently.
func (s *Store) DeleteIdiom(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM idiom_entries WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete idiom: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect idiom delete: %w", err)
	}
	if affected == 0 {
		return notebook.ErrNotFound
	}
	return nil
}

// Import adds vocab and idiom entries in a single transaction. Exact Vocab
// duplicates are skipped; idioms are always inserted. A dry run performs the
// same inserts and rolls the transaction back, giving an accurate preview
// without changing stored data.
func (s *Store) Import(ctx context.Context, vocab, idioms []notebook.EntryInput, at time.Time, dryRun bool) (notebook.ImportResult, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return notebook.ImportResult{}, fmt.Errorf("begin import: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stamp := formatTime(at)
	var result notebook.ImportResult

	for _, entry := range vocab {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO vocab_entries (english, meaning, created_at, updated_at)
			 VALUES (?, ?, ?, ?)
			 ON CONFLICT(english) DO NOTHING`,
			entry.English, entry.Meaning, stamp, stamp,
		)
		if err != nil {
			return notebook.ImportResult{}, fmt.Errorf("import vocab %q: %w", entry.English, err)
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return notebook.ImportResult{}, fmt.Errorf("inspect vocab import: %w", err)
		}
		if affected == 0 {
			result.VocabSkipped++
		} else {
			result.VocabAdded++
		}
	}

	for _, entry := range idioms {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO idiom_entries (english, meaning, created_at) VALUES (?, ?, ?)`,
			entry.English, entry.Meaning, stamp,
		); err != nil {
			return notebook.ImportResult{}, fmt.Errorf("import idiom %q: %w", entry.English, err)
		}
		result.IdiomsAdded++
	}

	if dryRun {
		// The deferred rollback discards every insert.
		return result, nil
	}
	if err := tx.Commit(); err != nil {
		return notebook.ImportResult{}, fmt.Errorf("commit import: %w", err)
	}
	return result, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanVocab(row rowScanner) (notebook.VocabEntry, error) {
	var (
		entry                notebook.VocabEntry
		createdAt, updatedAt string
	)
	if err := row.Scan(&entry.ID, &entry.English, &entry.Meaning, &createdAt, &updatedAt); err != nil {
		return notebook.VocabEntry{}, err
	}
	var err error
	entry.CreatedAt, err = parseTime(createdAt)
	if err != nil {
		return notebook.VocabEntry{}, err
	}
	entry.UpdatedAt, err = parseTime(updatedAt)
	if err != nil {
		return notebook.VocabEntry{}, err
	}
	return entry, nil
}
