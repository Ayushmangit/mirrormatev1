package service

import (
	"context"
	"fmt"
	"strings"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
)

type CompanyService struct {
	store store.Storage
}

func NewCompanyService(storage store.Storage) *CompanyService {
	return &CompanyService{store: storage}
}

func (s *CompanyService) Create(
	ctx context.Context,
	payload domain.CreateCompanyPayload,
) (*domain.Company, error) {
	name := strings.TrimSpace(payload.Name)
	if name == "" {
		return nil, fmt.Errorf("create company: name is required: %w", domain.ErrBadRequest)
	}

	company := &domain.Company{
		Name:         name,
		Website:      strings.TrimSpace(payload.Website),
		Industry:     strings.TrimSpace(payload.Industry),
		CompanySize:  strings.TrimSpace(payload.CompanySize),
		Headquarters: strings.TrimSpace(payload.Headquarters),
		Description:  strings.TrimSpace(payload.Description),
		LogoURL:      strings.TrimSpace(payload.LogoURL),
	}

	if err := s.store.Company.Create(ctx, company); err != nil {
		return nil, err
	}

	return company, nil
}

func (s *CompanyService) Search(
	ctx context.Context,
	query string,
	limit int,
) ([]domain.Company, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("search companies: query is required: %w", domain.ErrBadRequest)
	}

	if limit <= 0 {
		limit = 10
	}

	if limit > 50 {
		limit = 50
	}

	return s.store.Company.Search(ctx, query, limit)
}
