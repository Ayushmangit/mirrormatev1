package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/lib/pq"
)

type EducationStore struct {
	db *sql.DB
}

func NewEducationStore(db *sql.DB) *EducationStore {
	return &EducationStore{db: db}
}

func (s *EducationStore) Create(ctx context.Context, education *domain.Education) error {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	err := s.db.QueryRowContext(ctx, `
		INSERT INTO educations (user_id, institution, degree, field_of_study, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5::date, $6::date)
		RETURNING id
	`,
		education.UserID,
		education.Institution,
		education.Degree,
		education.FieldOfStudy,
		education.StartDate,
		education.EndDate,
	).Scan(&education.ID)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return domain.ErrConflict
		}
		return fmt.Errorf("create education for user %d: %w", education.UserID, err)
	}
	return nil
}

func (s *EducationStore) ListByUserID(ctx context.Context, userID int64) ([]domain.Education, error) {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, user_id, institution, degree, field_of_study,
		       to_char(start_date, 'YYYY-MM-DD'),
		       CASE WHEN end_date IS NULL THEN NULL ELSE to_char(end_date, 'YYYY-MM-DD') END
		FROM educations
		WHERE user_id = $1
		ORDER BY start_date DESC, id DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list educations for user %d: %w", userID, err)
	}
	defer rows.Close()

	educations := make([]domain.Education, 0)
	for rows.Next() {
		var education domain.Education
		var endDate sql.NullString
		if err := rows.Scan(
			&education.ID,
			&education.UserID,
			&education.Institution,
			&education.Degree,
			&education.FieldOfStudy,
			&education.StartDate,
			&endDate,
		); err != nil {
			return nil, fmt.Errorf("scan education for user %d: %w", userID, err)
		}
		if endDate.Valid {
			education.EndDate = &endDate.String
		}
		educations = append(educations, education)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate educations for user %d: %w", userID, err)
	}
	return educations, nil
}

func (s *EducationStore) Update(ctx context.Context, education *domain.Education) error {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	query := `
		UPDATE educations
		SET institution = $1,
		    degree = $2,
		    field_of_study = $3,
		    start_date = $4::date,
		    end_date = $5::date
		WHERE id = $6
		  AND user_id = $7
	`

	result, err := s.db.ExecContext(
		ctx,
		query,
		education.Institution,
		education.Degree,
		education.FieldOfStudy,
		education.StartDate,
		education.EndDate,
		education.ID,
		education.UserID,
	)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return domain.ErrConflict
		}

		return fmt.Errorf("update education: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrNotFound
	}

	return nil
}
