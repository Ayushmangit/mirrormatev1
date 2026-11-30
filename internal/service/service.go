package service

import (
	"github.com/Ayushmangit/mirrormatev1/internal/auth"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
)

type Service struct {
	storage       store.Storage
	authenticator auth.Authenticator
}

func New(storage store.Storage, authenticator auth.Authenticator) *Service {
	return &Service{
		storage:       storage,
		authenticator: authenticator,
	}
}
