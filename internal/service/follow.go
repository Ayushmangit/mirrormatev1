package service

import "github.com/Ayushmangit/mirrormatev1/internal/store"

type FollowService struct {
	storage store.Storage
}

func NewFollowService(store store.Storage) *FollowService {
	return &FollowService{
		storage: store,
	}
}
