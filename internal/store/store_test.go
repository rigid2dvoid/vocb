package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rigid2dvoid/vocb/internal/notebook"
)

func openTestStore(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "data", "vocb.db")
	st, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		if err := st.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return st, path
}

func TestOpenCreatesPrivateData(t *testing.T) {
	_, path := openTestStore(t)
	fileInfo, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat database: %v", err)
	}
	if got := fileInfo.Mode().Perm(); got != 0o600 {
		t.Fatalf("database permissions = %o, want 600", got)
	}
	dirInfo, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatalf("stat data directory: %v", err)
	}
	if got := dirInfo.Mode().Perm(); got&0o077 != 0 {
		t.Fatalf("data directory permissions = %o, want no group/other access", got)
	}
}

func TestOpenTightensExistingDataDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	st, err := Open(filepath.Join(dir, "vocb.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o700 {
		t.Fatalf("data directory permissions = %o, want 700", got)
	}
}

func TestOpenIsIdempotent(t *testing.T) {
	st, path := openTestStore(t)
	ctx := context.Background()
	if _, err := st.InsertIdiom(ctx, "break the ice", "mencairkan suasana", time.Now()); err != nil {
		t.Fatalf("InsertIdiom: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	entries, err := reopened.ListIdioms(ctx)
	if err != nil {
		t.Fatalf("ListIdioms: %v", err)
	}
	if len(entries) != 1 || entries[0].English != "break the ice" {
		t.Fatalf("reopened idioms = %#v", entries)
	}
}

func TestVocabExactUniqueAndMeaningUpdate(t *testing.T) {
	st, _ := openTestStore(t)
	ctx := context.Background()
	created := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	updated := created.Add(2 * time.Minute)

	first, duplicate, err := st.InsertVocab(ctx, "run", "berlari", created)
	if err != nil {
		t.Fatalf("InsertVocab first: %v", err)
	}
	if duplicate {
		t.Fatal("first insert should not be a duplicate")
	}
	if first.ID == 0 || first.CreatedAt != created || first.UpdatedAt != created {
		t.Fatalf("unexpected first entry: %#v", first)
	}

	same, duplicate, err := st.InsertVocab(ctx, "run", "lari", updated)
	if err != nil {
		t.Fatalf("InsertVocab duplicate: %v", err)
	}
	if !duplicate {
		t.Fatal("exact English match should be a duplicate")
	}
	if same.ID != first.ID || same.Meaning != "berlari" {
		t.Fatalf("duplicate should return existing entry, got %#v", same)
	}

	// Case is significant: "Run" is a different anchor.
	capitalized, duplicate, err := st.InsertVocab(ctx, "Run", "berlari", updated)
	if err != nil {
		t.Fatalf("InsertVocab capitalized: %v", err)
	}
	if duplicate || capitalized.ID == first.ID {
		t.Fatalf("capitalized English should be new, got %#v duplicate=%v", capitalized, duplicate)
	}

	changed, err := st.UpdateVocabMeaning(ctx, first.ID, "berlari kencang", updated)
	if err != nil {
		t.Fatalf("UpdateVocabMeaning: %v", err)
	}
	if changed.English != "run" || changed.Meaning != "berlari kencang" {
		t.Fatalf("unexpected updated entry: %#v", changed)
	}
	if !changed.CreatedAt.Equal(created) || !changed.UpdatedAt.Equal(updated) {
		t.Fatalf("timestamps not preserved/updated: created=%v updated=%v", changed.CreatedAt, changed.UpdatedAt)
	}

	if _, err := st.UpdateVocabMeaning(ctx, 999999, "x", updated); !errors.Is(err, notebook.ErrNotFound) {
		t.Fatalf("update missing id error = %v, want ErrNotFound", err)
	}

	count, err := st.CountVocab(ctx)
	if err != nil {
		t.Fatalf("CountVocab: %v", err)
	}
	if count != 2 {
		t.Fatalf("CountVocab = %d, want 2", count)
	}
}

func TestImportSkipsExactVocabDuplicatesAndKeepsAllIdioms(t *testing.T) {
	st, _ := openTestStore(t)
	ctx := context.Background()
	at := time.Date(2026, 12, 27, 9, 0, 0, 0, time.UTC)

	first, err := st.Import(ctx,
		[]notebook.EntryInput{
			{English: "run", Meaning: "berlari"},
			{English: "Run", Meaning: "berlari"},
			{English: "run", Meaning: "lari"},
		},
		[]notebook.EntryInput{
			{English: "break the ice", Meaning: "mencairkan suasana"},
			{English: "break the ice", Meaning: "membuka pembicaraan"},
		},
		at, false,
	)
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if first.VocabAdded != 2 || first.VocabSkipped != 1 || first.IdiomsAdded != 2 {
		t.Fatalf("first import result = %#v", first)
	}

	// Importing the same document again skips every exact Vocab match but
	// appends the idioms again.
	second, err := st.Import(ctx,
		[]notebook.EntryInput{
			{English: "run", Meaning: "diabaikan"},
			{English: "Run", Meaning: "diabaikan"},
		},
		[]notebook.EntryInput{
			{English: "break the ice", Meaning: "membuka pembicaraan"},
		},
		at.Add(time.Minute), false,
	)
	if err != nil {
		t.Fatalf("second Import: %v", err)
	}
	if second.VocabAdded != 0 || second.VocabSkipped != 2 || second.IdiomsAdded != 1 {
		t.Fatalf("second import result = %#v", second)
	}

	count, err := st.CountVocab(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("vocab count = %d, want 2", count)
	}
	// Existing meaning must not be overwritten by an import.
	existing, duplicate, err := st.InsertVocab(ctx, "run", "probe", at)
	if err != nil {
		t.Fatal(err)
	}
	if !duplicate || existing.Meaning != "berlari" {
		t.Fatalf("run meaning = %q duplicate=%v, want berlari/true", existing.Meaning, duplicate)
	}

	idioms, err := st.ListIdioms(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(idioms) != 3 {
		t.Fatalf("idiom count = %d, want 3", len(idioms))
	}
}

func TestImportDryRunRollsBack(t *testing.T) {
	st, _ := openTestStore(t)
	ctx := context.Background()
	at := time.Date(2026, 12, 27, 9, 0, 0, 0, time.UTC)

	vocab := []notebook.EntryInput{{English: "run", Meaning: "berlari"}}
	idioms := []notebook.EntryInput{{English: "break the ice", Meaning: "mencairkan suasana"}}

	preview, err := st.Import(ctx, vocab, idioms, at, true)
	if err != nil {
		t.Fatalf("dry-run Import: %v", err)
	}
	if preview.VocabAdded != 1 || preview.VocabSkipped != 0 || preview.IdiomsAdded != 1 {
		t.Fatalf("preview result = %#v", preview)
	}
	count, err := st.CountVocab(ctx)
	if err != nil {
		t.Fatal(err)
	}
	listed, err := st.ListIdioms(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 || len(listed) != 0 {
		t.Fatalf("dry-run wrote data: vocab=%d idioms=%d", count, len(listed))
	}

	applied, err := st.Import(ctx, vocab, idioms, at, false)
	if err != nil {
		t.Fatalf("real Import: %v", err)
	}
	if applied != preview {
		t.Fatalf("applied result = %#v, want %#v", applied, preview)
	}
	count, err = st.CountVocab(ctx)
	if err != nil {
		t.Fatal(err)
	}
	listed, err = st.ListIdioms(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 || len(listed) != 1 {
		t.Fatalf("after import: vocab=%d idioms=%d, want 1 and 1", count, len(listed))
	}
}

func TestImportIsAtomic(t *testing.T) {
	st, _ := openTestStore(t)
	ctx := context.Background()

	// The second row violates the non-empty English constraint. The first row
	// must be rolled back with it.
	_, err := st.Import(ctx,
		[]notebook.EntryInput{
			{English: "valid", Meaning: "valid"},
			{English: "", Meaning: "invalid"},
		},
		[]notebook.EntryInput{
			{English: "break the ice", Meaning: "mencairkan suasana"},
		},
		time.Now(), false,
	)
	if err == nil {
		t.Fatal("expected constraint error")
	}
	count, err := st.CountVocab(ctx)
	if err != nil {
		t.Fatal(err)
	}
	listed, err := st.ListIdioms(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 || len(listed) != 0 {
		t.Fatalf("failed import left data behind: vocab=%d idioms=%d", count, len(listed))
	}
}

func TestIdiomsAllowDuplicatesAndSupportManagement(t *testing.T) {
	st, _ := openTestStore(t)
	ctx := context.Background()
	t1 := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Minute)

	first, err := st.InsertIdiom(ctx, "break the ice", "mencairkan suasana", t1)
	if err != nil {
		t.Fatalf("InsertIdiom first: %v", err)
	}
	second, err := st.InsertIdiom(ctx, "break the ice", "membuka pembicaraan", t2)
	if err != nil {
		t.Fatalf("InsertIdiom duplicate wording: %v", err)
	}
	if first.ID == second.ID {
		t.Fatal("idioms with the same English should be separate entries")
	}

	entries, err := st.ListIdioms(ctx)
	if err != nil {
		t.Fatalf("ListIdioms: %v", err)
	}
	if len(entries) != 2 || entries[0].ID != second.ID || entries[1].ID != first.ID {
		t.Fatalf("ListIdioms should be newest first, got %#v", entries)
	}
	if !entries[1].CreatedAt.Equal(t1) {
		t.Fatalf("created_at = %v, want %v", entries[1].CreatedAt, t1)
	}

	changed, err := st.UpdateIdiom(ctx, first.ID, "break the ice", "mencairkan kebekuan")
	if err != nil {
		t.Fatalf("UpdateIdiom: %v", err)
	}
	if changed.Meaning != "mencairkan kebekuan" || !changed.CreatedAt.Equal(t1) {
		t.Fatalf("unexpected updated idiom: %#v", changed)
	}

	if _, err := st.UpdateIdiom(ctx, 999999, "x", "y"); !errors.Is(err, notebook.ErrNotFound) {
		t.Fatalf("update missing idiom error = %v, want ErrNotFound", err)
	}

	if err := st.DeleteIdiom(ctx, second.ID); err != nil {
		t.Fatalf("DeleteIdiom: %v", err)
	}
	if err := st.DeleteIdiom(ctx, second.ID); !errors.Is(err, notebook.ErrNotFound) {
		t.Fatalf("second delete error = %v, want ErrNotFound", err)
	}
	entries, err = st.ListIdioms(ctx)
	if err != nil {
		t.Fatalf("ListIdioms after delete: %v", err)
	}
	if len(entries) != 1 || entries[0].ID != first.ID {
		t.Fatalf("remaining idioms = %#v", entries)
	}
}
