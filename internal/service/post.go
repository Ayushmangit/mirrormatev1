package service

import (
	"context"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
)

type PostService struct {
	store store.Storage
}

func NewPostService(store store.Storage) *PostService {
	return &PostService{
		store: store,
	}
}

func (s *PostService) Create(ctx context.Context, payload domain.CreatePostPayload) error {
	post := &domain.Post{
		UserID: payload.UserID,
		Body:   payload.Body,
	}
	err := s.store.Post.Create(ctx, post)
	if err != nil {
		return err
	}
	return nil
}

func (s *PostService) List(ctx context.Context, handle string) ([]*domain.Post, error) {
	posts, err := s.store.Post.List(ctx, handle)
	if err != nil {
		return nil, err
	}
	return posts, nil
}
