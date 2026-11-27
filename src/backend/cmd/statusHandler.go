package main

import (
	"encoding/json"
	"net/http"
)

type StatusResp struct {
	K               int     `json:"k"`
	MaxK            int     `json:"max_k"`
	TotalImages     int     `json:"total_images"`
	Threshold       float64 `json:"threshold"`
	ManualThreshold bool    `json:"manual_threshold"`
	Status          string  `json:"status"`
	Error           string  `json:"error,omitempty"`
}

func (app *Application) statusLocked() StatusResp {
	status := StatusResp{
		K:               app.eigenfaces.K,
		MaxK:            app.eigenfaces.MaxK,
		TotalImages:     len(app.eigenfaces.Paths),
		Threshold:       app.eigenfaces.Threshold,
		ManualThreshold: app.cfg.FaceThreshold > 0,
		Status:          app.status,
	}
	if status.Status == "error" {
		status.Error = "Model gagal diperbarui. Model sebelumnya masih aktif."
	}
	return status
}

func (app *Application) statusHandler(w http.ResponseWriter, r *http.Request) {
	app.mu.RLock()
	status := app.statusLocked()
	app.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(&status); err != nil {
		http.Error(w, "Status Response Error", http.StatusInternalServerError)
		return
	}
}
