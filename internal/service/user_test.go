package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
)

type stubUserStore struct {
	searchHandle string
	searchLimit  int
	called       bool
	results      []domain.PublicUser
	err          error
	lookupHandle string
	lookupCalled bool
	lookupErr    error
	user         *domain.User
}

func (s *stubUserStore) Create(context.Context, *domain.User) error { return nil }
func (s *stubUserStore) GetByEmail(context.Context, string) (*domain.User, error) {
	return nil, nil
}
func (s *stubUserStore) GetByID(context.Context, int64) (*domain.User, error) { return nil, nil }
func (s *stubUserStore) SearchByHandle(_ context.Context, handle string, limit int) ([]domain.PublicUser, error) {
	s.called = true
	s.searchHandle = handle
	s.searchLimit = limit
	return s.results, s.err
}

func (s *stubUserStore) GetByHandle(_ context.Context, handle string) (*domain.User, error) {
	s.lookupCalled = true
	s.lookupHandle = handle

	if s.lookupErr != nil {
		return nil, s.lookupErr
	}

	if s.user == nil || s.user.Handle != handle {
		return nil, domain.ErrNotFound
	}

	return s.user, nil
}

func TestUserServiceSearch(t *testing.T) {
	now := time.Now()
	sample := []domain.PublicUser{{ID: 1, Handle: "alice", FollowersCount: 12, CreatedAt: now}}

	tests := []struct {
		name       string
		handle     string
		limit      int
		wantHandle string
		wantLimit  int
		wantErr    error
	}{
		{
			name:       "trims strips at and lowercases",
			handle:     "  Alice  ",
			limit:      10,
			wantHandle: "alice",
			wantLimit:  10,
		},
		{
			name:       "defaults non-positive limit to 20",
			handle:     "bob",
			limit:      0,
			wantHandle: "bob",
			wantLimit:  20,
		},
		{
			name:       "caps limit at 100",
			handle:     "bob",
			limit:      500,
			wantHandle: "bob",
			wantLimit:  100,
		},
		{
			name:    "rejects empty handle",
			handle:  "   ",
			limit:   20,
			wantErr: domain.ErrBadRequest,
		},
		{
			name:    "rejects bare at sign",
			handle:  " @ ",
			limit:   20,
			wantErr: domain.ErrBadRequest,
		},
		{
			name:    "rejects handle over 100 chars",
			handle:  strings.Repeat("a", 101),
			limit:   20,
			wantErr: domain.ErrBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &stubUserStore{results: sample}
			svc := NewUserService(store.Storage{User: stub}, nil, AuthConfig{})

			got, err := svc.Search(context.Background(), tt.handle, tt.limit)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Search() error = %v, want %v", err, tt.wantErr)
				}
				if stub.called {
					t.Fatal("expected store not to be called on validation error")
				}
				return
			}

			if err != nil {
				t.Fatalf("Search() unexpected error = %v", err)
			}
			if !stub.called {
				t.Fatal("expected store.SearchByHandle to be called")
			}
			if stub.searchHandle != tt.wantHandle {
				t.Errorf("store handle = %q, want %q", stub.searchHandle, tt.wantHandle)
			}
			if stub.searchLimit != tt.wantLimit {
				t.Errorf("store limit = %d, want %d", stub.searchLimit, tt.wantLimit)
			}
			if len(got) != len(sample) || got[0].Handle != sample[0].Handle {
				t.Errorf("Search() = %+v, want %+v", got, sample)
			}
		})
	}
}

func TestUserServiceGetByHandle(t *testing.T) {
	sample := &domain.User{
		ID:     42,
		Handle: "alice",
	}

	tests := []struct {
		name       string
		handle     string
		user       *domain.User
		storeErr   error
		wantHandle string
		wantErr    error
		wantCall   bool
	}{
		{
			name:       "trims whitespace and lowercases handle",
			handle:     "  @Alice  ",
			user:       sample,
			wantHandle: "alice",
			wantCall:   true,
		},
		{
			name:     "rejects empty handle",
			handle:   "   ",
			wantErr:  domain.ErrBadRequest,
			wantCall: false,
		},
		{
			name:     "rejects bare at sign",
			handle:   " @ ",
			wantErr:  domain.ErrBadRequest,
			wantCall: false,
		},
		{
			name:       "returns not found",
			handle:     "unknown",
			wantHandle: "unknown",
			wantErr:    domain.ErrNotFound,
			wantCall:   true,
		},
		{
			name:       "propagates store error",
			handle:     "alice",
			storeErr:   errors.New("database unavailable"),
			wantHandle: "alice",
			wantCall:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &stubUserStore{
				user:      tt.user,
				lookupErr: tt.storeErr,
			}

			svc := NewUserService(store.Storage{User: stub}, nil, AuthConfig{})

			got, err := svc.GetByHandle(context.Background(), tt.handle)

			if tt.storeErr != nil {
				if !errors.Is(err, tt.storeErr) {
					t.Fatalf("GetByHandle() error = %v, want %v", err, tt.storeErr)
				}
			} else if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("GetByHandle() error = %v, want %v", err, tt.wantErr)
				}
			} else if err != nil {
				t.Fatalf("GetByHandle() unexpected error = %v", err)
			}

			if stub.lookupCalled != tt.wantCall {
				t.Errorf("store called = %v, want %v", stub.lookupCalled, tt.wantCall)
			}

			if tt.wantCall && stub.lookupHandle != tt.wantHandle {
				t.Errorf("store handle = %q, want %q", stub.lookupHandle, tt.wantHandle)
			}

			if tt.wantErr == nil && tt.storeErr == nil {
				if got == nil || got.Handle != sample.Handle {
					t.Errorf("GetByHandle() = %+v, want %+v", got, sample)
				}
			}
		})
	}
}
