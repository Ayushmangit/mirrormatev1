package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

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

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// SearchByHandle returns users whose handles start with the given prefix.
func (s *UserStore) SearchByHandle(ctx context.Context, handle string, limit int) ([]domain.PublicUser, error) {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	pattern := likeEscaper.Replace(handle) + "%"

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, handle, followers_count, created_at
		FROM users
		WHERE handle ILIKE $1 ESCAPE '\'
		ORDER BY handle ASC
		LIMIT $2
	`, pattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]domain.PublicUser, 0)
	for rows.Next() {
		var u domain.PublicUser
		if err := rows.Scan(&u.ID, &u.Handle, &u.FollowersCount, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (s *UserStore) GetByHandle(ctx context.Context, handle string) (*domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	var user domain.User

	err := s.db.QueryRowContext(ctx, `
		SELECT id, handle
		FROM users
		WHERE handle = $1
	`, handle).Scan(
		&user.ID,
		&user.Handle,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return &user, nil
}
