package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
)

type libEntry struct {
	Name     string `json:"name"`
	Resolved string `json:"resolved,omitempty"`
	Missing  bool   `json:"missing"`
}

type binaryReport struct {
	Binary    string     `json:"binary"`
	Libraries []libEntry `json:"libraries"`
}

type report struct {
	Root     string         `json:"root"`
	Binaries []binaryReport `json:"binaries"`
	Missing  int            `json:"missing"`
}

func buildReport(root string, binaries []Binary, res *resolver, ignored map[string]bool, missingOnly bool) report {
	rep := report{Root: root, Binaries: make([]binaryReport, 0, len(binaries))}
	for _, bin := range binaries {
		entry := binaryReport{Binary: bin.Path, Libraries: []libEntry{}}
		for _, name := range bin.Needed {
			if ignored[name] {
				continue
			}
			resolved, ok := res.lookup(name)
			lib := libEntry{Name: name, Resolved: resolved, Missing: !ok}
			if lib.Missing {
				rep.Missing++
			} else if missingOnly {
				continue
			}
			entry.Libraries = append(entry.Libraries, lib)
		}
		if missingOnly && len(entry.Libraries) == 0 {
			continue
		}
		rep.Binaries = append(rep.Binaries, entry)
	}
	sort.Slice(rep.Binaries, func(i, j int) bool { return rep.Binaries[i].Binary < rep.Binaries[j].Binary })
	return rep
}

func writeText(w io.Writer, rep report) error {
	for _, bin := range rep.Binaries {
		fmt.Fprintf(w, "%s\n", bin.Binary)
		for _, lib := range bin.Libraries {
			if lib.Missing {
				fmt.Fprintf(w, "  missing  %s\n", lib.Name)
				continue
			}
			fmt.Fprintf(w, "  ok       %s -> %s\n", lib.Name, lib.Resolved)
		}
	}
	fmt.Fprintf(w, "%d binaries reported, %d unresolved libraries\n", len(rep.Binaries), rep.Missing)
	return nil
}

func writeJSON(w io.Writer, rep report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}
