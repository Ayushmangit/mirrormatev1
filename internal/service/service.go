package service

import (
	"context"
	"time"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/auth"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
)

type Service struct {
	User interface {
		Register(ctx context.Context, payload domain.RegisterPayload) error
		Login(ctx context.Context, payload domain.LoginPayload) (string, error)
	}
	Post interface {
		Create(ctx context.Context, payload domain.CreatePostPayload) error
		List(ctx context.Context, handle string) ([]*domain.Post, error)
	}
	Follow interface {
		Follow(ctx context.Context, followerID int64, handle string) error
		UnFollow(ctx context.Context, followerID int64, handle string) error
	}
}

type AuthConfig struct {
	Secret string
	Exp    time.Duration
	Iss    string
	Aud    string
}

func New(storage store.Storage, auth auth.Authenticator, authCfg AuthConfig, tl TimelineInvalidator) Service {
	return Service{
		User:   NewUserService(storage, auth, authCfg),
		Post:   NewPostService(storage),
		Follow: NewFollowService(storage, tl),
	}
}
