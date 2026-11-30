package store

import (
	"context"
	"database/sql"
	"errors"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/lib/pq"
)

type UserStore struct {
	db *sql.DB
}

func NewUserStore(db *sql.DB) *UserStore {
	return &UserStore{
		db: db,
	}
}

func (s *UserStore) Create(ctx context.Context, user *domain.User) error {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()
	q := `insert into users(handle,email,password) values ($1,$2,$3) returning id,followers_count,created_at`
	err := s.db.QueryRowContext(
		ctx,
		q,
		user.Handle,
		user.Email,
		user.Password.Hash).Scan(
		&user.ID,
		&user.FollowersCount,
		&user.CreatedAt,
	)
	if err != nil {
		var pqErr *pq.Error

		if errors.As(err, &pqErr) {
			if pqErr.Code == "23505" {
				switch pqErr.Constraint {
				case "users_email_key":
					return domain.ErrDuplicateEmail
				case "users_handle_key":
					return domain.ErrDuplicateUsername
				}
			}
		}

		return err
	}
	return nil
}

func (s *UserStore) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	q := `select * from users where email = $1`
	var user domain.User
	err := s.db.QueryRowContext(ctx, q, email).Scan(
		&user.ID,
		&user.Handle,
		&user.Email,
		&user.Password.Hash,
		&user.FollowersCount,
		&user.CreatedAt,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, domain.ErrNotFound
		default:
			return nil, err
		}
	}
	return &user, nil
}

func (s *UserStore) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	query := `select * from users where id = $1`
	user := domain.User{}

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Handle,
		&user.Email,
		&user.Password.Hash,
		&user.FollowersCount,
		&user.CreatedAt,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, domain.ErrNotFound
		default:
			return nil, err
		}
	}
	return &user, nil
}
