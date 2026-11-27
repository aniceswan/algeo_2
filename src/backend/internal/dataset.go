package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/aniceswan/internal/helper"
)

type Dataset struct {
	Data   *helper.Matrix
	Labels []string
	Paths  []string
}

func LoadDataset(root string, width int, height int) (*Dataset, error) {
	subjects, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("Folder tidak dapat dibuka. %w", err)
	}
	manifest, err := readDatasetManifest(root)
	if err != nil {
		return nil, err
	}

	var vectors [][]float64
	var labels []string
	var paths []string
	loaded := make(map[string]bool)

	for _, subj := range subjects {
		if subj.IsDir() {
			files, err := os.ReadDir(filepath.Join(root, subj.Name()))
			if err != nil {
				return nil, fmt.Errorf("Gagal membaca subjek %s. %w", subj.Name(), err)
			}
			for _, file := range files {
				ext := strings.ToLower(filepath.Ext(file.Name()))
				if !file.IsDir() && isImageExt(ext) {
					relative := filepath.Join(subj.Name(), file.Name())
					if paths := manifest[file.Name()]; len(paths) > 0 && !slices.Contains(paths, relative) {
						return nil, fmt.Errorf("citra %s berada di folder yang berbeda dari labels.csv", relative)
					}
					path := filepath.Join(root, relative)
					vec, err := loadVector(path, width, height)
					if err != nil {
						return nil, fmt.Errorf("%s gagal diproses. %w", path, err)
					}
					vectors = append(vectors, vec)
					labels = append(labels, subj.Name())
					paths = append(paths, path)
					loaded[relative] = true
				}
			}
		}
	}
	for _, paths := range manifest {
		for _, path := range paths {
			if !loaded[path] {
				return nil, fmt.Errorf("citra %q yang tercantum di labels.csv tidak tersedia", path)
			}
		}
	}
	if len(vectors) == 0 {
		return nil, fmt.Errorf("Tidak ada citra yang ditemukan di %s", root)
	}
	A := helper.New(width*height, len(vectors))
	for i, vec := range vectors {
		err := A.SetCol(i, vec)
		if err != nil {
			return nil, err
		}
	}
	return &Dataset{Data: A, Labels: labels, Paths: paths}, nil
}

func isImageExt(ext string) bool {
	return ext == ".jpeg" || ext == ".jpg" || ext == ".png"
}

func loadVector(path string, width int, height int) ([]float64, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return PreprocessReader(file, width, height)
}
