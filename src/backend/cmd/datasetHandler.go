package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/aniceswan/internal"
)

func (app *Application) AddDatasetHandler(w http.ResponseWriter, r *http.Request) {
	if !parseImageForm(w, r, maxBatchBytes) {
		return
	}
	defer r.MultipartForm.RemoveAll()

	subject := strings.TrimSpace(r.FormValue("subject"))
	if subject == "" || !filepath.IsLocal(subject) || filepath.Base(subject) != subject ||
		strings.HasPrefix(subject, ".") || strings.IndexFunc(subject, unicode.IsControl) >= 0 || len(subject) > 80 {
		writeError(w, http.StatusBadRequest, "Label subjek harus diisi dan berupa satu nama folder")
		return
	}

	files := r.MultipartForm.File["image"]
	if len(files) == 0 || len(files) > maxBatchPhotos {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("Pilih 1 sampai %d foto", maxBatchPhotos))
		return
	}
	extensions := make([]string, len(files))
	for i, file := range files {
		if file.Size > maxUploadBytes {
			writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("Foto %d melebihi batas 12 MiB", i+1))
			return
		}
		extension, err := validateDatasetPhoto(file)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("Foto %d (%s): %v", i+1, file.Filename, err))
			return
		}
		extensions[i] = extension
	}

	app.mu.Lock()
	defer app.mu.Unlock()
	if app.status == "updating" {
		writeError(w, http.StatusConflict, "Model sedang dilatih ulang")
		return
	}

	trainDir := filepath.Join(app.cfg.DatasetDir, "train")
	targetDir := filepath.Join(trainDir, subject)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal membuat folder subjek")
		return
	}
	targets := make([]string, 0, len(files))
	batch := time.Now().UnixNano()
	for i, file := range files {
		target := filepath.Join(targetDir, fmt.Sprintf("%s_%d_%d%s", subject, batch, i+1, extensions[i]))
		if err := saveDatasetPhoto(file, target); err != nil {
			removeDatasetPhotos(targets)
			log.Printf("gagal menyimpan unggahan: %v", err)
			writeError(w, http.StatusInternalServerError, "Gagal menyimpan foto ke dataset")
			return
		}
		targets = append(targets, target)
	}

	app.status = "updating"
	expectedTotal := len(app.eigenfaces.Paths) + len(targets)
	width, height := app.eigenfaces.Width, app.eigenfaces.Height
	k, threshold := app.eigenfaces.K, app.eigenfaces.Threshold

	go func() {
		dataset, err := internal.LoadDataset(trainDir, width, height)
		var model *internal.EigenfaceModel
		if err == nil {
			model, err = internal.Train(dataset, width, height, k, threshold)
		}

		app.mu.Lock()
		defer app.mu.Unlock()
		if err != nil {
			log.Printf("pembaruan dataset gagal: %v", err)
			removeDatasetPhotos(targets)
			app.status = "error"
			return
		}
		app.eigenfaces = model
		app.status = "ready"
	}()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(struct {
		Message       string `json:"message"`
		Uploaded      int    `json:"uploaded"`
		ExpectedTotal int    `json:"expected_total_images"`
	}{"Model sedang dilatih ulang", len(targets), expectedTotal}); err != nil {
		log.Printf("gagal menulis respons dataset: %v", err)
	}
}

func validateDatasetPhoto(header *multipart.FileHeader) (string, error) {
	file, err := header.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()
	format, err := checkImageHeader(file)
	if err != nil {
		return "", err
	}
	if _, err := internal.LoadImage(file); err != nil {
		return "", err
	}
	if format == "png" {
		return ".png", nil
	}
	return ".jpg", nil
}

func saveDatasetPhoto(header *multipart.FileHeader, target string) error {
	source, err := header.Open()
	if err != nil {
		return err
	}
	defer source.Close()
	temp, err := os.CreateTemp(filepath.Dir(target), ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())

	_, copyErr := io.Copy(temp, source)
	closeErr := temp.Close()
	if err := errors.Join(copyErr, closeErr); err != nil {
		return err
	}
	if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("path tujuan tidak tersedia: %s", target)
	}
	return os.Rename(temp.Name(), target)
}

func removeDatasetPhotos(paths []string) {
	for _, path := range paths {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("gagal membatalkan unggahan %s: %v", path, err)
		}
	}
}

const (
	maxUploadBytes = 12 << 20
	maxBatchBytes  = 64 << 20
	maxBatchPhotos = 20
	maxImagePixels = 20_000_000
)

func parseImageForm(w http.ResponseWriter, r *http.Request, maxBytes int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("Unggahan terlalu besar. Maksimum %d MiB.", maxBytes>>20))
		} else {
			writeError(w, http.StatusBadRequest, "Form unggahan gambar tidak valid")
		}
		return false
	}
	return true
}

func checkImageHeader(file multipart.File) (string, error) {
	config, format, err := image.DecodeConfig(file)
	if err != nil || (format != "jpeg" && format != "png") {
		return "", fmt.Errorf("Isi file harus berupa JPEG atau PNG yang valid")
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxImagePixels/config.Height {
		return "", fmt.Errorf("Dimensi gambar melebihi batas 20 megapiksel")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("Gagal membaca ulang gambar: %w", err)
	}
	return format, nil
}
