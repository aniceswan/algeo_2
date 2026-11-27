package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"math"
	"net/http"
	"slices"
)

type eigenfacePreview struct {
	Component     int     `json:"component"`
	SingularValue float64 `json:"singular_value"`
	Image         string  `json:"image"`
}

type eigenfaceGallery struct {
	MeanFace   string             `json:"mean_face"`
	Eigenfaces []eigenfacePreview `json:"eigenfaces"`
}

func (app *Application) eigenfacesHandler(w http.ResponseWriter, r *http.Request) {
	app.mu.RLock()
	defer app.mu.RUnlock()

	model := app.eigenfaces
	if model == nil {
		writeError(w, http.StatusServiceUnavailable, "Model belum siap")
		return
	}
	meanFace, err := facePNG(model.MeanFace, model.Width, model.Height)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal membuat pratinjau mean face")
		return
	}

	count := min(6, model.K)
	gallery := eigenfaceGallery{MeanFace: meanFace, Eigenfaces: make([]eigenfacePreview, 0, count)}
	for column := range count {
		vector, err := model.U.Col(column)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Komponen eigenface tidak tersedia")
			return
		}
		preview, err := facePNG(vector, model.Width, model.Height)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Gagal membuat pratinjau eigenface")
			return
		}
		gallery.Eigenfaces = append(gallery.Eigenfaces, eigenfacePreview{
			Component:     column + 1,
			SingularValue: model.Sigma[column],
			Image:         preview,
		})
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, gallery)
}

func facePNG(vector []float64, width, height int) (string, error) {
	if width <= 0 || height <= 0 || len(vector) != width*height {
		return "", errors.New("dimensi vektor wajah tidak valid")
	}

	darkest := slices.Min(vector)
	span := slices.Max(vector) - darkest
	gray := image.NewGray(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			intensity := uint8(128)
			if span > 0 {
				pixel := (vector[x*height+y] - darkest) / span
				intensity = uint8(math.Round(pixel * 255))
			}
			gray.Pix[y*gray.Stride+x] = intensity
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, gray); err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
