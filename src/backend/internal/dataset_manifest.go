package internal

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func readDatasetManifest(root string) (map[string][]string, error) {
	file, err := os.Open(filepath.Join(root, "labels.csv"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("buka labels.csv: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("baca header labels.csv: %w", err)
	}
	pathCol := slices.Index(header, "path")
	subjectCol := slices.Index(header, "subject")
	if pathCol < 0 || subjectCol < 0 {
		return nil, errors.New("labels.csv harus berisi kolom path dan subject")
	}

	manifest := make(map[string][]string)
	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return manifest, nil
		}
		if err != nil {
			return nil, fmt.Errorf("baca labels.csv: %w", err)
		}
		path := filepath.FromSlash(row[pathCol])
		subject := row[subjectCol]
		name := filepath.Base(path)
		if !filepath.IsLocal(path) || !isImageExt(strings.ToLower(filepath.Ext(name))) ||
			!filepath.IsLocal(subject) || filepath.Base(subject) != subject ||
			path != filepath.Join(subject, name) || subject == "." {
			return nil, fmt.Errorf("path %q tidak sesuai dengan subjek %q di labels.csv", path, subject)
		}
		if slices.Contains(manifest[name], path) {
			return nil, fmt.Errorf("path %q duplikat di labels.csv", path)
		}
		manifest[name] = append(manifest[name], path)
	}
}
