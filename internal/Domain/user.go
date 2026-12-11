package domain

import (
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrDuplicateEmail    = errors.New("email already exists")
	ErrDuplicateUsername = errors.New("username taken")
	ErrNotFound          = errors.New("resource not found")
	ErrBadRequest        = errors.New("bad request")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrConflict          = errors.New("resource already exists")
)

type User struct {
	ID             int64     `json:"id"`
	Handle         string    `json:"handle"`
	Email          string    `json:"email"`
	Password       password  `json:"-"`
	FollowersCount int64     `json:"followers_count"`
	CreatedAt      time.Time `json:"created_at"`
}

// PublicUser exposes non-sensitive user fields for search and public responses.
type PublicUser struct {
	ID             int64     `json:"id"`
	Handle         string    `json:"handle"`
	FollowersCount int64     `json:"followers_count"`
	CreatedAt      time.Time `json:"created_at"`
}

type RegisterPayload struct {
	Handle   string `json:"handle" validate:"required,max=100"`
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=3,max=72"`
}

type LoginPayload struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=3,max=72"`
}

type password struct {
	Text *string
	Hash []byte
}

func (p *password) Set(pass string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	p.Text = &pass
	p.Hash = hash
	return nil
}

func (p *password) Compare(pass string) error {
	return bcrypt.CompareHashAndPassword(p.Hash, []byte(pass))
}
