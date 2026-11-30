package store

import (
	"context"
	"database/sql"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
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

	q := `
	insert into posts (user_id,body) 
	values ($1,$2)
	returning id,created_at
`
	err := s.db.QueryRowContext(ctx, q, post.UserID, post.Body).Scan(&post.ID, &post.CreatedAt)
	if err != nil {
		return err
	}
	return nil
}

func (s *PostStore) List(ctx context.Context, handle string) ([]domain.Post, error) {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()
	return nil, nil
}
