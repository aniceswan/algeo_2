package main

import (
	"crypto/rand"
	"fmt"
	"math"
	"net"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port           string
	Host           string
	JWTSecret      string
	TokenTTL       time.Duration
	FrontendOrigin string
	DatasetDir     string
	FrontendDir    string
	AdminEmail     string
	AdminPassword  string
	FaceThreshold  float64
}

const (
	testAdminEmail = "admin@example.com"
	testAdminPass  = "admin123"
)

func getEnv(key, fallback string) string {
	v := os.Getenv(key)
	if v != "" {
		return v
	}
	return fallback
}

func LoadConfig() (Config, error) {
	cfg := Config{
		Port:           getEnv("PORT", "8000"),
		Host:           getEnv("HOST", "127.0.0.1"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		TokenTTL:       time.Hour,
		FrontendOrigin: getEnv("FRONTEND_ORIGIN", "http://localhost:5173"),
		DatasetDir:     getEnv("DATASET_DIR", "../../dataset"),
		FrontendDir:    getEnv("FRONTEND_DIST", "../frontend/dist"),
		AdminEmail:     os.Getenv("ADMIN_EMAIL"),
		AdminPassword:  os.Getenv("ADMIN_PASSWORD"),
	}
	if raw := os.Getenv("FACE_THRESHOLD"); raw != "" {
		threshold, err := strconv.ParseFloat(raw, 64)
		if err != nil || threshold <= 0 || math.IsNaN(threshold) || math.IsInf(threshold, 0) {
			return Config{}, fmt.Errorf("FACE_THRESHOLD harus berupa angka positif dan terbatas")
		}
		cfg.FaceThreshold = threshold
	}
	if cfg.Host == "localhost" || net.ParseIP(cfg.Host).IsLoopback() {
		if cfg.JWTSecret == "" {
			cfg.JWTSecret = rand.Text()
		}
		cfg.AdminEmail = getEnv("ADMIN_EMAIL", testAdminEmail)
		cfg.AdminPassword = getEnv("ADMIN_PASSWORD", testAdminPass)
	} else if cfg.JWTSecret == "" || cfg.AdminEmail == "" || cfg.AdminPassword == "" || cfg.AdminPassword == testAdminPass {
		return Config{}, fmt.Errorf("HOST publik memerlukan JWT_SECRET, ADMIN_EMAIL, dan ADMIN_PASSWORD non-demo")
	}
	return cfg, nil
}
