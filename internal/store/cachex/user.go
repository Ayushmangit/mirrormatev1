package cachex

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/redis/go-redis/v9"
)

type UserStore struct {
	rdb *redis.Client
}

const UserExpTime = 24 * time.Hour

func NewUserStore(rdb *redis.Client) *UserStore {
	return &UserStore{
		rdb: rdb,
	}
}

func userKey(userID int64) string {
	return fmt.Sprintf("user:%d", userID)
}

func (s *UserStore) Get(ctx context.Context, userID int64) (*domain.User, error) {
	if userID <= 0 {
		return nil, domain.ErrBadRequest
	}

	data, err := s.rdb.Get(ctx, userKey(userID)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var user domain.User

	if err := json.Unmarshal(data, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *UserStore) Set(ctx context.Context, user *domain.User) error {
	if user == nil || user.ID <= 0 {
		return domain.ErrBadRequest
	}

	data, err := json.Marshal(user)
	if err != nil {
		return err
	}

	return s.rdb.Set(
		ctx,
		userKey(user.ID),
		data,
		UserExpTime,
	).Err()
}
