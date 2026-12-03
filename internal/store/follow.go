package store

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

type FollowStore struct {
	db *sql.DB
}

func NewFollowStore(db *sql.DB) *FollowStore {
	return &FollowStore{db: db}
}

func (s *FollowStore) target(ctx context.Context, handle string) (int64, error) {
	var id int64

	err := s.db.QueryRowContext(ctx,
		`SELECT id FROM users WHERE handle = $1`,
		handle,
	).Scan(&id)
	if err != nil {
		slog.Error("target lookup failed",
			"handle", handle,
			"error", err,
		)

		if errors.Is(err, sql.ErrNoRows) {
			return 0, domain.ErrNotFound
		}

		return 0, err
	}

	return id, nil
}

func (s *FollowStore) Follow(ctx context.Context, followerID int64, handle string) error {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	followeeID, err := s.target(ctx, handle)
	if err != nil {
		return err
	}

	if followerID == followeeID {
		return domain.ErrConflictFollows
	}

	q := `
		WITH added AS (
			INSERT INTO follows (follower_id, followee_id)
			VALUES ($1, $2)
			ON CONFLICT DO NOTHING
			RETURNING followee_id
		)
		UPDATE users
		SET followers_count = followers_count + 1
		WHERE id IN (SELECT followee_id FROM added)
	`

	_, err = s.db.ExecContext(ctx, q, followerID, followeeID)
	return err
}

func (s *FollowStore) UnFollow(ctx context.Context, followerID int64, handle string) error {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	followeeID, err := s.target(ctx, handle)
	if err != nil {
		return err
	}

	q := `
		WITH removed AS (
			DELETE FROM follows
			WHERE follower_id = $1 AND followee_id = $2
			RETURNING followee_id
		)
		UPDATE users
		SET followers_count = followers_count - 1
		WHERE id IN (SELECT followee_id FROM removed)
	`

	_, err = s.db.ExecContext(ctx, q, followerID, followeeID)
	return err
}
