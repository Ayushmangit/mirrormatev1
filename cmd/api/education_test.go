package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

type stubEducationService struct {
	createFn func(context.Context, int64, domain.CreateEducationPayload) (*domain.Education, error)
	listFn   func(context.Context, int64) ([]domain.Education, error)
}

func (s stubEducationService) Create(ctx context.Context, userID int64, payload domain.CreateEducationPayload) (*domain.Education, error) {
	return s.createFn(ctx, userID, payload)
}

func (s stubEducationService) List(ctx context.Context, userID int64) ([]domain.Education, error) {
	return s.listFn(ctx, userID)
}

func TestCreateEducationHandlerMapsDuplicateToConflict(t *testing.T) {
	app, token := newTestApp(t, nil)
	app.service.Education = stubEducationService{
		createFn: func(context.Context, int64, domain.CreateEducationPayload) (*domain.Education, error) {
			return nil, domain.ErrConflict
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/v1/education/", strings.NewReader(
		`{"institution":"Example University","degree":"BSc","field_of_study":"Computer Science","start_date":"2020-09-01"}`,
	))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	app.mount().ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusConflict, rec.Body.String())
	}
}

func TestCreateEducationHandlerRejectsInvalidDate(t *testing.T) {
	app, token := newTestApp(t, nil)
	createCalled := false
	app.service.Education = stubEducationService{
		createFn: func(context.Context, int64, domain.CreateEducationPayload) (*domain.Education, error) {
			createCalled = true
			return nil, errors.New("unexpected create call")
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/v1/education/", strings.NewReader(
		`{"institution":"Example University","degree":"BSc","field_of_study":"Computer Science","start_date":"not-a-date"}`,
	))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	app.mount().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	if createCalled {
		t.Fatal("expected invalid date to be rejected before calling the service")
	}
}
