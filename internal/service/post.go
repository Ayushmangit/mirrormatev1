package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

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

func (s *PostService) List(
	ctx context.Context,
	handle string,
	limit int,
	cursor *int64,
) (*domain.PostPage, error) {
	if limit < 1 {
		limit = 20
	}
	limit = min(limit, 100)

	if cursor != nil && *cursor < 1 {
		return nil, fmt.Errorf("cursor must be a positive post ID")
	}

	page, err := s.store.Post.List(ctx, handle, limit, cursor)
	if err != nil {
		return nil, err
	}

	return page, nil
}

func (s *PostService) ListDiscover(
	ctx context.Context,
	limit int,
	cursor *int64,
) (*domain.PostPage, error) {
	if limit < 1 {
		limit = 21
	}

	limit = min(limit, 100)

	if cursor != nil && *cursor < 1 {
		return nil, fmt.Errorf("cursor must be a positive post ID")
	}

	return s.store.Post.ListDiscover(ctx, limit, cursor)
}

func (s *PostService) Update(ctx context.Context, post *domain.Post) error {
	if post == nil {
		return errors.New("post cannot be empty")
	}
	if post.ID <= 0 {
		return errors.New("post id is invalid")
	}
	if post.UserID <= 0 {
		return errors.New("post user id is invalid")
	}
	post.Body = strings.TrimSpace(post.Body)
	if post.Body == "" {
		return errors.New("update post body is empty")
	}
	return s.store.Post.Update(ctx, post)
}
