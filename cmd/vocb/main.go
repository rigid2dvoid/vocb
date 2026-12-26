// Command vocb runs the Vocabulary & Idiom Capture Buffer TUI and its import
// helper.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"

	tea "charm.land/bubbletea/v2"

	"github.com/rigid2dvoid/vocb/internal/config"
	"github.com/rigid2dvoid/vocb/internal/importer"
	"github.com/rigid2dvoid/vocb/internal/keymap"
	"github.com/rigid2dvoid/vocb/internal/notebook"
	"github.com/rigid2dvoid/vocb/internal/store"
	"github.com/rigid2dvoid/vocb/internal/tui"
)

// version is overridden in release builds with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "import" {
		return runImport(args[1:], stdin, stdout, stderr)
	}

	flags := flag.NewFlagSet("vocb", flag.ContinueOnError)
	flags.SetOutput(stderr)
	showVersion := flags.Bool("version", false, "print version and exit")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage:")
		fmt.Fprintln(stderr, "  vocb                                Open the TUI")
		fmt.Fprintln(stderr, "  vocb import [--dry-run] <file|->    Preview or import capsule output")
		fmt.Fprintln(stderr, "  vocb --version                      Print version")
		fmt.Fprintln(stderr, "")
		fmt.Fprintln(stderr, "A keyboard-first TUI notebook for capturing English vocabulary and idioms.")
		fmt.Fprintln(stderr, "")
		fmt.Fprintln(stderr, "Flags:")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "vocb: unexpected argument %q\n", flags.Arg(0))
		flags.Usage()
		return 2
	}
	if *showVersion {
		fmt.Fprintf(stdout, "vocb %s\n", versionString())
		return 0
	}

	paths, err := config.ResolvePaths()
	if err != nil {
		fmt.Fprintf(stderr, "vocb: %v\n", err)
		return 1
	}

	loaded := config.Load(paths.ConfigFile)
	warnings := append([]string(nil), loaded.Warnings...)
	keys, keyErrs := keymap.Apply(loaded.Overrides)
	for _, keyErr := range keyErrs {
		warnings = append(warnings, keyErr.Error())
	}

	st, err := store.Open(paths.DBFile)
	if err != nil {
		fmt.Fprintf(stderr, "vocb: open data: %v\n", err)
		return 1
	}
	defer func() {
		if err := st.Close(); err != nil {
			fmt.Fprintf(stderr, "vocb: close data: %v\n", err)
		}
	}()

	nb := notebook.New(st)
	model, err := tui.New(context.Background(), nb, keys, warnings)
	if err != nil {
		fmt.Fprintf(stderr, "vocb: load notebook: %v\n", err)
		return 1
	}

	program := tea.NewProgram(model)
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(stderr, "vocb: %v\n", err)
		return 1
	}
	return 0
}

func runImport(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("vocb import", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dryRun := flags.Bool("dry-run", false, "show what would be added without writing entries")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: vocb import [--dry-run] <file|->")
		fmt.Fprintln(stderr, "")
		fmt.Fprintln(stderr, "Import the plain-text output of the capsules prompt.")
		fmt.Fprintln(stderr, "Only [vocab] and [idiom] sections are accepted. Use - for standard input.")
		fmt.Fprintln(stderr, "")
		fmt.Fprintln(stderr, "Flags:")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		fmt.Fprintln(stderr, "vocb import: exactly one input file is required (use - for standard input)")
		flags.Usage()
		return 2
	}

	source := flags.Arg(0)
	reader := stdin
	if source != "-" {
		file, err := os.Open(source)
		if err != nil {
			fmt.Fprintf(stderr, "vocb import: open input: %v\n", err)
			return 1
		}
		defer file.Close()
		reader = file
	}

	doc, parseErrs := importer.Parse(reader)
	if len(parseErrs) > 0 {
		fmt.Fprintf(stderr, "vocb import: input cannot be imported:\n")
		for _, parseErr := range parseErrs {
			fmt.Fprintf(stderr, "  %v\n", parseErr)
		}
		fmt.Fprintln(stderr, "Nothing was imported.")
		return 1
	}
	if len(doc.Vocab) == 0 && len(doc.Idioms) == 0 {
		fmt.Fprintln(stdout, "Nothing to import: no entries found.")
		return 0
	}

	paths, err := config.ResolvePaths()
	if err != nil {
		fmt.Fprintf(stderr, "vocb import: %v\n", err)
		return 1
	}
	st, err := store.Open(paths.DBFile)
	if err != nil {
		fmt.Fprintf(stderr, "vocb import: open data: %v\n", err)
		return 1
	}
	defer func() {
		if err := st.Close(); err != nil {
			fmt.Fprintf(stderr, "vocb import: close data: %v\n", err)
		}
	}()

	result, err := notebook.New(st).Import(context.Background(), doc.Vocab, doc.Idioms, *dryRun)
	if err != nil {
		fmt.Fprintf(stderr, "vocb import: %v\n", err)
		return 1
	}
	printImportSummary(stdout, result, *dryRun)
	return 0
}

func printImportSummary(w io.Writer, result notebook.ImportResult, dryRun bool) {
	if dryRun {
		fmt.Fprintln(w, "Import preview (no entries written)")
	} else {
		fmt.Fprintln(w, "Import complete")
	}
	fmt.Fprintf(w, "  vocab: %d added, %d skipped (exact English already existed)\n",
		result.VocabAdded, result.VocabSkipped)
	fmt.Fprintf(w, "  idiom: %d added\n", result.IdiomsAdded)

	total := result.VocabAdded + result.IdiomsAdded
	suffix := "added"
	if dryRun {
		suffix = "would be added"
	}
	fmt.Fprintf(w, "  total: %d %s %s\n", total, pluralWord(total, "entry", "entries"), suffix)
}

func pluralWord(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

func versionString() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return v
		}
	}
	return version
}
