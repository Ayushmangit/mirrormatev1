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
	}
	Post   interface{}
	Follow interface{}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		User:   NewUserStore(db),
		Post:   NewPostStore(db),
		Follow: NewFollowStore(db),
	}
}
