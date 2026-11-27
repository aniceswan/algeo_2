package main

import (
	"log"
	"net"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/aniceswan/internal"
	"github.com/aniceswan/internal/auth"
)

type Application struct {
	cfg        Config
	eigenfaces *internal.EigenfaceModel
	tokens     *auth.TokenManager
	users      *auth.Store
	mu         sync.RWMutex
	status     string
}

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	tokens, err := auth.NewTokenManager(cfg.JWTSecret, cfg.TokenTTL)
	if err != nil {
		log.Fatal(err)
	}
	users := auth.NewStore()
	if err := users.Add(cfg.AdminEmail, cfg.AdminPassword); err != nil {
		log.Fatal(err)
	}

	log.Println("Training model")

	trainDir := filepath.Join(cfg.DatasetDir, "train")
	dataset, err := internal.LoadDataset(trainDir, 64, 64)
	if err != nil {
		log.Fatalf("gagal membaca dataset training di %s: %v", trainDir, err)
	}

	model, err := internal.Train(dataset, 64, 64, 1, cfg.thresholdForK(1))
	if err != nil {
		log.Fatal(err)
	}
	if err := model.UpdateK(min(defaultFaceComponents, model.MaxK)); err != nil {
		log.Fatal(err)
	}
	model.Threshold = cfg.thresholdForK(model.K)

	app := &Application{
		cfg:        cfg,
		eigenfaces: model,
		tokens:     tokens,
		users:      users,
		status:     "ready",
	}

	server := &http.Server{
		Addr:              net.JoinHostPort(cfg.Host, cfg.Port),
		Handler:           app.Route(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("Server berjalan di http://%s", server.Addr)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
