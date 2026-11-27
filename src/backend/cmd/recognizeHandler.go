package main

import (
	"encoding/json"
	"net/http"

	"github.com/aniceswan/internal"
)

func (app *Application) RecognizeHandler(w http.ResponseWriter, r *http.Request) {
	if !parseImageForm(w, r, maxUploadBytes) {
		return
	}
	defer r.MultipartForm.RemoveAll()
	image, _, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "image is required", http.StatusBadRequest)
		return
	}
	defer image.Close()

	if _, err := checkImageHeader(image); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	app.mu.RLock()
	defer app.mu.RUnlock()

	res, err := internal.PreprocessReader(image, app.eigenfaces.Width, app.eigenfaces.Height)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	recogRes, err := app.eigenfaces.Recognize(res)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if recogRes.MatchedPath != "" {
		recogRes.MatchedPath, err = RelativePath(app.cfg.DatasetDir, recogRes.MatchedPath)
		if err != nil {
			http.Error(w, "failed to resolve matched path", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(recogRes); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
