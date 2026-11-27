package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math/rand"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aniceswan/internal"
	"github.com/aniceswan/internal/auth"
)

func datasetFixture(t *testing.T) (*Application, string, []byte) {
	t.Helper()
	root := t.TempDir()
	train := filepath.Join(root, "train")
	var query []byte
	for i, label := range []string{"s01", "s01", "s02", "s02"} {
		dir := filepath.Join(train, label)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		img := image.NewGray(image.Rect(0, 0, 8, 8))
		_, _ = rand.New(rand.NewSource(int64(i + 1))).Read(img.Pix)
		var data bytes.Buffer
		if err := png.Encode(&data, img); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("foto %d.png", i)), data.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			query = data.Bytes()
		}
	}
	ds, err := internal.LoadDataset(train, 8, 8)
	if err != nil {
		t.Fatal(err)
	}
	model, err := internal.Train(ds, 8, 8, 2, 1e9)
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := auth.NewTokenManager("key-for-local-integration-tests", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := tokens.Generate("test@example.test")
	if err != nil {
		t.Fatal(err)
	}
	return &Application{
		cfg: Config{DatasetDir: root}, eigenfaces: model, tokens: tokens, status: "ready",
	}, token, query
}

func imageRequest(t *testing.T, route, subject, token string, images ...[]byte) *http.Request {
	t.Helper()
	var payload bytes.Buffer
	writer := multipart.NewWriter(&payload)
	if subject != "" {
		if err := writer.WriteField("subject", subject); err != nil {
			t.Fatal(err)
		}
	}
	for i, data := range images {
		file, err := writer.CreateFormFile("image", fmt.Sprintf("kueri-%d.png", i+1))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, route, &payload)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

func TestMatchPathUsesServedDatasetRoot(t *testing.T) {
	app, _, query := datasetFixture(t)
	handler := app.Route()
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, imageRequest(t, "/api/recognize", "", "", query))
	if result.Code != http.StatusOK {
		t.Fatalf("pengenalan gagal: %d %s", result.Code, result.Body)
	}
	var match internal.RecognitionResult
	if err := json.Unmarshal(result.Body.Bytes(), &match); err != nil {
		t.Fatal(err)
	}
	if !match.Recognized || match.Label != "s01" || !strings.HasPrefix(match.MatchedPath, "/dataset/train/s01/") {
		t.Fatalf("hasil pengenalan salah: %+v", match)
	}
	if match.Threshold != 1e9 {
		t.Fatalf("ambang pada respons salah: %+v", match)
	}
	response := do(handler, http.MethodGet, match.MatchedPath, "", "")
	if response.Code != http.StatusOK || !bytes.Equal(response.Body.Bytes(), query) {
		t.Fatalf("file pembanding tidak tersedia: %d %s", response.Code, match.MatchedPath)
	}
}

func TestUnknownFaceReportsDistanceAndThreshold(t *testing.T) {
	app, _, _ := datasetFixture(t)
	app.eigenfaces.Threshold = 0.001
	var query bytes.Buffer
	if err := png.Encode(&query, image.NewGray(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}

	response := httptest.NewRecorder()
	app.Route().ServeHTTP(response, imageRequest(t, "/api/recognize", "", "", query.Bytes()))
	if response.Code != http.StatusOK {
		t.Fatalf("pengenalan gagal: %d %s", response.Code, response.Body)
	}
	var match internal.RecognitionResult
	if err := json.Unmarshal(response.Body.Bytes(), &match); err != nil {
		t.Fatal(err)
	}
	if match.Recognized || match.Label != "Unknown" || match.MatchedPath != "" ||
		match.Threshold != 0.001 || match.Distance <= match.Threshold {
		t.Fatalf("hasil wajah asing salah: %+v", match)
	}
}

func TestInvalidUploadDoesNotEnterTraining(t *testing.T) {
	app, token, query := datasetFixture(t)
	response := httptest.NewRecorder()
	app.Route().ServeHTTP(response, imageRequest(t, "/api/dataset", "invalid", token, query, []byte("bukan gambar")))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("unggahan invalid: %d %s", response.Code, response.Body)
	}
	if _, err := os.Stat(filepath.Join(app.cfg.DatasetDir, "train", "invalid")); !os.IsNotExist(err) {
		t.Fatalf("unggahan invalid membuat folder: %v", err)
	}
}

func TestFailedRetrainRollsBackAndPreservesModel(t *testing.T) {
	app, token, query := datasetFixture(t)
	oldModel := app.eigenfaces
	corrupt := filepath.Join(app.cfg.DatasetDir, "train", "s01", "rusak.png")
	if err := os.WriteFile(corrupt, []byte("gambar rusak"), 0600); err != nil {
		t.Fatal(err)
	}
	handler := app.Route()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, imageRequest(t, "/api/dataset", "s03", token, query, query))
	if response.Code != http.StatusAccepted {
		t.Fatalf("unggahan valid tidak diterima: %d %s", response.Code, response.Body)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		state := do(handler, http.MethodGet, "/api/status", "", "")
		var status StatusResp
		if err := json.Unmarshal(state.Body.Bytes(), &status); err != nil {
			t.Fatal(err)
		}
		if status.Status == "error" {
			app.mu.RLock()
			model := app.eigenfaces
			app.mu.RUnlock()
			if status.Error == "" || model != oldModel {
				t.Fatalf("status gagal tidak konsisten: %+v", status)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("retrain tidak melaporkan error: %+v", status)
		}
		time.Sleep(5 * time.Millisecond)
	}
	paths, err := filepath.Glob(filepath.Join(app.cfg.DatasetDir, "train", "s03", "*.png"))
	if err != nil || len(paths) != 0 {
		t.Fatalf("rollback gagal: %v %v", paths, err)
	}
}

func TestBatchUploadTrainsAllPhotos(t *testing.T) {
	app, token, query := datasetFixture(t)
	handler := app.Route()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, imageRequest(t, "/api/dataset", "batch", token, query, query))
	var accepted struct {
		Uploaded      int `json:"uploaded"`
		ExpectedTotal int `json:"expected_total_images"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &accepted); err != nil ||
		response.Code != http.StatusAccepted || accepted.Uploaded != 2 || accepted.ExpectedTotal != 6 {
		t.Fatalf("respons batch tidak sesuai: %d %s", response.Code, response.Body)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		app.mu.RLock()
		status := app.statusLocked()
		app.mu.RUnlock()
		if status.Status == "ready" && status.TotalImages == 6 {
			return
		}
		if status.Status == "error" || time.Now().After(deadline) {
			t.Fatalf("batch gagal memperbarui model: %+v", status)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestConcurrentConfigAndModelReads(t *testing.T) {
	app, token, query := datasetFixture(t)
	handler := app.Route()
	var workers sync.WaitGroup
	for _, method := range []string{"status", "subjects", "recognize", "config"} {
		workers.Go(func() {
			for i := range 30 {
				var response *httptest.ResponseRecorder
				switch method {
				case "config":
					body := fmt.Sprintf("{\"k\":%d}", i%2+1)
					response = do(handler, http.MethodPost, "/api/config", body, "Bearer "+token)
				case "recognize":
					response = httptest.NewRecorder()
					handler.ServeHTTP(response, imageRequest(t, "/api/recognize", "", "", query))
				default:
					response = do(handler, http.MethodGet, "/api/"+method, "", "")
				}
				if response.Code != http.StatusOK {
					t.Errorf("permintaan %s gagal: %d %s", method, response.Code, response.Body)
				}
			}
		})
	}
	workers.Wait()
}
