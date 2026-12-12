package service

import (
	"context"
	"fmt"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
)

type SkillService struct {
	store store.Storage
}

func NewSkillService(storage store.Storage) *SkillService {
	return &SkillService{store: storage}
}

func (s *SkillService) Update(ctx context.Context, userID int64, payload domain.CreateSkillPayload) (*domain.Skill, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("upsert skill: invalid user id: %w", domain.ErrBadRequest)
	}
	skill := &domain.Skill{
		UserID:   userID,
		Skills:   payload.Skills,
		Language: payload.Language,
	}
	if skill.Skills == nil {
		skill.Skills = []string{}
	}
	if skill.Language == nil {
		skill.Language = []string{}
	}
	if err := s.store.Skill.Upsert(ctx, skill); err != nil {
		return nil, err
	}
	return skill, nil
}

func (s *SkillService) Get(ctx context.Context, userID int64) (*domain.Skill, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("get skill: invalid user id: %w", domain.ErrBadRequest)
	}
	return s.store.Skill.GetByUserID(ctx, userID)
}
