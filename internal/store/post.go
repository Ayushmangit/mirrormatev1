package store

import (
	"context"
	"database/sql"
	"fmt"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/jobs"
	"github.com/Ayushmangit/mirrormatev1/internal/store/cachex"
)

type PostStore struct {
	db *sql.DB
}

func NewPostStore(db *sql.DB) *PostStore {
	return &PostStore{
		db: db,
	}
}

func (s *PostStore) Create(ctx context.Context, post *domain.Post) error {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO posts (user_id, body)
		VALUES ($1, $2)
		RETURNING id, created_at
	`

	err = tx.QueryRowContext(ctx, query, post.UserID, post.Body).
		Scan(&post.ID, &post.CreatedAt)
	if err != nil {
		return err
	}

	err = jobs.Enqueue(ctx, tx, cachex.FANOUT, cachex.FanOutArgs{
		Author: post.UserID,
		Post:   post.ID,
	})
	if err != nil {
		return fmt.Errorf("enqueue fanout job: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit post transaction: %w", err)
	}

	return nil
}

func (s *PostStore) List(ctx context.Context, handle string) ([]*domain.Post, error) {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	rows, err := s.db.QueryContext(ctx, `
		select p.id, p.user_id, p.body, p.created_at
		from users u
		join posts p on p.user_id = u.id
		where u.handle = $1
		order by p.created_at desc, p.id desc
		limit 20
	`, handle)
	if err != nil {
		return nil, fmt.Errorf("query posts: %w", err)
	}
	defer rows.Close()

	posts := make([]*domain.Post, 0, 20)
	for rows.Next() {
		var p domain.Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Body, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan post: %w", err)
		}
		posts = append(posts, &p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate posts: %w", err)
	}
	rows.Close() // release the connection before the follow-up query

	if len(posts) == 0 {
		var exists bool
		err := s.db.QueryRowContext(ctx,
			`select exists(select 1 from users where handle = $1)`, handle,
		).Scan(&exists)
		if err != nil {
			return nil, fmt.Errorf("check user: %w", err)
		}
		if !exists {
			return nil, domain.ErrNotFound
		}
	}
	return posts, nil
}
