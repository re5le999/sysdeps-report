package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type options struct {
	root        string
	missingOnly bool
	jsonOut     bool
	rulesURL    string
	libPaths    string
	verbose     bool
}

func parseOptions(args []string) (options, error) {
	var opts options
	fs := flag.NewFlagSet("sysdeps", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&opts.root, "root", ".", "directory tree to walk")
	fs.BoolVar(&opts.missingOnly, "missing-only", false, "report only libraries that do not resolve")
	fs.BoolVar(&opts.jsonOut, "json", false, "emit JSON instead of text")
	fs.StringVar(&opts.rulesURL, "rules-url", "", "HTTP endpoint serving ignore rules")
	fs.StringVar(&opts.libPaths, "lib-path", "", "extra library directories, colon separated")
	fs.BoolVar(&opts.verbose, "v", false, "log skipped files to stderr")
	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	if fs.NArg() > 1 {
		return opts, fmt.Errorf("expected at most one path, got %d", fs.NArg())
	}
	if fs.NArg() == 1 {
		opts.root = fs.Arg(0)
	}
	return opts, nil
}

func splitPaths(value string) []string {
	var out []string
	for _, part := range strings.Split(value, ":") {
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseOptions(args)
	if err != nil {
		fmt.Fprintf(stderr, "sysdeps: %v\n", err)
		return 2
	}
	logf := func(format string, a ...any) {
		if opts.verbose {
			fmt.Fprintf(stderr, format+"\n", a...)
		}
	}
	ignored := make(map[string]bool)
	if opts.rulesURL != "" {
		set, err := fetchRules(nil, opts.rulesURL)
		if err != nil {
			fmt.Fprintf(stderr, "sysdeps: rules: %v\n", err)
			return 2
		}
		for _, name := range set.Ignore {
			ignored[name] = true
		}
	}
	binaries, err := scanTree(opts.root, logf)
	if err != nil {
		fmt.Fprintf(stderr, "sysdeps: scan: %v\n", err)
		return 2
	}
	rep := buildReport(opts.root, binaries, newResolver(splitPaths(opts.libPaths)), ignored, opts.missingOnly)
	if opts.jsonOut {
		err = writeJSON(stdout, rep)
	} else {
		err = writeText(stdout, rep)
	}
	if err != nil {
		fmt.Fprintf(stderr, "sysdeps: write: %v\n", err)
		return 2
	}
	if rep.Missing > 0 {
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
