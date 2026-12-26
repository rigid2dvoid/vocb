package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rigid2dvoid/vocb/internal/notebook"
	"github.com/rigid2dvoid/vocb/internal/store"
)

func TestRunVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--version"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
	}
	if got := stdout.String(); !strings.HasPrefix(got, "vocb ") || !strings.HasSuffix(got, "\n") {
		t.Fatalf("version output = %q", got)
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
}

func TestRunHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--help"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	help := stderr.String()
	if !strings.Contains(help, "Usage:") || !strings.Contains(help, "vocb import") || !strings.Contains(help, "-version") {
		t.Fatalf("help output = %q", help)
	}
}

func TestRunRejectsUnexpectedArgument(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"extra"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "unexpected argument") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestVersionStringPrefersInjectedVersion(t *testing.T) {
	original := version
	version = "1.2.3"
	t.Cleanup(func() { version = original })
	if got := versionString(); got != "1.2.3" {
		t.Fatalf("versionString = %q, want 1.2.3", got)
	}
}

func TestImportHelpAndUsageErrors(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"import", "--help"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("import --help exit code = %d, want 0", code)
	}
	if !strings.Contains(stderr.String(), "vocb import [--dry-run] <file|->") {
		t.Fatalf("import help = %q", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"import"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Fatalf("import without input exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "exactly one input file is required") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestImportPreviewAndApply(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))

	// Seed one existing Vocab entry to check that import never overwrites it.
	dbPath := filepath.Join(home, "data", "vocb", "vocb.db")
	seed, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open seed store: %v", err)
	}
	seedNB := notebook.New(seed)
	if _, err := seedNB.CaptureVocab(context.Background(), "run = lari"); err != nil {
		t.Fatalf("seed vocab: %v", err)
	}
	if err := seed.Close(); err != nil {
		t.Fatalf("close seed store: %v", err)
	}

	inputPath := filepath.Join(t.TempDir(), "import.txt")
	input := `
[vocab]
run = lari baru
Run = berlari

[idiom]
break the ice = mencairkan suasana
break the ice = membuka pembicaraan
`
	if err := os.WriteFile(inputPath, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"import", "--dry-run", inputPath}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("dry-run exit code = %d, want 0 (stderr: %s)", code, stderr.String())
	}
	preview := stdout.String()
	for _, want := range []string{
		"Import preview (no entries written)",
		"vocab: 1 added, 1 skipped",
		"idiom: 2 added",
		"total: 3 entries would be added",
	} {
		if !strings.Contains(preview, want) {
			t.Fatalf("preview missing %q:\n%s", want, preview)
		}
	}

	// Dry run must not change the database.
	check, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open store after dry-run: %v", err)
	}
	checkNB := notebook.New(check)
	count, err := checkNB.CountVocab(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	idioms, err := checkNB.ListIdioms(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 || len(idioms) != 0 {
		t.Fatalf("dry-run wrote data: vocab=%d idioms=%d", count, len(idioms))
	}
	if err := check.Close(); err != nil {
		t.Fatal(err)
	}

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"import", inputPath}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("import exit code = %d, want 0 (stderr: %s)", code, stderr.String())
	}
	apply := stdout.String()
	for _, want := range []string{
		"Import complete",
		"vocab: 1 added, 1 skipped",
		"idiom: 2 added",
		"total: 3 entries added",
	} {
		if !strings.Contains(apply, want) {
			t.Fatalf("summary missing %q:\n%s", want, apply)
		}
	}

	check, err = store.Open(dbPath)
	if err != nil {
		t.Fatalf("open store after import: %v", err)
	}
	defer check.Close()
	checkNB = notebook.New(check)
	count, err = checkNB.CountVocab(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	idioms, err = checkNB.ListIdioms(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 || len(idioms) != 2 {
		t.Fatalf("after import: vocab=%d idioms=%d, want 2 and 2", count, len(idioms))
	}
	// The existing "run" meaning must be untouched.
	dup, err := checkNB.CaptureVocab(context.Background(), "run = probe")
	if err != nil {
		t.Fatal(err)
	}
	if !dup.Duplicate || dup.Entry.Meaning != "lari" {
		t.Fatalf("existing vocab was overwritten: %#v", dup.Entry)
	}
}

func TestImportRejectsMalformedFileWithoutWriting(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))

	inputPath := filepath.Join(t.TempDir(), "bad.txt")
	input := `[vocab]
good = bagus

[needs-review]
not allowed
`
	if err := os.WriteFile(inputPath, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"import", inputPath}, strings.NewReader(""), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "line 5") || !strings.Contains(stderr.String(), "unknown section") {
		t.Fatalf("stderr = %q", stderr.String())
	}
	if !strings.Contains(stderr.String(), "Nothing was imported") {
		t.Fatalf("stderr = %q", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(home, "data", "vocb", "vocb.db")); !os.IsNotExist(err) {
		t.Fatalf("database should not be created for an invalid import (err=%v)", err)
	}
}

func TestImportReadsStdin(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))

	input := "[idiom]\nonce in a blue moon = jarang sekali\n"
	var stdout, stderr bytes.Buffer
	code := run([]string{"import", "-"}, strings.NewReader(input), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "idiom: 1 added") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestImportEmptyDocument(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"import", "-"}, strings.NewReader("[vocab]\n\n[idiom]\n"), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Nothing to import") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}
