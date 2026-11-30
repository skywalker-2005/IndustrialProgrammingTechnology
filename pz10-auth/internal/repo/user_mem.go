package repo

import (
	"errors"

	"golang.org/x/crypto/bcrypt"

	"example.com/pz10-auth/internal/core"
)

var ErrUserNotFound = errors.New("user not found")

type UserMem struct {
	users map[string]core.UserInfo
	hash  map[string]string
}

func NewUserMem() *UserMem {
	adminHash, _ := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	userHash, _ := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)
	return &UserMem{
		users: map[string]core.UserInfo{
			"admin@example.com": {ID: 1, Email: "admin@example.com", Role: "admin"},
			"user@example.com":  {ID: 2, Email: "user@example.com", Role: "user"},
		},
		hash: map[string]string{
			"admin@example.com": string(adminHash),
			"user@example.com":  string(userHash),
		},
	}
}

func (r *UserMem) CheckPassword(email, pass string) (core.UserInfo, error) {
	u, ok := r.users[email]
	if !ok {
		return core.UserInfo{}, ErrUserNotFound
	}
	if err := bcrypt.CompareHashAndPassword([]byte(r.hash[email]), []byte(pass)); err != nil {
		return core.UserInfo{}, ErrUserNotFound
	}
	return u, nil
}