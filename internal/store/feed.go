package store

import (
	"context"
	"database/sql"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/lib/pq"
)

type FeedStore struct {
	db *sql.DB
}

func NewFeedStore(db *sql.DB) *FeedStore {
	return &FeedStore{
		db: db,
	}
}

func (s *FeedStore) List(ctx context.Context, ids []int64, limit int, cursor int64) (*domain.Page, error) {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	q := `
		SELECT p.id, u.handle, p.body, p.created_at
		FROM posts p
		JOIN users u ON u.id = p.user_id
		WHERE p.id = ANY($1)
		ORDER BY p.id DESC
	`

	rows, err := s.db.QueryContext(ctx, q, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	posts := make([]domain.FeedPost, 0)

	for rows.Next() {
		var fp domain.FeedPost

		if err := rows.Scan(
			&fp.ID,
			&fp.Handle,
			&fp.Body,
			&fp.CreatedAt,
		); err != nil {
			return nil, err
		}

		posts = append(posts, fp)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	page := &domain.Page{Posts: posts}

	if len(posts) > limit {
		page.Posts = posts[:limit]
		page.NextCursor = &posts[limit-1].ID
	}

	return page, nil
}
