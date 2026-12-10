package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/auth"
	"github.com/Ayushmangit/mirrormatev1/internal/service"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
	"github.com/golang-jwt/jwt/v5"
)

type stubSearchUserService struct {
	fn func(ctx context.Context, handle string, limit int) ([]domain.PublicUser, error)
}

func (s stubSearchUserService) Register(context.Context, domain.RegisterPayload) error { return nil }
func (s stubSearchUserService) Login(context.Context, domain.LoginPayload) (string, error) {
	return "", nil
}
func (s stubSearchUserService) Search(ctx context.Context, handle string, limit int) ([]domain.PublicUser, error) {
	return s.fn(ctx, handle, limit)
}

type stubUserLookupStore struct {
	user *domain.User
}

func (s stubUserLookupStore) Create(context.Context, *domain.User) error             { return nil }
func (s stubUserLookupStore) GetByEmail(context.Context, string) (*domain.User, error) { return nil, nil }
func (s stubUserLookupStore) GetByID(context.Context, int64) (*domain.User, error) {
	return s.user, nil
}
func (s stubUserLookupStore) SearchByHandle(context.Context, string, int) ([]domain.PublicUser, error) {
	return nil, nil
}

func newTestApp(t *testing.T, searchFn func(context.Context, string, int) ([]domain.PublicUser, error)) (*application, string) {
	t.Helper()
	authenticator := auth.NewJWTAuthenticator("test-secret", "mirrormate", "mirrormate")
	tok, err := authenticator.GenerateToken(jwt.MapClaims{
		"sub": int64(42),
		"exp": time.Now().Add(time.Hour).Unix(),
		"iss": "mirrormate",
		"aud": "mirrormate",
	})
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	app := &application{
		config: config{
			redis: redisConfig{enabled: false},
		},
		logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
		authenticator: authenticator,
		store: store.Storage{
			User: stubUserLookupStore{
				user: &domain.User{ID: 42, Handle: "tester"},
			},
		},
		service: service.Service{
			User: stubSearchUserService{fn: searchFn},
		},
	}

	return app, tok
}

func TestSearchUsersHandler(t *testing.T) {
	t.Run("requires auth", func(t *testing.T) {
		app, _ := newTestApp(t, nil)
		req := httptest.NewRequest(http.MethodGet, "/v1/users/search?handle=ali", nil)
		rec := httptest.NewRecorder()

		app.mount().ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("rejects invalid limit", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		req := httptest.NewRequest(http.MethodGet, "/v1/users/search?handle=ali&limit=abc", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		rec := httptest.NewRecorder()

		app.mount().ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("maps service bad request to 400", func(t *testing.T) {
		app, tok := newTestApp(t, func(context.Context, string, int) ([]domain.PublicUser, error) {
			return nil, errors.Join(domain.ErrBadRequest, errors.New("missing handle"))
		})
		req := httptest.NewRequest(http.MethodGet, "/v1/users/search", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		rec := httptest.NewRecorder()

		app.mount().ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns matching public users", func(t *testing.T) {
		var gotHandle string
		var gotLimit int
		app, tok := newTestApp(t, func(_ context.Context, handle string, limit int) ([]domain.PublicUser, error) {
			gotHandle = handle
			gotLimit = limit
			return []domain.PublicUser{
				{ID: 7, Handle: "alice", FollowersCount: 15, CreatedAt: time.Unix(1700000000, 0).UTC()},
			}, nil
		})

		req := httptest.NewRequest(http.MethodGet, "/v1/users/search?handle=%20@Alice%20&limit=5", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		rec := httptest.NewRecorder()

		app.mount().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		if gotHandle != " @Alice " || gotLimit != 5 {
			t.Errorf("service args = (%q, %d), want (%q, %d)", gotHandle, gotLimit, " @Alice ", 5)
		}

		var body struct {
			Data struct {
				Users []map[string]any `json:"users"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if len(body.Data.Users) != 1 || body.Data.Users[0]["handle"] != "alice" {
			t.Fatalf("unexpected users payload: %+v", body.Data.Users)
		}
		if _, hasEmail := body.Data.Users[0]["email"]; hasEmail {
			t.Fatal("expected email not to be present in public user search response")
		}
	})
}
