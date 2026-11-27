package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "rahasia-untuk-tes-minimal-16"

func newTM(t *testing.T) *TokenManager {
	t.Helper()
	tm, err := NewTokenManager(testSecret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return tm
}

func TestGenerateAndParse(t *testing.T) {
	tm := newTM(t)
	token, _, err := tm.Generate("admin")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := tm.Parse(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Username != "admin" {
		t.Fatalf("username = %q, ingin admin", claims.Username)
	}
}

func TestParseInvalid(t *testing.T) {
	tm := newTM(t)

	other, _ := NewTokenManager("secret-lain-yang-berbeda-16+", time.Hour)
	wrongSecret, _, _ := other.Generate("admin")
	if _, err := tm.Parse(wrongSecret); err == nil {
		t.Fatal("token dengan secret berbeda harus ditolak")
	}

	if _, err := tm.Parse("bukan.token.valid"); err == nil {
		t.Fatal("token sampah harus ditolak")
	}
}

func TestParseExpired(t *testing.T) {
	tm := newTM(t)
	claims := Claims{
		Username: "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(tm.secret)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tm.Parse(signed); err == nil {
		t.Fatal("token kedaluwarsa harus ditolak")
	}
}

func TestStoreAuthenticate(t *testing.T) {
	s := NewStore()
	if err := s.Add("admin", "pass123"); err != nil {
		t.Fatal(err)
	}
	if u, err := s.Authenticate("admin", "pass123"); err != nil || u.Username != "admin" {
		t.Fatalf("login valid gagal: %v", err)
	}
	if _, err := s.Authenticate("admin", "salah"); err == nil {
		t.Fatal("password salah harus ditolak")
	}
	if _, err := s.Authenticate("tidakada", "pass123"); err == nil {
		t.Fatal("user tidak ada harus ditolak")
	}
}
