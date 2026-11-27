package auth

import (
	"fmt"
	"strings"
)

type User struct {
	Username     string
	PasswordHash string
}

type Store struct {
	users map[string]User
}

func NewStore() *Store {
	return &Store{users: make(map[string]User)}
}

func (s *Store) Add(username, password string) error {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return fmt.Errorf("Username dan password tidak boleh kosong")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	s.users[username] = User{Username: username, PasswordHash: hash}
	return nil
}

func (s *Store) Authenticate(username, password string) (*User, error) {
	user, ok := s.users[strings.TrimSpace(username)]
	if !ok || !CheckPassword(password, user.PasswordHash) {
		return nil, fmt.Errorf("Username atau password salah")
	}
	return &user, nil
}
