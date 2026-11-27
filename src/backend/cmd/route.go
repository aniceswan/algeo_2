package main

import (
	"net/http"
	"path/filepath"
)

func (app *Application) Route() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(app.cfg.FrontendDir, "index.html"))
	})
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir(filepath.Join(app.cfg.FrontendDir, "assets")))))
	mux.Handle("GET /dataset/", http.StripPrefix("/dataset/", http.FileServer(http.Dir(app.cfg.DatasetDir))))
	mux.HandleFunc("POST /api/recognize", app.RecognizeHandler)
	mux.HandleFunc("GET /api/subjects", app.subjectsHandler)
	mux.HandleFunc("GET /api/eigenfaces", app.eigenfacesHandler)
	mux.HandleFunc("GET /api/status", app.statusHandler)
	mux.HandleFunc("POST /api/auth/login", app.LoginHandler)
	mux.Handle("GET /api/auth/me", app.RequireAuth(http.HandlerFunc(app.MeHandler)))
	mux.Handle("POST /api/config", app.RequireAuth(http.HandlerFunc(app.configHandler)))
	mux.Handle("POST /api/dataset", app.RequireAuth(http.HandlerFunc(app.AddDatasetHandler)))

	return Recover(app.CORS(mux))
}
