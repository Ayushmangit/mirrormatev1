package service

import (
	"context"
	"errors"
	"testing"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
)

type stubCompanyStore struct {
	created      *domain.Company
	createErr    error
	createCalled bool

	searchResults []domain.Company
	searchErr     error
	searchCalled  bool
	searchQuery   string
	searchLimit   int
}

func (s *stubCompanyStore) Create(ctx context.Context, company *domain.Company) error {
	s.createCalled = true
	s.created = company

	if s.createErr != nil {
		return s.createErr
	}

	company.ID = 1
	return nil
}

func (s *stubCompanyStore) GetByID(ctx context.Context, companyID int64) (*domain.Company, error) {
	return nil, nil
}

func (s *stubCompanyStore) Search(ctx context.Context, query string, limit int) ([]domain.Company, error) {
	s.searchCalled = true
	s.searchQuery = query
	s.searchLimit = limit

	if s.searchErr != nil {
		return nil, s.searchErr
	}

	return s.searchResults, nil
}

func newCompanyServiceTest(companyStore *stubCompanyStore) *CompanyService {
	storage := store.Storage{
		Company: companyStore,
	}

	return NewCompanyService(storage)
}

func TestCompanyServiceCreate(t *testing.T) {
	companyStore := &stubCompanyStore{}
	svc := newCompanyServiceTest(companyStore)

	payload := domain.CreateCompanyPayload{
		Name:         "  Acme Inc.  ",
		Website:      "  https://acme.com  ",
		Industry:     "  Technology  ",
		CompanySize:  "  100-500  ",
		Headquarters: "  Bangalore  ",
		Description:  "  Software company  ",
		LogoURL:      "  https://acme.com/logo.png  ",
	}

	result, err := svc.Create(context.Background(), payload)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !companyStore.createCalled {
		t.Fatal("expected company store to be called")
	}

	if result.ID != 1 {
		t.Errorf("expected company ID 1, got %d", result.ID)
	}

	if result.Name != "Acme Inc." {
		t.Errorf("expected trimmed name, got %q", result.Name)
	}

	if result.Website != "https://acme.com" {
		t.Errorf("expected trimmed website, got %q", result.Website)
	}

	if result.Industry != "Technology" {
		t.Errorf("expected trimmed industry, got %q", result.Industry)
	}

	if result.CompanySize != "100-500" {
		t.Errorf("expected trimmed company size, got %q", result.CompanySize)
	}

	if result.Headquarters != "Bangalore" {
		t.Errorf("expected trimmed headquarters, got %q", result.Headquarters)
	}

	if result.Description != "Software company" {
		t.Errorf("expected trimmed description, got %q", result.Description)
	}

	if result.LogoURL != "https://acme.com/logo.png" {
		t.Errorf("expected trimmed logo URL, got %q", result.LogoURL)
	}
}

func TestCompanyServiceCreateValidation(t *testing.T) {
	tests := []struct {
		name    string
		payload domain.CreateCompanyPayload
	}{
		{
			name: "empty name",
			payload: domain.CreateCompanyPayload{
				Name: "",
			},
		},
		{
			name: "whitespace name",
			payload: domain.CreateCompanyPayload{
				Name: "   ",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			companyStore := &stubCompanyStore{}
			svc := newCompanyServiceTest(companyStore)

			_, err := svc.Create(context.Background(), tt.payload)

			if !errors.Is(err, domain.ErrBadRequest) {
				t.Fatalf("expected ErrBadRequest, got %v", err)
			}

			if companyStore.createCalled {
				t.Error("company store should not be called for invalid input")
			}
		})
	}
}

func TestCompanyServiceCreateStoreError(t *testing.T) {
	storeErr := errors.New("database error")

	companyStore := &stubCompanyStore{
		createErr: storeErr,
	}

	svc := newCompanyServiceTest(companyStore)

	_, err := svc.Create(context.Background(), domain.CreateCompanyPayload{
		Name: "Acme Inc.",
	})

	if !errors.Is(err, storeErr) {
		t.Fatalf("expected store error, got %v", err)
	}

	if !companyStore.createCalled {
		t.Error("expected company store to be called")
	}
}

func TestCompanyServiceSearch(t *testing.T) {
	companies := []domain.Company{
		{ID: 1, Name: "Acme Inc."},
		{ID: 2, Name: "Acme Technologies"},
	}

	companyStore := &stubCompanyStore{
		searchResults: companies,
	}

	svc := newCompanyServiceTest(companyStore)

	result, err := svc.Search(context.Background(), "  Acme  ", 20)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !companyStore.searchCalled {
		t.Fatal("expected company store to be called")
	}

	if companyStore.searchQuery != "Acme" {
		t.Errorf("expected trimmed query %q, got %q", "Acme", companyStore.searchQuery)
	}

	if companyStore.searchLimit != 20 {
		t.Errorf("expected limit 20, got %d", companyStore.searchLimit)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 companies, got %d", len(result))
	}
}

func TestCompanyServiceSearchValidation(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{
			name:  "empty query",
			query: "",
		},
		{
			name:  "whitespace query",
			query: "   ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			companyStore := &stubCompanyStore{}
			svc := newCompanyServiceTest(companyStore)

			_, err := svc.Search(context.Background(), tt.query, 10)

			if !errors.Is(err, domain.ErrBadRequest) {
				t.Fatalf("expected ErrBadRequest, got %v", err)
			}

			if companyStore.searchCalled {
				t.Error("company store should not be called for invalid query")
			}
		})
	}
}

func TestCompanyServiceSearchLimit(t *testing.T) {
	tests := []struct {
		name          string
		inputLimit    int
		expectedLimit int
	}{
		{
			name:          "zero defaults to 10",
			inputLimit:    0,
			expectedLimit: 10,
		},
		{
			name:          "negative defaults to 10",
			inputLimit:    -5,
			expectedLimit: 10,
		},
		{
			name:          "limit above 50 is capped",
			inputLimit:    100,
			expectedLimit: 50,
		},
		{
			name:          "limit of 50 is preserved",
			inputLimit:    50,
			expectedLimit: 50,
		},
		{
			name:          "limit below 50 is preserved",
			inputLimit:    25,
			expectedLimit: 25,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			companyStore := &stubCompanyStore{}
			svc := newCompanyServiceTest(companyStore)

			_, err := svc.Search(context.Background(), "Acme", tt.inputLimit)
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if !companyStore.searchCalled {
				t.Fatal("expected company store to be called")
			}

			if companyStore.searchLimit != tt.expectedLimit {
				t.Errorf("expected limit %d, got %d", tt.expectedLimit, companyStore.searchLimit)
			}
		})
	}
}

func TestCompanyServiceSearchStoreError(t *testing.T) {
	storeErr := errors.New("database error")

	companyStore := &stubCompanyStore{
		searchErr: storeErr,
	}

	svc := newCompanyServiceTest(companyStore)

	_, err := svc.Search(context.Background(), "Acme", 10)

	if !errors.Is(err, storeErr) {
		t.Fatalf("expected store error, got %v", err)
	}

	if !companyStore.searchCalled {
		t.Error("expected company store to be called")
	}
}
