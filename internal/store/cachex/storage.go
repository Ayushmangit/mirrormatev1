package cachex

import (
	"context"
	"database/sql"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/redis/go-redis/v9"
)

type Storage struct {
	TimelineStore interface {
		Push(ctx context.Context, author, post int64) error
		Page(ctx context.Context, user, cursor int64, n int) ([]int64, error)
		Drop(ctx context.Context, user int64) error
	}
	Users interface {
		Get(context.Context, int64) (*domain.User, error)
		Set(context.Context, *domain.User) error
	}
}

func NewStorage(db *sql.DB, rdb *redis.Client, big int) Storage {
	return Storage{
		TimelineStore: New(db, rdb, big),
		Users:         NewUserStore(rdb),
	}
}
