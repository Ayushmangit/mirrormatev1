package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
)

type EducationService struct {
	store store.Storage
}

func NewEducationService(storage store.Storage) *EducationService {
	return &EducationService{store: storage}
}

func (s *EducationService) Create(ctx context.Context, userID int64, payload domain.CreateEducationPayload) (*domain.Education, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("create education: invalid user id: %w", domain.ErrBadRequest)
	}

	startDate, err := time.Parse("2006-01-02", payload.StartDate)
	if err != nil {
		return nil, fmt.Errorf("create education: invalid start date: %w", domain.ErrBadRequest)
	}
	if payload.EndDate != nil {
		endDate, err := time.Parse("2006-01-02", *payload.EndDate)
		if err != nil || endDate.Before(startDate) {
			return nil, fmt.Errorf("create education: invalid end date: %w", domain.ErrBadRequest)
		}
	}
	if strings.TrimSpace(payload.Institution) == "" ||
		strings.TrimSpace(payload.Degree) == "" ||
		strings.TrimSpace(payload.FieldOfStudy) == "" {
		return nil, fmt.Errorf("create education: institution, degree, and field of study are required: %w", domain.ErrBadRequest)
	}

	education := &domain.Education{
		UserID:       userID,
		Institution:  strings.TrimSpace(payload.Institution),
		Degree:       strings.TrimSpace(payload.Degree),
		FieldOfStudy: strings.TrimSpace(payload.FieldOfStudy),
		StartDate:    payload.StartDate,
		EndDate:      payload.EndDate,
	}
	if err := s.store.Education.Create(ctx, education); err != nil {
		return nil, err
	}
	return education, nil
}

func (s *EducationService) List(ctx context.Context, userID int64) ([]domain.Education, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("list educations: invalid user id: %w", domain.ErrBadRequest)
	}
	return s.store.Education.ListByUserID(ctx, userID)
}

func (s *EducationService) Update(ctx context.Context, education *domain.Education) error {
	if education == nil {
		return errors.New("education cannot be nil")
	}

	if education.ID <= 0 {
		return errors.New("invalid education ID")
	}

	if education.UserID <= 0 {
		return errors.New("invalid user ID")
	}

	education.Institution = strings.TrimSpace(education.Institution)
	education.Degree = strings.TrimSpace(education.Degree)
	education.FieldOfStudy = strings.TrimSpace(education.FieldOfStudy)

	if education.Institution == "" {
		return errors.New("institution is required")
	}

	if education.Degree == "" {
		return errors.New("degree is required")
	}

	if education.FieldOfStudy == "" {
		return errors.New("field of study is required")
	}

	startDate, err := time.Parse("2006-01-02", education.StartDate)
	if err != nil {
		return errors.New("invalid start date")
	}

	if education.EndDate != nil {
		endDate, err := time.Parse("2006-01-02", *education.EndDate)
		if err != nil {
			return errors.New("invalid end date")
		}

		if endDate.Before(startDate) {
			return errors.New("end date cannot be before start date")
		}
	}

	return s.store.Education.Update(ctx, education)
}
