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

func (s *PostStore) List(
	ctx context.Context,
	handle string,
	limit int,
	cursor *int64,
) (*domain.PostPage, error) {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	query := `
		SELECT p.id, u.handle, p.body, p.created_at
		FROM users u
		JOIN posts p ON p.user_id = u.id
		WHERE u.handle = $1
		  AND ($2::bigint IS NULL OR p.id < $2)
		ORDER BY p.id DESC
		LIMIT $3
	`

	rows, err := s.db.QueryContext(ctx, query, handle, cursor, limit+1)
	if err != nil {
		return nil, fmt.Errorf("query posts: %w", err)
	}

	posts := make([]*domain.FeedPost, 0, limit+1)

	for rows.Next() {
		var p domain.FeedPost

		if err := rows.Scan(
			&p.ID,
			&p.Handle,
			&p.Body,
			&p.CreatedAt,
		); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan post: %w", err)
		}

		posts = append(posts, &p)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate posts: %w", err)
	}

	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close post rows: %w", err)
	}

	if len(posts) == 0 {
		var exists bool

		err := s.db.QueryRowContext(
			ctx,
			`SELECT EXISTS(SELECT 1 FROM users WHERE handle = $1)`,
			handle,
		).Scan(&exists)
		if err != nil {
			return nil, fmt.Errorf("check user: %w", err)
		}

		if !exists {
			return nil, domain.ErrNotFound
		}
	}

	page := &domain.PostPage{
		Posts: posts,
	}

	if len(posts) > limit {
		posts = posts[:limit]

		nextCursor := posts[len(posts)-1].ID
		page.NextCursor = &nextCursor
	}

	page.Posts = posts

	return page, nil
}

func (s *PostStore) ListDiscover(
	ctx context.Context,
	limit int,
	cursor *int64,
) (*domain.PostPage, error) {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	query := `
SELECT
    p.id,
    u.handle,
    p.body,
    p.created_at
FROM posts p
JOIN users u ON u.id = p.user_id
WHERE ($1::bigint IS NULL OR p.id < $1)
ORDER BY p.id DESC
LIMIT $2
    `

	rows, err := s.db.QueryContext(ctx, query, cursor, limit+1)
	if err != nil {
		return nil, fmt.Errorf("query discover posts: %w", err)
	}
	defer rows.Close()

	posts := make([]*domain.FeedPost, 0, limit+1)

	for rows.Next() {
		var post domain.FeedPost

		if err := rows.Scan(
			&post.ID,
			&post.Handle,
			&post.Body,
			&post.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan discover post: %w", err)
		}
		posts = append(posts, &post)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate discover posts: %w", err)
	}

	page := &domain.PostPage{
		Posts: posts,
	}

	if len(posts) > limit {
		posts = posts[:limit]

		nextCursor := posts[len(posts)-1].ID
		page.NextCursor = &nextCursor
	}

	page.Posts = posts

	return page, nil
}

func (s *PostStore) Update(ctx context.Context, post *domain.Post) error {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()
	q := `
		UPDATE posts
			SET body = $1,
				updated_at = NOW()
			WHERE id = $2
			 AND user_id = $3
	`
	result, err := s.db.ExecContext(ctx, q, post.Body, post.ID, post.UserID)
	if err != nil {
		return fmt.Errorf("update post: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("Get Rows affected: %w", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
