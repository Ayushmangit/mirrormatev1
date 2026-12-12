package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
)

func isValidEmploymentType(employmentType string) bool {
	switch employmentType {
	case "full_time",
		"part_time",
		"self_employed",
		"freelance",
		"internship",
		"contract",
		"apprenticeship":
		return true
	default:
		return false
	}
}

type EmploymentService struct {
	store store.Storage
}

func NewEmploymentService(storage store.Storage) *EmploymentService {
	return &EmploymentService{store: storage}
}

func (s *EmploymentService) Create(
	ctx context.Context,
	userID int64,
	payload domain.CreateEmploymentPayload,
) (*domain.Employment, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("create employment: invalid user id: %w", domain.ErrBadRequest)
	}

	if payload.CompanyID <= 0 {
		return nil, fmt.Errorf("create employment: invalid company id: %w", domain.ErrBadRequest)
	}

	employmentType := strings.TrimSpace(payload.EmploymentType)
	if !isValidEmploymentType(employmentType) {
		return nil, fmt.Errorf("create employment: invalid employment type: %w", domain.ErrBadRequest)
	}

	jobTitle := strings.TrimSpace(payload.JobTitle)
	if jobTitle == "" {
		return nil, fmt.Errorf("create employment: job title is required: %w", domain.ErrBadRequest)
	}

	startDate, err := time.Parse("2006-01-02", payload.StartDate)
	if err != nil {
		return nil, fmt.Errorf("create employment: invalid start date: %w", domain.ErrBadRequest)
	}

	if payload.EndDate != nil {
		endDate, err := time.Parse("2006-01-02", *payload.EndDate)
		if err != nil || endDate.Before(startDate) {
			return nil, fmt.Errorf("create employment: invalid end date: %w", domain.ErrBadRequest)
		}
	}

	company, err := s.store.Company.GetByID(ctx, payload.CompanyID)
	if err != nil {
		return nil, err
	}

	employment := &domain.Employment{
		UserID:         userID,
		CompanyID:      payload.CompanyID,
		JobTitle:       jobTitle,
		EmploymentType: employmentType,
		Location:       strings.TrimSpace(payload.Location),
		StartDate:      payload.StartDate,
		EndDate:        payload.EndDate,
		Description:    strings.TrimSpace(payload.Description),
		Company:        *company,
	}

	if err := s.store.Employment.Create(ctx, employment); err != nil {
		return nil, err
	}

	return employment, nil
}

func (s *EmploymentService) List(
	ctx context.Context,
	userID int64,
) ([]domain.Employment, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("list employments: invalid user id: %w", domain.ErrBadRequest)
	}

	return s.store.Employment.ListByUserID(ctx, userID)
}

func (s *EmploymentService) Get(
	ctx context.Context,
	employmentID int64,
	userID int64,
) (*domain.Employment, error) {
	if employmentID <= 0 || userID <= 0 {
		return nil, fmt.Errorf("get employment: invalid id: %w", domain.ErrBadRequest)
	}

	return s.store.Employment.GetByID(ctx, employmentID, userID)
}

func (s *EmploymentService) Update(
	ctx context.Context,
	employmentID int64,
	userID int64,
	payload domain.CreateEmploymentPayload,
) (*domain.Employment, error) {
	if employmentID <= 0 || userID <= 0 {
		return nil, fmt.Errorf("update employment: invalid id: %w", domain.ErrBadRequest)
	}

	if payload.CompanyID <= 0 {
		return nil, fmt.Errorf("update employment: invalid company id: %w", domain.ErrBadRequest)
	}

	employmentType := strings.TrimSpace(payload.EmploymentType)
	if !isValidEmploymentType(employmentType) {
		return nil, fmt.Errorf("update employment: invalid employment type: %w", domain.ErrBadRequest)
	}

	jobTitle := strings.TrimSpace(payload.JobTitle)
	if jobTitle == "" {
		return nil, fmt.Errorf("update employment: job title is required: %w", domain.ErrBadRequest)
	}

	startDate, err := time.Parse("2006-01-02", payload.StartDate)
	if err != nil {
		return nil, fmt.Errorf("update employment: invalid start date: %w", domain.ErrBadRequest)
	}

	if payload.EndDate != nil {
		endDate, err := time.Parse("2006-01-02", *payload.EndDate)
		if err != nil || endDate.Before(startDate) {
			return nil, fmt.Errorf("update employment: invalid end date: %w", domain.ErrBadRequest)
		}
	}

	company, err := s.store.Company.GetByID(ctx, payload.CompanyID)
	if err != nil {
		return nil, err
	}

	employment := &domain.Employment{
		ID:             employmentID,
		UserID:         userID,
		CompanyID:      payload.CompanyID,
		JobTitle:       jobTitle,
		EmploymentType: employmentType,
		Location:       strings.TrimSpace(payload.Location),
		StartDate:      payload.StartDate,
		EndDate:        payload.EndDate,
		Description:    strings.TrimSpace(payload.Description),
		Company:        *company,
	}

	if err := s.store.Employment.Update(ctx, employment); err != nil {
		return nil, err
	}

	return s.store.Employment.GetByID(ctx, employmentID, userID)
}

func (s *EmploymentService) Delete(
	ctx context.Context,
	employmentID int64,
	userID int64,
) error {
	if employmentID <= 0 || userID <= 0 {
		return fmt.Errorf("delete employment: invalid id: %w", domain.ErrBadRequest)
	}

	return s.store.Employment.Delete(ctx, employmentID, userID)
}
