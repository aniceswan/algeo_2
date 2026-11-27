package internal

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLoadDatasetChecksManifest(t *testing.T) {
	tests := []struct {
		name     string
		manifest string
		photos   []string
		want     string
	}{
		{"valid with upload", "s01/foto.png,s01\n", []string{"s01/foto.png", "s02/unggah.png"}, ""},
		{"no manifest", "", []string{"s01/foto.png", "s02/unggah.png"}, ""},
		{"wrong subject", "s01/foto.png,s02\n", []string{"s01/foto.png"}, "tidak sesuai dengan subjek"},
		{"wrong folder", "s01/foto.png,s01\n", []string{"s01/foto.png", "s02/foto.png"}, "folder yang berbeda"},
		{"missing photo", "s01/foto.png,s01\n", []string{"s02/unggah.png"}, "tidak tersedia"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if tc.manifest != "" {
				if err := os.WriteFile(filepath.Join(root, "labels.csv"), []byte("path,subject\n"+tc.manifest), 0600); err != nil {
					t.Fatal(err)
				}
			}
			for _, name := range tc.photos {
				path := filepath.Join(root, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				file, err := os.Create(path)
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(file, image.NewGray(image.Rect(0, 0, 2, 2)))
				if closeErr := file.Close(); err == nil {
					err = closeErr
				}
				if err != nil {
					t.Fatal(err)
				}
			}

			dataset, err := LoadDataset(root, 2, 2)
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("galat = %v, ingin %q", err, tc.want)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(dataset.Labels, []string{"s01", "s02"}) {
				t.Fatalf("label = %v", dataset.Labels)
			}
		})
	}
}
