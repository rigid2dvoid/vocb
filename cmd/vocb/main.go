// Command vocb runs the Vocabulary & Idiom Capture Buffer TUI.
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
	"github.com/rigid2dvoid/vocb/internal/keymap"
	"github.com/rigid2dvoid/vocb/internal/notebook"
	"github.com/rigid2dvoid/vocb/internal/store"
	"github.com/rigid2dvoid/vocb/internal/tui"
)

// version is overridden in release builds with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("vocb", flag.ContinueOnError)
	flags.SetOutput(stderr)
	showVersion := flags.Bool("version", false, "print version and exit")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: vocb [--version]")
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
