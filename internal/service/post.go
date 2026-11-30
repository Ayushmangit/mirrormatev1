package service

import "github.com/Ayushmangit/mirrormatev1/internal/store"

type PostService struct {
	store store.Storage
}

func NewPostService(store store.Storage) *PostService {
	return &PostService{
		store: store,
	}
}
