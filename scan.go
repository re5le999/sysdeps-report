package main

import (
	"debug/elf"
	"errors"
	"io/fs"
	"path/filepath"
)

type Binary struct {
	Path   string
	Needed []string
}

func scanTree(root string, logf func(string, ...any)) ([]Binary, error) {
	var found []Binary
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return nil
		}
		if !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 || info.Size() == 0 {
			return nil
		}
		needed, err := readNeeded(path)
		if err != nil {
			if logf != nil {
				logf("skip %s: %v", path, err)
			}
			return nil
		}
		found = append(found, Binary{Path: path, Needed: needed})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return found, nil
}

func readNeeded(path string) ([]string, error) {
	file, err := elf.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	libs, err := file.ImportedLibraries()
	if err != nil {
		if errors.Is(err, elf.ErrNoSymbols) {
			return nil, nil
		}
		return nil, err
	}
	return libs, nil
}
