package store

import (
	"context"
	"database/sql"
	"errors"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/lib/pq"
)

type CareerPreferenceStore struct {
	db *sql.DB
}

func NewCareerPreferenceStore(db *sql.DB) *CareerPreferenceStore {
	return &CareerPreferenceStore{
		db: db,
	}
}

func (s *CareerPreferenceStore) Create(ctx context.Context, preference *domain.CareerPreference) error {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	q := `
		INSERT INTO user_career_preferences (
			user_id,
			looking_for,
			availability_to_work,
			preferred_location
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`

	err := s.db.QueryRowContext(
		ctx,
		q,
		preference.UserID,
		pq.Array(preference.LookingFor),
		preference.AvailabilityToWork,
		pq.Array(preference.PreferredLocation),
	).Scan(
		&preference.ID,
		&preference.CreatedAt,
		&preference.UpdatedAt,
	)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return domain.ErrConflict
		}
		return err
	}

	return nil
}

func (s *CareerPreferenceStore) GetByUserID(ctx context.Context, userID int64) (*domain.CareerPreference, error) {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	q := `
		SELECT
			id,
			user_id,
			looking_for,
			availability_to_work,
			preferred_location,
			created_at,
			updated_at
		FROM user_career_preferences
		WHERE user_id = $1
	`

	var preference domain.CareerPreference

	err := s.db.QueryRowContext(ctx, q, userID).Scan(
		&preference.ID,
		&preference.UserID,
		pq.Array(&preference.LookingFor),
		&preference.AvailabilityToWork,
		pq.Array(&preference.PreferredLocation),
		&preference.CreatedAt,
		&preference.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return &preference, nil
}

func (s *CareerPreferenceStore) Update(ctx context.Context, preference *domain.CareerPreference) error {
	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	q := `
		UPDATE user_career_preferences
		SET
			looking_for = $1,
			availability_to_work = $2,
			preferred_location = $3,
			updated_at = NOW()
		WHERE user_id = $4
		RETURNING id, created_at, updated_at
	`

	err := s.db.QueryRowContext(
		ctx,
		q,
		pq.Array(preference.LookingFor),
		preference.AvailabilityToWork,
		pq.Array(preference.PreferredLocation),
		preference.UserID,
	).Scan(
		&preference.ID,
		&preference.CreatedAt,
		&preference.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrNotFound
		}
		return err
	}

	return nil
}
