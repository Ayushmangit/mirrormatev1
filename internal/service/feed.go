package service

import (
	"context"
	"fmt"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
	"github.com/Ayushmangit/mirrormatev1/internal/store/cachex"
)

type FeedService struct {
	store    store.Storage
	timeline cachex.Storage
}

func NewFeedService(store store.Storage, timeline cachex.Storage) *FeedService {
	return &FeedService{
		store:    store,
		timeline: timeline,
	}
}

func (s *FeedService) List(ctx context.Context, limit int, user, cursor int64) (*domain.Page, error) {
	if limit < 1 {
		limit = 20
	}
	limit = min(limit, 100)

	if cursor < 1 {
		return nil, fmt.Errorf("cursor must be a post id it cannot be negative")
	}
	ids, err := s.timeline.TimelineStore.Page(ctx, user, cursor, limit+1)
	if err != nil {
		return nil, err
	}
	page, err := s.store.Feed.List(ctx, ids, limit, cursor)
	if err != nil {
		return nil, err
	}
	return page, nil
}
