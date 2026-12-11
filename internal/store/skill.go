package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/lib/pq"
)

type SkillStore struct {
	db *sql.DB
}

func NewSkillStore(db *sql.DB) *SkillStore {
	return &SkillStore{db: db}
}

func (s *SkillStore) Upsert(ctx context.Context, skill *domain.Skill) error {
	if skill == nil {
		return fmt.Errorf("upsert skill: %w", domain.ErrBadRequest)
	}
	if skill.UserID <= 0 {
		return fmt.Errorf("upsert skill: invalid user id: %w", domain.ErrBadRequest)
	}

	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	err := s.db.QueryRowContext(ctx, `
		INSERT INTO skills (user_id, skills, language)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE
		SET skills = EXCLUDED.skills, language = EXCLUDED.language
		RETURNING id
	`, skill.UserID, pq.StringArray(skill.Skills), pq.StringArray(skill.Language)).
		Scan(&skill.ID)

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return domain.ErrConflict
		}
		return fmt.Errorf("upsert skill for user %d: %w", skill.UserID, err)
	}
	return nil
}

func (s *SkillStore) GetByUserID(ctx context.Context, userID int64) (*domain.Skill, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("get skill: invalid user id: %w", domain.ErrBadRequest)
	}

	ctx, cancel := context.WithTimeout(ctx, context_timeout_duration)
	defer cancel()

	var skill domain.Skill
	err := s.db.QueryRowContext(ctx, `
		SELECT id, user_id, skills, language
		FROM skills
		WHERE user_id = $1
	`, userID).Scan(&skill.ID, &skill.UserID, (*pq.StringArray)(&skill.Skills), (*pq.StringArray)(&skill.Language))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("get skill for user %d: %w", userID, domain.ErrNotFound)
		}
		return nil, fmt.Errorf("get skill for user %d: %w", userID, err)
	}
	return &skill, nil
}
