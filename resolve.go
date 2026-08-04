package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type rules struct {
	Ignore []string `json:"ignore"`
}

func fetchRules(client *http.Client, url string) (rules, error) {
	var set rules
	if url == "" {
		return set, nil
	}
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := client.Get(url)
	if err != nil {
		return set, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return set, fmt.Errorf("rules endpoint returned %s", resp.Status)
	}
	dec := json.NewDecoder(io.LimitReader(resp.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&set); err != nil {
		return set, err
	}
	return set, nil
}

func defaultLibDirs() []string {
	dirs := []string{"/lib", "/lib64", "/usr/lib", "/usr/lib64", "/usr/local/lib"}
	var envDirs []string
	for _, dir := range strings.Split(os.Getenv("LD_LIBRARY_PATH"), ":") {
		if dir != "" {
			envDirs = append(envDirs, dir)
		}
	}
	return append(envDirs, dirs...)
}

type resolver struct {
	dirs  []string
	cache map[string]string
}

func newResolver(extra []string) *resolver {
	dirs := append(append([]string{}, extra...), defaultLibDirs()...)
	return &resolver{dirs: dirs, cache: make(map[string]string)}
}

func (r *resolver) lookup(name string) (string, bool) {
	if cached, seen := r.cache[name]; seen {
		return cached, cached != ""
	}
	for _, dir := range r.dirs {
		candidate := filepath.Join(dir, name)
		info, err := os.Stat(candidate)
		if err == nil && info.Mode().IsRegular() {
			r.cache[name] = candidate
			return candidate, true
		}
	}
	r.cache[name] = ""
	return "", false
}
