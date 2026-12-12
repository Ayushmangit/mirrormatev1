package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

type stubCompanyService struct {
	createFn func(context.Context, domain.CreateCompanyPayload) (*domain.Company, error)
	searchFn func(context.Context, string, int) ([]domain.Company, error)

	createCalled bool
	searchCalled bool

	createPayload domain.CreateCompanyPayload
	searchQuery   string
	searchLimit   int

	err error
}

func (s *stubCompanyService) Create(
	ctx context.Context,
	payload domain.CreateCompanyPayload,
) (*domain.Company, error) {
	s.createCalled = true
	s.createPayload = payload

	if s.createFn != nil {
		return s.createFn(ctx, payload)
	}

	return nil, s.err
}

func (s *stubCompanyService) Search(
	ctx context.Context,
	query string,
	limit int,
) ([]domain.Company, error) {
	s.searchCalled = true
	s.searchQuery = query
	s.searchLimit = limit

	if s.searchFn != nil {
		return s.searchFn(ctx, query, limit)
	}

	return nil, s.err
}

func validCompanyJSON() string {
	return `{
		"name": "Acme Technologies",
		"website": "https://acme.example",
		"industry": "Technology",
		"company_size": "201-500",
		"headquarters": "Bangalore",
		"description": "Technology company",
		"logo_url": "https://acme.example/logo.png"
	}`
}

func TestCreateCompanyHandler(t *testing.T) {
	t.Run("creates company", func(t *testing.T) {
		stub := &stubCompanyService{
			createFn: func(_ context.Context, payload domain.CreateCompanyPayload) (*domain.Company, error) {
				return &domain.Company{
					ID:           1,
					Name:         payload.Name,
					Website:      payload.Website,
					Industry:     payload.Industry,
					CompanySize:  payload.CompanySize,
					Headquarters: payload.Headquarters,
				}, nil
			},
		}

		app, tok := newTestApp(t, nil)
		app.service.Company = stub

		req := httptest.NewRequest(
			http.MethodPost,
			"/v1/companies",
			strings.NewReader(validCompanyJSON()),
		)
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf(
				"status = %d, want %d, body = %s",
				rec.Code,
				http.StatusCreated,
				rec.Body.String(),
			)
		}

		if !stub.createCalled {
			t.Fatal("expected company service to be called")
		}

		if stub.createPayload.Name != "Acme Technologies" {
			t.Errorf(
				"company name = %q, want %q",
				stub.createPayload.Name,
				"Acme Technologies",
			)
		}

		var body struct {
			Data struct {
				Company domain.Company `json:"company"`
			} `json:"data"`
		}

		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}

		if body.Data.Company.ID != 1 {
			t.Errorf("company ID = %d, want 1", body.Data.Company.ID)
		}

		if body.Data.Company.Name != "Acme Technologies" {
			t.Errorf(
				"company name = %q, want %q",
				body.Data.Company.Name,
				"Acme Technologies",
			)
		}
	})

	t.Run("requires authentication", func(t *testing.T) {
		app, _ := newTestApp(t, nil)
		stub := &stubCompanyService{}
		app.service.Company = stub

		req := httptest.NewRequest(
			http.MethodPost,
			"/v1/companies",
			strings.NewReader(validCompanyJSON()),
		)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf(
				"status = %d, want %d",
				rec.Code,
				http.StatusUnauthorized,
			)
		}

		if stub.createCalled {
			t.Fatal("company service should not be called without authentication")
		}
	})

	t.Run("rejects invalid JSON", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		stub := &stubCompanyService{}
		app.service.Company = stub

		req := httptest.NewRequest(
			http.MethodPost,
			"/v1/companies",
			strings.NewReader(`{"name":`),
		)
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf(
				"status = %d, want %d",
				rec.Code,
				http.StatusBadRequest,
			)
		}

		if stub.createCalled {
			t.Fatal("company service should not be called for invalid JSON")
		}
	})

	t.Run("rejects invalid payload", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		stub := &stubCompanyService{}
		app.service.Company = stub

		req := httptest.NewRequest(
			http.MethodPost,
			"/v1/companies",
			strings.NewReader(`{"name":""}`),
		)
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf(
				"status = %d, want %d",
				rec.Code,
				http.StatusBadRequest,
			)
		}

		if stub.createCalled {
			t.Fatal("company service should not be called for invalid payload")
		}
	})

	t.Run("maps bad request to 400", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Company = &stubCompanyService{
			createFn: func(context.Context, domain.CreateCompanyPayload) (*domain.Company, error) {
				return nil, domain.ErrBadRequest
			},
		}

		req := httptest.NewRequest(
			http.MethodPost,
			"/v1/companies",
			strings.NewReader(validCompanyJSON()),
		)
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf(
				"status = %d, want %d",
				rec.Code,
				http.StatusBadRequest,
			)
		}
	})

	t.Run("maps internal error to 500", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Company = &stubCompanyService{
			createFn: func(context.Context, domain.CreateCompanyPayload) (*domain.Company, error) {
				return nil, errors.New("database unavailable")
			},
		}

		req := httptest.NewRequest(
			http.MethodPost,
			"/v1/companies",
			strings.NewReader(validCompanyJSON()),
		)
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf(
				"status = %d, want %d",
				rec.Code,
				http.StatusInternalServerError,
			)
		}
	})
}

func TestSearchCompaniesHandler(t *testing.T) {
	t.Run("returns matching companies", func(t *testing.T) {
		stub := &stubCompanyService{
			searchFn: func(_ context.Context, query string, limit int) ([]domain.Company, error) {
				return []domain.Company{
					{
						ID:        1,
						Name:      "Acme Technologies",
						Industry:  "Technology",
						CreatedAt: time.Unix(1700000000, 0).UTC(),
					},
				}, nil
			},
		}

		app, tok := newTestApp(t, nil)
		app.service.Company = stub

		req := httptest.NewRequest(
			http.MethodGet,
			"/v1/companies/search?q=Acme&limit=5",
			nil,
		)
		req.Header.Set("Authorization", "Bearer "+tok)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf(
				"status = %d, want %d, body = %s",
				rec.Code,
				http.StatusOK,
				rec.Body.String(),
			)
		}

		if !stub.searchCalled {
			t.Fatal("expected company service to be called")
		}

		if stub.searchQuery != "Acme" {
			t.Errorf("query = %q, want %q", stub.searchQuery, "Acme")
		}

		if stub.searchLimit != 5 {
			t.Errorf("limit = %d, want 5", stub.searchLimit)
		}

		var body struct {
			Data struct {
				Companies []domain.Company `json:"companies"`
			} `json:"data"`
		}

		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}

		if len(body.Data.Companies) != 1 {
			t.Fatalf(
				"company count = %d, want 1",
				len(body.Data.Companies),
			)
		}

		if body.Data.Companies[0].Name != "Acme Technologies" {
			t.Errorf(
				"company name = %q, want %q",
				body.Data.Companies[0].Name,
				"Acme Technologies",
			)
		}
	})

	t.Run("requires authentication", func(t *testing.T) {
		app, _ := newTestApp(t, nil)
		stub := &stubCompanyService{}
		app.service.Company = stub

		req := httptest.NewRequest(
			http.MethodGet,
			"/v1/companies/search?q=Acme",
			nil,
		)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf(
				"status = %d, want %d",
				rec.Code,
				http.StatusUnauthorized,
			)
		}

		if stub.searchCalled {
			t.Fatal("company service should not be called without authentication")
		}
	})

	t.Run("rejects invalid limit", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		stub := &stubCompanyService{}
		app.service.Company = stub

		req := httptest.NewRequest(
			http.MethodGet,
			"/v1/companies/search?q=Acme&limit=abc",
			nil,
		)
		req.Header.Set("Authorization", "Bearer "+tok)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf(
				"status = %d, want %d",
				rec.Code,
				http.StatusBadRequest,
			)
		}

		if stub.searchCalled {
			t.Fatal("company service should not be called for invalid limit")
		}
	})

	t.Run("maps empty query to 400", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Company = &stubCompanyService{
			searchFn: func(context.Context, string, int) ([]domain.Company, error) {
				return nil, domain.ErrBadRequest
			},
		}

		req := httptest.NewRequest(
			http.MethodGet,
			"/v1/companies/search",
			nil,
		)
		req.Header.Set("Authorization", "Bearer "+tok)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf(
				"status = %d, want %d",
				rec.Code,
				http.StatusBadRequest,
			)
		}
	})

	t.Run("maps internal error to 500", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Company = &stubCompanyService{
			searchFn: func(context.Context, string, int) ([]domain.Company, error) {
				return nil, errors.New("database unavailable")
			},
		}

		req := httptest.NewRequest(
			http.MethodGet,
			"/v1/companies/search?q=Acme",
			nil,
		)
		req.Header.Set("Authorization", "Bearer "+tok)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf(
				"status = %d, want %d",
				rec.Code,
				http.StatusInternalServerError,
			)
		}
	})
}
