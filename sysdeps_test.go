package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseOptionsDefaults(t *testing.T) {
	opts, err := parseOptions(nil)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if opts.root != "." {
		t.Fatalf("root = %q", opts.root)
	}
	if opts.missingOnly {
		t.Fatal("missing-only should default to false")
	}
}

func TestParseOptionsPositional(t *testing.T) {
	opts, err := parseOptions([]string{"--missing-only", "build/bin"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if opts.root != "build/bin" || !opts.missingOnly {
		t.Fatalf("unexpected options: %+v", opts)
	}
	if _, err := parseOptions([]string{"a", "b"}); err == nil {
		t.Fatal("expected an error for two positional paths")
	}
}

func TestResolverFindsExtraDir(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "libdemo.so.1")
	if err := os.WriteFile(lib, []byte("stub"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	res := newResolver([]string{dir})
	got, ok := res.lookup("libdemo.so.1")
	if !ok || got != lib {
		t.Fatalf("lookup = %q, %v", got, ok)
	}
	if _, ok := res.lookup("libabsent.so.9"); ok {
		t.Fatal("absent library resolved")
	}
}

func TestBuildReportFiltersAndIgnores(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "libpresent.so"), []byte("stub"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	res := newResolver([]string{dir})
	bins := []Binary{{Path: "bin/a", Needed: []string{"libpresent.so", "libabsent.so"}}}

	full := buildReport("bin", bins, res, map[string]bool{}, false)
	if full.Missing != 1 || len(full.Binaries[0].Libraries) != 2 {
		t.Fatalf("unexpected full report: %+v", full)
	}

	short := buildReport("bin", bins, res, map[string]bool{}, true)
	if len(short.Binaries[0].Libraries) != 1 || !short.Binaries[0].Libraries[0].Missing {
		t.Fatalf("unexpected filtered report: %+v", short)
	}

	quiet := buildReport("bin", bins, res, map[string]bool{"libabsent.so": true}, false)
	if quiet.Missing != 0 {
		t.Fatalf("ignore list not applied: %+v", quiet)
	}
}

func TestFetchRules(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ignore":["libc.so.6"]}`))
	}))
	defer srv.Close()

	set, err := fetchRules(srv.Client(), srv.URL)
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if len(set.Ignore) != 1 || set.Ignore[0] != "libc.so.6" {
		t.Fatalf("unexpected rules: %+v", set)
	}
}

func TestFetchRulesRejectsServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusInternalServerError)
	}))
	defer srv.Close()

	if _, err := fetchRules(srv.Client(), srv.URL); err == nil {
		t.Fatal("expected an error for a 500 response")
	}
}

func TestScanTreeSkipsPlainFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("plain"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	bins, err := scanTree(dir, nil)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(bins) != 0 {
		t.Fatalf("expected no binaries, got %d", len(bins))
	}
}

func TestWriteJSONShape(t *testing.T) {
	rep := report{Root: "bin", Missing: 1, Binaries: []binaryReport{{
		Binary:    "bin/a",
		Libraries: []libEntry{{Name: "libgone.so", Missing: true}},
	}}}
	var buf bytes.Buffer
	if err := writeJSON(&buf, rep); err != nil {
		t.Fatalf("write: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !strings.Contains(buf.String(), `"missing": 1`) {
		t.Fatalf("unexpected payload: %s", buf.String())
	}
}
