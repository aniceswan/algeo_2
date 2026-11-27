package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func decodePreview(t *testing.T, dataURL string) image.Image {
	t.Helper()
	encoded, ok := strings.CutPrefix(dataURL, "data:image/png;base64,")
	if !ok {
		t.Fatal("pratinjau harus berupa URL data PNG")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func TestFacePNGPreservesColumnOrderAndVector(t *testing.T) {
	vector := []float64{0, 1, 2, 3, 4, 5}
	preview, err := facePNG(vector, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	img := decodePreview(t, preview)
	want := []uint8{0, 153, 51, 204, 102, 255}
	for i, intensity := range want {
		red, _, _, _ := img.At(i%2, i/2).RGBA()
		if uint8(red>>8) != intensity {
			t.Fatalf("piksel ke-%d: dapat %d, ingin %d", i, red>>8, intensity)
		}
	}
	if !slices.Equal(vector, []float64{0, 1, 2, 3, 4, 5}) {
		t.Fatalf("normalisasi mengubah vektor model: %v", vector)
	}
}

func TestEigenfaceGalleryUsesActiveComponents(t *testing.T) {
	app, token, _ := datasetFixture(t)
	handler := app.Route()

	readGallery := func() eigenfaceGallery {
		t.Helper()
		rec := do(handler, http.MethodGet, "/api/eigenfaces", "", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("galeri gagal: %d %s", rec.Code, rec.Body.String())
		}
		var payload struct {
			Data eigenfaceGallery `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		return payload.Data
	}

	gallery := readGallery()
	if decodePreview(t, gallery.MeanFace).Bounds() != image.Rect(0, 0, 8, 8) {
		t.Fatal("dimensi mean face salah")
	}
	if len(gallery.Eigenfaces) != 2 {
		t.Fatalf("jumlah komponen galeri: %d", len(gallery.Eigenfaces))
	}
	for i, preview := range gallery.Eigenfaces {
		if preview.Component != i+1 || preview.SingularValue != app.eigenfaces.Sigma[i] {
			t.Fatalf("komponen galeri berbeda dari model: %d", i+1)
		}
		if decodePreview(t, preview.Image).Bounds() != image.Rect(0, 0, 8, 8) {
			t.Fatalf("dimensi eigenface %d salah", i+1)
		}
	}

	config := do(handler, http.MethodPost, "/api/config", `{"k":1}`, "Bearer "+token)
	if config.Code != http.StatusOK {
		t.Fatalf("gagal mengubah k: %d %s", config.Code, config.Body.String())
	}
	if refreshed := readGallery(); len(refreshed.Eigenfaces) != 1 {
		t.Fatalf("galeri masih memakai k lama: %d", len(refreshed.Eigenfaces))
	}
}
