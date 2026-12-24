package store

import (
	"context"
	"database/sql"
	"fmt"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

type CompanyStore struct {
	db *sql.DB
}

func NewCompanyStore(db *sql.DB) *CompanyStore {
	return &CompanyStore{db: db}
}

func (s *CompanyStore) Create(ctx context.Context, company *domain.Company) error {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	err := s.db.QueryRowContext(ctx, `
		INSERT INTO companies (
			name, website, industry, company_size,
			headquarters, description, logo_url
		)
		VALUES (
			$1, NULLIF($2, ''), NULLIF($3, ''),
			NULLIF($4, ''), NULLIF($5, ''),
			NULLIF($6, ''), NULLIF($7, '')
		)
		RETURNING id,created_at,updated_at
	`,
		company.Name,
		company.Website,
		company.Industry,
		company.CompanySize,
		company.Headquarters,
		company.Description,
		company.LogoURL,
	).Scan(
		&company.ID,
		&company.CreatedAt,
		&company.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create company %q: %w", company.Name, err)
	}

	return nil
}

func (s *CompanyStore) GetByID(ctx context.Context, companyID int64) (*domain.Company, error) {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	var company domain.Company

	err := s.db.QueryRowContext(ctx, `
		SELECT id, name,
		       COALESCE(website, ''),
		       COALESCE(industry, ''),
		       COALESCE(company_size, ''),
		       COALESCE(headquarters, ''),
		       COALESCE(description, ''),
		       COALESCE(logo_url, ''),
			   created_at,
			   updated_at
		FROM companies
		WHERE id = $1
	`, companyID).Scan(
		&company.ID,
		&company.Name,
		&company.Website,
		&company.Industry,
		&company.CompanySize,
		&company.Headquarters,
		&company.Description,
		&company.LogoURL,
		&company.CreatedAt,
		&company.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("get company %d: %w", companyID, err)
	}

	return &company, nil
}

func (s *CompanyStore) Search(ctx context.Context, query string, limit int) ([]domain.Company, error) {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name,
		       COALESCE(website, ''),
		       COALESCE(industry, ''),
		       COALESCE(company_size, ''),
		       COALESCE(headquarters, ''),
		       COALESCE(description, ''),
		       COALESCE(logo_url, ''),
			   created_at,
			   updated_at
		FROM companies
		WHERE name ILIKE '%' || $1 || '%'
		ORDER BY name ASC, id ASC
		LIMIT $2
	`, query, limit)
	if err != nil {
		return nil, fmt.Errorf("search companies: %w", err)
	}
	defer rows.Close()

	companies := make([]domain.Company, 0)

	for rows.Next() {
		var company domain.Company

		if err := rows.Scan(
			&company.ID,
			&company.Name,
			&company.Website,
			&company.Industry,
			&company.CompanySize,
			&company.Headquarters,
			&company.Description,
			&company.LogoURL,
			&company.CreatedAt,
			&company.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan company: %w", err)
		}

		companies = append(companies, company)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate companies: %w", err)
	}

	return companies, nil
}

func (s *CompanyStore) Update(ctx context.Context, company *domain.Company) error {
	// TODO:
	return nil
}
