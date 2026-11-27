package main

import (
	"encoding/json"
	"math"
	"net/http"
)

type ConfigRequest struct {
	K         int             `json:"k"`
	Threshold json.RawMessage `json:"threshold"`
}

func (app *Application) configHandler(w http.ResponseWriter, r *http.Request) {
	var req ConfigRequest
	defer r.Body.Close()

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	var threshold *float64
	if len(req.Threshold) > 0 {
		err := json.Unmarshal(req.Threshold, &threshold)
		if err != nil || (threshold != nil && (*threshold <= 0 || math.IsInf(*threshold, 0))) {
			writeError(w, http.StatusBadRequest, "Ambang harus berupa angka positif atau null untuk otomatis")
			return
		}
	}

	app.mu.Lock()
	defer app.mu.Unlock()
	if app.status == "updating" {
		writeError(w, http.StatusConflict, "Ubah konfigurasi setelah pelatihan ulang selesai")
		return
	}

	if err := app.eigenfaces.UpdateK(req.K); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if len(req.Threshold) > 0 {
		app.cfg.FaceThreshold = 0
		if threshold != nil {
			app.cfg.FaceThreshold = *threshold
		}
	}
	app.eigenfaces.Threshold = app.cfg.thresholdForK(app.eigenfaces.K)
	status := app.statusLocked()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(&status); err != nil {
		http.Error(w, "Status Response Error", http.StatusInternalServerError)
		return
	}
}
