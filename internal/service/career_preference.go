package service

import (
	"context"
	"errors"
	"strings"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
)

type CareerPreferenceService struct {
	store store.Storage
}

func NewCareerPreferenceService(store store.Storage) *CareerPreferenceService {
	return &CareerPreferenceService{
		store: store,
	}
}

func (s *CareerPreferenceService) GetByUserID(ctx context.Context, userID int64) (*domain.CareerPreference, error) {
	return s.store.CareerPreference.GetByUserID(ctx, userID)
}

func (s *CareerPreferenceService) Save(ctx context.Context, preference *domain.CareerPreference) error {
	preference.LookingFor = normalizeValues(preference.LookingFor)
	preference.PreferredLocation = normalizeValues(preference.PreferredLocation)
	preference.AvailabilityToWork = strings.TrimSpace(preference.AvailabilityToWork)

	existing, err := s.store.CareerPreference.GetByUserID(ctx, preference.UserID)
	if err != nil {
		if !errors.Is(err, domain.ErrNotFound) {
			return err
		}

		err = s.store.CareerPreference.Create(ctx, preference)
		if errors.Is(err, domain.ErrConflict) {
			return s.store.CareerPreference.Update(ctx, preference)
		}

		return err
	}

	preference.ID = existing.ID
	return s.store.CareerPreference.Update(ctx, preference)
}

func normalizeValues(values []string) []string {
	normalized := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))

	for _, value := range values {
		value = strings.TrimSpace(value)
		value = strings.ToLower(value)

		if value == "" {
			continue
		}

		if _, exists := seen[value]; exists {
			continue
		}

		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}

	return normalized
}
