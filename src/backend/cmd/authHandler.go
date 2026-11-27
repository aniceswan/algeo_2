package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type loginRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (app *Application) LoginHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Body harus berupa JSON yang valid")
		return
	}

	id := strings.TrimSpace(req.Email)

	if id == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "Email dan password wajib diisi")
		return
	}

	user, err := app.users.Authenticate(id, req.Password)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Email atau password salah")
		return
	}

	token, exp, err := app.tokens.Generate(user.Username)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Gagal membuat token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"token":      token,
		"token_type": "Bearer",
		"expires_in": max(0, int(time.Until(exp).Seconds())),
	})
}

func (app *Application) MeHandler(w http.ResponseWriter, r *http.Request) {
	username, ok := usernameFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "Sesi tidak ditemukan")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"username": username})
}
