package service

import (
	"context"

	"github.com/Ayushmangit/mirrormatev1/internal/store"
	"github.com/Ayushmangit/mirrormatev1/internal/store/cachex"
)

type FollowService struct {
	store    store.Storage
	timeline cachex.Storage
}

func NewFollowService(store store.Storage, timeline cachex.Storage) *FollowService {
	return &FollowService{
		store:    store,
		timeline: timeline,
	}
}

func (s *FollowService) Follow(ctx context.Context, followerID int64, handle string) error {
	err := s.store.Follow.Follow(ctx, followerID, handle)
	if err != nil {
		return err
	}
	return s.timeline.TimelineStore.Drop(ctx, followerID)
}

func (s *FollowService) UnFollow(ctx context.Context, followerID int64, handle string) error {
	err := s.store.Follow.UnFollow(ctx, followerID, handle)
	if err != nil {
		return err
	}
	return s.timeline.TimelineStore.Drop(ctx, followerID)
}
