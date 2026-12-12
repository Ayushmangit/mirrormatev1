package service

import (
	"context"
	"errors"
	"testing"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
)

type stubEducationStore struct {
	called    bool
	education *domain.Education
	err       error
}

func (s *stubEducationStore) Create(_ context.Context, education *domain.Education) error {
	s.called = true
	s.education = education
	return s.err
}

func (s *stubEducationStore) ListByUserID(context.Context, int64) ([]domain.Education, error) {
	return nil, nil
}

func TestEducationServiceCreate(t *testing.T) {
	t.Run("trims fields and propagates duplicate conflict", func(t *testing.T) {
		stub := &stubEducationStore{err: domain.ErrConflict}
		svc := NewEducationService(store.Storage{Education: stub})
		endDate := "2024-06-30"

		_, err := svc.Create(context.Background(), 42, domain.CreateEducationPayload{
			Institution:  "  Example University ",
			Degree:       " BSc ",
			FieldOfStudy: " Computer Science  ",
			StartDate:    "2020-09-01",
			EndDate:      &endDate,
		})
		if !errors.Is(err, domain.ErrConflict) {
			t.Fatalf("Create() error = %v, want %v", err, domain.ErrConflict)
		}
		if !stub.called {
			t.Fatal("expected education store to be called")
		}
		if stub.education.Institution != "Example University" ||
			stub.education.Degree != "BSc" ||
			stub.education.FieldOfStudy != "Computer Science" {
			t.Errorf("stored education fields were not trimmed: %+v", stub.education)
		}
	})

	tests := []struct {
		name    string
		userID  int64
		payload domain.CreateEducationPayload
	}{
		{
			name:   "rejects invalid user id",
			userID: 0,
			payload: domain.CreateEducationPayload{
				Institution: "Example University", Degree: "BSc", FieldOfStudy: "Computer Science",
				StartDate: "2020-09-01",
			},
		},
		{
			name:   "rejects invalid start date",
			userID: 42,
			payload: domain.CreateEducationPayload{
				Institution: "Example University", Degree: "BSc", FieldOfStudy: "Computer Science",
				StartDate: "not-a-date",
			},
		},
		{
			name:   "rejects end date before start date",
			userID: 42,
			payload: domain.CreateEducationPayload{
				Institution: "Example University", Degree: "BSc", FieldOfStudy: "Computer Science",
				StartDate: "2020-09-01", EndDate: stringPointer("2020-08-31"),
			},
		},
		{
			name:   "rejects blank institution",
			userID: 42,
			payload: domain.CreateEducationPayload{
				Institution: "  ", Degree: "BSc", FieldOfStudy: "Computer Science",
				StartDate: "2020-09-01",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := &stubEducationStore{}
			svc := NewEducationService(store.Storage{Education: stub})

			_, err := svc.Create(context.Background(), tt.userID, tt.payload)
			if !errors.Is(err, domain.ErrBadRequest) {
				t.Fatalf("Create() error = %v, want %v", err, domain.ErrBadRequest)
			}
			if stub.called {
				t.Fatal("expected invalid education to be rejected before storage")
			}
		})
	}
}

func stringPointer(value string) *string {
	return &value
}
