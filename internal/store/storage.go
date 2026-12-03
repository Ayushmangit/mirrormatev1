package store

import (
	"context"
	"database/sql"
	"time"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

const context_timeout_duration = 10 * time.Second

type Storage struct {
	User interface {
		Create(ctx context.Context, user *domain.User) error
		GetByEmail(ctx context.Context, email string) (*domain.User, error)
		GetByID(ctx context.Context, id int64) (*domain.User, error)
	}
	Post interface {
		Create(ctx context.Context, post *domain.Post) error
		List(ctx context.Context, handle string) ([]*domain.Post, error)
	}
	Follow interface {
		Follow(ctx context.Context, followerID int64, handle string) error
		UnFollow(ctx context.Context, followerID int64, handle string) error
	}
	Timeline interface {
		Add(ctx context.Context, userID, postID int64) error
		Get(ctx context.Context, userID int64, cursor int64, limit int) ([]*int64, error)
		Delete(ctx context.Context, userID int64) error
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		User:   NewUserStore(db),
		Post:   NewPostStore(db),
		Follow: NewFollowStore(db),
	}
}
