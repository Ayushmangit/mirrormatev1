package service

import (
	"context"
	"strings"
	"time"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/auth"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
	"github.com/golang-jwt/jwt/v5"
)

type UserService struct {
	store store.Storage
	auth  auth.Authenticator
	cfg   AuthConfig
}

func NewUserService(store store.Storage, auth auth.Authenticator, cfg AuthConfig) *UserService {
	return &UserService{
		store: store,
		auth:  auth,
		cfg:   cfg,
	}
}

func (s *UserService) Register(ctx context.Context, payload domain.RegisterPayload) error {
	handle := strings.ToLower(strings.TrimSpace(payload.Handle))
	email := strings.ToLower(strings.TrimSpace(payload.Email))
	user := &domain.User{
		Handle: handle,
		Email:  email,
	}
	if err := user.Password.Set(payload.Password); err != nil {
		return err
	}
	if err := s.store.User.Create(ctx, user); err != nil {
		return err
	}
	return nil
}

func (s *UserService) Login(ctx context.Context, payload domain.LoginPayload) (string, error) {
	email := strings.ToLower(strings.TrimSpace(payload.Email))

	user, err := s.store.User.GetByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if err := user.Password.Compare(payload.Password); err != nil {
		return "", err
	}
	claims := jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(s.cfg.Exp).Unix(),
		"iat": time.Now().Unix(),
		"nbf": time.Now().Unix(),
		"iss": s.cfg.Iss,
		"aud": s.cfg.Aud,
	}
	access_token, err := s.auth.GenerateToken(claims)
	if err != nil {
		return "", err
	}
	return access_token, nil
}
