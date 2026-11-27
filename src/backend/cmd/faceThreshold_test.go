package main

import (
	"encoding/json"
	"math"
	"net/http"
	"testing"
)

func TestThresholdForK(t *testing.T) {
	cfg := Config{}
	for _, tc := range []struct {
		k    int
		want float64
	}{{1, 0.1}, {10, 2.9}, {50, 5.6}, {75, 6.1}, {125, 6.675}, {700, 8.2}} {
		if got := cfg.thresholdForK(tc.k); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("ambang k=%d = %v, ingin %v", tc.k, got, tc.want)
		}
	}
}

func TestConfigChangesKAndThresholdTogether(t *testing.T) {
	app, token, _ := datasetFixture(t)
	update := func(body string, wantCode int) StatusResp {
		t.Helper()
		response := do(app.Route(), http.MethodPost, "/api/config", body, "Bearer "+token)
		if response.Code != wantCode {
			t.Fatalf("status = %d, ingin %d: %s", response.Code, wantCode, response.Body)
		}
		var status StatusResp
		if wantCode == http.StatusOK {
			if err := json.Unmarshal(response.Body.Bytes(), &status); err != nil {
				t.Fatal(err)
			}
		}
		return status
	}

	status := update(`{"k":1}`, http.StatusOK)
	if status.K != 1 || status.Threshold != 0.1 || app.eigenfaces.Threshold != status.Threshold {
		t.Fatalf("konfigurasi model tidak konsisten: %+v", status)
	}
	update(`{"k":0}`, http.StatusBadRequest)
	if app.eigenfaces.K != 1 || app.eigenfaces.Threshold != 0.1 {
		t.Fatal("konfigurasi tidak valid mengubah model")
	}

	app.cfg.FaceThreshold = 5.6
	status = update(`{"k":2}`, http.StatusOK)
	if status.K != 2 || status.Threshold != 5.6 || !status.ManualThreshold {
		t.Fatalf("override ambang tidak diterapkan: %+v", status)
	}
	for _, body := range []string{`{"k":1,"threshold":0}`, `{"k":1,"threshold":"6"}`, `{"k":25,"threshold":8}`} {
		update(body, http.StatusBadRequest)
		if app.eigenfaces.K != 2 || app.eigenfaces.Threshold != 5.6 {
			t.Fatal("konfigurasi tidak valid mengubah model")
		}
	}
	status = update(`{"k":1,"threshold":6.25}`, http.StatusOK)
	if status.K != 1 || status.Threshold != 6.25 || !status.ManualThreshold {
		t.Fatalf("ambang manual salah: %+v", status)
	}
	status = update(`{"k":2}`, http.StatusOK)
	if status.K != 2 || status.Threshold != 6.25 || !status.ManualThreshold {
		t.Fatalf("perubahan k menghapus ambang manual: %+v", status)
	}
	status = update(`{"k":1,"threshold":null}`, http.StatusOK)
	if status.K != 1 || status.Threshold != 0.1 || status.ManualThreshold {
		t.Fatalf("mode otomatis tidak dipulihkan: %+v", status)
	}
}
