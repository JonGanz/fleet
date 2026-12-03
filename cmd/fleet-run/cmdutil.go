package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/JonGanz/fleet/internal/cli"
	"github.com/JonGanz/fleet/internal/xdg"
)

// newFlagSet builds a quiet per-subcommand FlagSet: flag's own error/usage
// printing is suppressed (parseFlags reports errors, run() prints them once).
func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

// parseFlags parses args against fs allowing flags both before and after
// positional arguments (Go's flag package stops at the first positional), and
// returns the positionals. A literal "--" ends flag parsing; everything after
// it is positional. On -h/--help it prints usage (header plus flag defaults)
// to stdout -- help that was asked for is the command's output -- and
// returns flag.ErrHelp.
func parseFlags(fs *flag.FlagSet, usage string, args []string) ([]string, error) {
	var positional []string
	for {
		err := fs.Parse(args)
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stdout, usage)
			fs.SetOutput(os.Stdout)
			fs.PrintDefaults()
			fs.SetOutput(io.Discard)
			return nil, flag.ErrHelp
		}
		if err != nil {
			return nil, cli.Usagef("%v (see 'fleet-run %s --help')", err, fs.Name())
		}
		rest := fs.Args()
		consumed := len(args) - len(rest)
		if consumed > 0 && args[consumed-1] == "--" {
			return append(positional, rest...), nil
		}
		if len(rest) == 0 {
			return positional, nil
		}
		positional = append(positional, rest[0])
		args = rest[1:]
	}
}

// resolvePane finds the pane of a "repo:run-name" target in the fleet
// session, for commands that act on one running window (logs, send). A
// malformed label is a usage error; a target with no window is a plain error.
func resolvePane(label string) (PaneInfo, error) {
	repo, runName, ok := parsePairLabel(label)
	if !ok {
		return PaneInfo{}, cli.Usagef("invalid repo:run-name argument %q (expected the form \"repo:run-name\")", label)
	}
	rf, err := xdg.ReposFile()
	if err != nil {
		return PaneInfo{}, err
	}
	cfg, err := loadReposConfig(rf)
	if err != nil {
		return PaneInfo{}, err
	}
	session, err := requireSession(cfg)
	if err != nil {
		return PaneInfo{}, err
	}
	window := windowName(repo, runName)
	panes, err := listPanes(session)
	if err != nil {
		return PaneInfo{}, err
	}
	pane, ok := findPane(panes, window)
	if !ok {
		return PaneInfo{}, fmt.Errorf("%s is not running (no window %q in session %q; see `fleet-run status`)", label, window, session)
	}
	return pane, nil
}
