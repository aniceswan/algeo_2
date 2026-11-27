package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"path/filepath"
	"sort"
)

type SubjectGallery struct {
	Nama   string   `json:"nama"`
	Alamat []string `json:"alamat"`
}

func (app *Application) subjectsHandler(w http.ResponseWriter, r *http.Request) {
	app.mu.RLock()
	defer app.mu.RUnlock()

	kelompok := make(map[string][]string)

	for i, nama := range app.eigenfaces.Labels {
		path, err := RelativePath(app.cfg.DatasetDir, app.eigenfaces.Paths[i])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		kelompok[nama] = append(kelompok[nama], path)
	}

	var gallery []SubjectGallery
	for name, path := range kelompok {
		gallery = append(gallery, SubjectGallery{
			Nama:   name,
			Alamat: path,
		})
	}

	sort.Slice(gallery, func(a, b int) bool {
		return gallery[a].Nama < gallery[b].Nama
	})

	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(gallery)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func RelativePath(datasetDir, imagePath string) (string, error) {
	relativePath, err := filepath.Rel(datasetDir, imagePath)
	if err != nil || relativePath == "." || !filepath.IsLocal(relativePath) {
		return "", errors.New("failed to resolve matched path")
	}

	return (&url.URL{Path: "/dataset/" + filepath.ToSlash(relativePath)}).EscapedPath(), nil
}
