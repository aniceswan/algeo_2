package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aniceswan/internal/auth"
)

const (
	testEmail = "admin@example.com"
	testPass  = "pass123"
)

func newApp(t *testing.T) http.Handler {
	t.Helper()
	tokens, err := auth.NewTokenManager("rahasia-untuk-tes-minimal-16", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	users := auth.NewStore()
	if err := users.Add(testEmail, testPass); err != nil {
		t.Fatal(err)
	}
	app := &Application{tokens: tokens, users: users}
	return app.Route()
}

func do(h http.Handler, method, path, body, authHeader string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func login(t *testing.T, h http.Handler) string {
	t.Helper()
	rec := do(h, "POST", "/api/auth/login", `{"email":"`+testEmail+`","password":"`+testPass+`"}`, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("login gagal: code=%d body=%s", rec.Code, rec.Body.String())
	}
	var res struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || res.Data.Token == "" {
		t.Fatalf("token tidak ada di respons: %s", rec.Body.String())
	}
	return res.Data.Token
}

func TestLogin(t *testing.T) {
	h := newApp(t)
	login(t, h)

	rec := do(h, "POST", "/api/auth/login", `{"email":"`+testEmail+`","password":"salah"}`, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("password salah: code=%d, ingin 401", rec.Code)
	}

	rec = do(h, "POST", "/api/auth/login", `{"email":"","password":""}`, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("field kosong: code=%d, ingin 400", rec.Code)
	}
}

func TestMe(t *testing.T) {
	h := newApp(t)
	token := login(t, h)

	rec := do(h, "GET", "/api/auth/me", "", "Bearer "+token)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), testEmail) {
		t.Fatalf("me dengan token: code=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = do(h, "GET", "/api/auth/me", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("me tanpa token: code=%d, ingin 401", rec.Code)
	}
}
