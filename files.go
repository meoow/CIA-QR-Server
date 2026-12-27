package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type CIAFile struct {
	Path string
	Name string
	Size int64
}

func isCIA(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".cia")
}

func collectCIAFiles(paths []string) ([]CIAFile, error) {
	var files []CIAFile

	seen := make(map[string]struct{})

	addFile := func(path string) error {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return err
		}

		resolved, err := filepath.EvalSymlinks(absolute)
		if err != nil {
			return err
		}

		if !isCIA(resolved) {
			return fmt.Errorf("not a CIA file: %s", path)
		}

		key := strings.ToLower(resolved)

		if _, exists := seen[key]; exists {
			return nil
		}

		file, err := os.Open(resolved)
		if err != nil {
			return fmt.Errorf("cannot open %s: %w", path, err)
		}

		info, err := file.Stat()
		file.Close()

		if err != nil {
			return err
		}

		if !info.Mode().IsRegular() {
			return fmt.Errorf("not a regular file: %s", path)
		}

		if info.Size() == 0 {
			return fmt.Errorf("empty CIA file: %s", path)
		}

		seen[key] = struct{}{}

		files = append(files, CIAFile{
			Path: resolved,
			Name: filepath.Base(path),
			Size: info.Size(),
		})

		return nil
	}

	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, fmt.Errorf(
				"cannot access %s: %w", path, err,
			)
		}

		if info.IsDir() {
			entries, err := os.ReadDir(path)
			if err != nil {
				return nil, err
			}

			found := false

			for _, entry := range entries {
				if entry.IsDir() || !isCIA(entry.Name()) {
					continue
				}

				found = true

				if err := addFile(
					filepath.Join(path, entry.Name()),
				); err != nil {
					return nil, err
				}
			}

			if !found {
				return nil, fmt.Errorf(
					"no .cia files found inside:\n%s",
					path,
				)
			}

			continue
		}

		if !isCIA(path) {
			return nil, fmt.Errorf(
				"unsupported file:\n%s\n\nOnly .cia files are accepted.",
				path,
			)
		}

		if err := addFile(path); err != nil {
			return nil, err
		}
	}

	if len(files) == 0 {
		return nil, errors.New("no CIA files found")
	}

	return files, nil
}

func formatSize(size int64) string {
	units := []string{
		"B", "KiB", "MiB", "GiB", "TiB",
	}

	value := float64(size)
	unit := 0

	for value >= 1024 && unit < len(units)-1 {
		value /= 1024
		unit++
	}

	if unit == 0 {
		return fmt.Sprintf("%d B", size)
	}

	return fmt.Sprintf("%.2f %s", value, units[unit])
}
