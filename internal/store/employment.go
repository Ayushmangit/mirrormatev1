package store

import (
	"context"
	"database/sql"
	"fmt"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

type EmploymentStore struct {
	db *sql.DB
}

func NewEmploymentStore(db *sql.DB) *EmploymentStore {
	return &EmploymentStore{db: db}
}

func (s *EmploymentStore) Create(ctx context.Context, employment *domain.Employment) error {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	err := s.db.QueryRowContext(ctx, `
		INSERT INTO employments (
			user_id, company_id, job_title, employment_type,
			location, start_date, end_date, description
		)
		VALUES (
			$1, $2, $3, $4, NULLIF($5, ''),
			$6::date, $7::date, NULLIF($8, '')
		)
		RETURNING id, created_at, updated_at
	`,
		employment.UserID,
		employment.CompanyID,
		employment.JobTitle,
		employment.EmploymentType,
		employment.Location,
		employment.StartDate,
		employment.EndDate,
		employment.Description,
	).Scan(
		&employment.ID,
		&employment.CreatedAt,
		&employment.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create employment for user %d: %w", employment.UserID, err)
	}

	return nil
}

func (s *EmploymentStore) GetByID(ctx context.Context, employmentID, userID int64) (*domain.Employment, error) {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	var employment domain.Employment
	var endDate sql.NullString

	err := s.db.QueryRowContext(ctx, `
		SELECT
			e.id,
			e.user_id,
			e.company_id,
			e.job_title,
			e.employment_type,
			COALESCE(e.location, ''),
			to_char(e.start_date, 'YYYY-MM-DD'),
			CASE
				WHEN e.end_date IS NULL THEN NULL
				ELSE to_char(e.end_date, 'YYYY-MM-DD')
			END,
			COALESCE(e.description, ''),
			e.created_at,
			e.updated_at,

			c.id,
			c.name,
			COALESCE(c.website, ''),
			COALESCE(c.industry, ''),
			COALESCE(c.company_size, ''),
			COALESCE(c.headquarters, ''),
			COALESCE(c.description, ''),
			COALESCE(c.logo_url, ''),
			c.created_at,
			c.updated_at

		FROM employments e
		JOIN companies c ON c.id = e.company_id
		WHERE e.id = $1 AND e.user_id = $2
	`, employmentID, userID).Scan(
		&employment.ID,
		&employment.UserID,
		&employment.CompanyID,
		&employment.JobTitle,
		&employment.EmploymentType,
		&employment.Location,
		&employment.StartDate,
		&endDate,
		&employment.Description,
		&employment.CreatedAt,
		&employment.UpdatedAt,

		&employment.Company.ID,
		&employment.Company.Name,
		&employment.Company.Website,
		&employment.Company.Industry,
		&employment.Company.CompanySize,
		&employment.Company.Headquarters,
		&employment.Company.Description,
		&employment.Company.LogoURL,
		&employment.Company.CreatedAt,
		&employment.Company.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf(
			"get employment %d for user %d: %w",
			employmentID,
			userID,
			err,
		)
	}

	if endDate.Valid {
		employment.EndDate = &endDate.String
	}

	return &employment, nil
}

func (s *EmploymentStore) ListByUserID(ctx context.Context, userID int64) ([]domain.Employment, error) {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	rows, err := s.db.QueryContext(ctx, `
	SELECT
    e.id,
    e.user_id,
    e.company_id,
    e.job_title,
    e.employment_type,
    COALESCE(e.location, ''),
    to_char(e.start_date, 'YYYY-MM-DD'),
    CASE
        WHEN e.end_date IS NULL THEN NULL
        ELSE to_char(e.end_date, 'YYYY-MM-DD')
    END,
    COALESCE(e.description, ''),
    e.created_at,
    e.updated_at,

    c.id,
    c.name,
    COALESCE(c.website, ''),
    COALESCE(c.industry, ''),
    COALESCE(c.company_size, ''),
    COALESCE(c.headquarters, ''),
    COALESCE(c.description, ''),
    COALESCE(c.logo_url, ''),
    c.created_at,
    c.updated_at

FROM employments e
JOIN companies c ON c.id = e.company_id
WHERE e.user_id = $1
ORDER BY e.start_date DESC, e.id DESC	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list employments for user %d: %w", userID, err)
	}
	defer rows.Close()

	employments := make([]domain.Employment, 0)

	for rows.Next() {
		var employment domain.Employment
		var endDate sql.NullString

		if err := rows.Scan(
			&employment.ID,
			&employment.UserID,
			&employment.CompanyID,
			&employment.JobTitle,
			&employment.EmploymentType,
			&employment.Location,
			&employment.StartDate,
			&endDate,
			&employment.Description,
			&employment.CreatedAt,
			&employment.UpdatedAt,

			&employment.Company.ID,
			&employment.Company.Name,
			&employment.Company.Website,
			&employment.Company.Industry,
			&employment.Company.CompanySize,
			&employment.Company.Headquarters,
			&employment.Company.Description,
			&employment.Company.LogoURL,
			&employment.Company.CreatedAt,
			&employment.Company.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan employment for user %d: %w", userID, err)
		}

		if endDate.Valid {
			employment.EndDate = &endDate.String
		}

		employments = append(employments, employment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate employments for user %d: %w", userID, err)
	}

	return employments, nil
}

func (s *EmploymentStore) Update(ctx context.Context, employment *domain.Employment) error {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	result, err := s.db.ExecContext(ctx, `
		UPDATE employments
		SET company_id = $1,
		    job_title = $2,
		    employment_type = $3,
		    location = NULLIF($4, ''),
		    start_date = $5::date,
		    end_date = $6::date,
		    description = NULLIF($7, ''),
		    updated_at = NOW()
		WHERE id = $8 AND user_id = $9
	`,
		employment.CompanyID,
		employment.JobTitle,
		employment.EmploymentType,
		employment.Location,
		employment.StartDate,
		employment.EndDate,
		employment.Description,
		employment.ID,
		employment.UserID,
	)
	if err != nil {
		return fmt.Errorf("update employment %d for user %d: %w", employment.ID, employment.UserID, err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get affected rows for employment update: %w", err)
	}

	if affected == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (s *EmploymentStore) Delete(ctx context.Context, employmentID, userID int64) error {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	result, err := s.db.ExecContext(ctx, `
		DELETE FROM employments
		WHERE id = $1 AND user_id = $2
	`, employmentID, userID)
	if err != nil {
		return fmt.Errorf("delete employment %d for user %d: %w", employmentID, userID, err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get affected rows for employment delete: %w", err)
	}

	if affected == 0 {
		return domain.ErrNotFound
	}

	return nil
}
