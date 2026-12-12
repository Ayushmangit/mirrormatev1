package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

func validEmploymentJSON() string {
	return `{
		"company_id": 10,
		"job_title": "Software Engineer",
		"employment_type": "full_time",
		"location": "Bangalore",
		"start_date": "2024-01-01",
		"description": "Backend development"
	}`
}

func TestCreateEmploymentHandler(t *testing.T) {
	t.Run("creates employment", func(t *testing.T) {
		stub := &stubEmploymentService{
			createFn: func(_ context.Context, userID int64, payload domain.CreateEmploymentPayload) (*domain.Employment, error) {
				return &domain.Employment{
					ID:             1,
					UserID:         userID,
					CompanyID:      payload.CompanyID,
					JobTitle:       payload.JobTitle,
					EmploymentType: payload.EmploymentType,
					StartDate:      payload.StartDate,
				}, nil
			},
		}

		app, tok := newTestApp(t, nil)
		app.service.Employment = stub

		req := httptest.NewRequest(http.MethodPost, "/v1/employments", strings.NewReader(validEmploymentJSON()))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+tok)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusCreated, rec.Body.String())
		}

		if !stub.createCalled {
			t.Fatal("expected employment service to be called")
		}

		if stub.userID != 42 {
			t.Errorf("userID = %d, want 42", stub.userID)
		}

		var body struct {
			Data struct {
				Employment domain.Employment `json:"employment"`
			} `json:"data"`
		}

		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}

		if body.Data.Employment.ID != 1 {
			t.Errorf("employment ID = %d, want 1", body.Data.Employment.ID)
		}
	})

	t.Run("requires authentication", func(t *testing.T) {
		app, _ := newTestApp(t, nil)
		stub := &stubEmploymentService{}
		app.service.Employment = stub

		req := httptest.NewRequest(http.MethodPost, "/v1/employments", strings.NewReader(validEmploymentJSON()))
		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}

		if stub.createCalled {
			t.Fatal("service should not be called without authentication")
		}
	})

	t.Run("rejects invalid JSON", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Employment = &stubEmploymentService{}

		req := httptest.NewRequest(http.MethodPost, "/v1/employments", strings.NewReader(`{"job_title":`))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("rejects invalid payload", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		stub := &stubEmploymentService{}
		app.service.Employment = stub

		req := httptest.NewRequest(http.MethodPost, "/v1/employments", strings.NewReader(`{"job_title":""}`))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}

		if stub.createCalled {
			t.Fatal("service should not be called for invalid payload")
		}
	})

	t.Run("maps bad request to 400", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Employment = &stubEmploymentService{
			createFn: func(context.Context, int64, domain.CreateEmploymentPayload) (*domain.Employment, error) {
				return nil, domain.ErrBadRequest
			},
		}

		req := httptest.NewRequest(http.MethodPost, "/v1/employments", strings.NewReader(validEmploymentJSON()))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("maps not found to 404", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Employment = &stubEmploymentService{
			createFn: func(context.Context, int64, domain.CreateEmploymentPayload) (*domain.Employment, error) {
				return nil, domain.ErrNotFound
			},
		}

		req := httptest.NewRequest(http.MethodPost, "/v1/employments", strings.NewReader(validEmploymentJSON()))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("maps internal error to 500", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Employment = &stubEmploymentService{
			createFn: func(context.Context, int64, domain.CreateEmploymentPayload) (*domain.Employment, error) {
				return nil, errors.New("database unavailable")
			},
		}

		req := httptest.NewRequest(http.MethodPost, "/v1/employments", strings.NewReader(validEmploymentJSON()))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}

func TestGetEmploymentHandler(t *testing.T) {
	t.Run("returns employment", func(t *testing.T) {
		stub := &stubEmploymentService{
			getFn: func(_ context.Context, employmentID, userID int64) (*domain.Employment, error) {
				return &domain.Employment{
					ID:     employmentID,
					UserID: userID,
				}, nil
			},
		}

		app, tok := newTestApp(t, nil)
		app.service.Employment = stub

		req := httptest.NewRequest(http.MethodGet, "/v1/employments/15", nil)
		req.Header.Set("Authorization", "Bearer "+tok)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}

		if !stub.getCalled {
			t.Fatal("expected employment service to be called")
		}

		if stub.employmentID != 15 || stub.userID != 42 {
			t.Errorf("service args = (%d, %d), want (15, 42)", stub.employmentID, stub.userID)
		}
	})

	t.Run("requires authentication", func(t *testing.T) {
		app, _ := newTestApp(t, nil)
		stub := &stubEmploymentService{}
		app.service.Employment = stub

		req := httptest.NewRequest(http.MethodGet, "/v1/employments/15", nil)
		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("rejects invalid ID", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		stub := &stubEmploymentService{}
		app.service.Employment = stub

		req := httptest.NewRequest(http.MethodGet, "/v1/employments/0", nil)
		req.Header.Set("Authorization", "Bearer "+tok)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}

		if stub.getCalled {
			t.Fatal("service should not be called for invalid ID")
		}
	})

	t.Run("maps not found to 404", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Employment = &stubEmploymentService{
			getFn: func(context.Context, int64, int64) (*domain.Employment, error) {
				return nil, domain.ErrNotFound
			},
		}

		req := httptest.NewRequest(http.MethodGet, "/v1/employments/15", nil)
		req.Header.Set("Authorization", "Bearer "+tok)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("maps internal error to 500", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Employment = &stubEmploymentService{
			getFn: func(context.Context, int64, int64) (*domain.Employment, error) {
				return nil, errors.New("database unavailable")
			},
		}

		req := httptest.NewRequest(http.MethodGet, "/v1/employments/15", nil)
		req.Header.Set("Authorization", "Bearer "+tok)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}

func TestUpdateEmploymentHandler(t *testing.T) {
	t.Run("updates employment", func(t *testing.T) {
		stub := &stubEmploymentService{
			updateFn: func(_ context.Context, employmentID, userID int64, payload domain.CreateEmploymentPayload) (*domain.Employment, error) {
				return &domain.Employment{
					ID:        employmentID,
					UserID:    userID,
					JobTitle:  payload.JobTitle,
					StartDate: payload.StartDate,
				}, nil
			},
		}

		app, tok := newTestApp(t, nil)
		app.service.Employment = stub

		req := httptest.NewRequest(http.MethodPut, "/v1/employments/15", strings.NewReader(validEmploymentJSON()))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}

		if !stub.updateCalled {
			t.Fatal("expected employment service to be called")
		}

		if stub.employmentID != 15 || stub.userID != 42 {
			t.Errorf("service args = (%d, %d), want (15, 42)", stub.employmentID, stub.userID)
		}
	})

	t.Run("requires authentication", func(t *testing.T) {
		app, _ := newTestApp(t, nil)
		stub := &stubEmploymentService{}
		app.service.Employment = stub

		req := httptest.NewRequest(http.MethodPut, "/v1/employments/15", strings.NewReader(validEmploymentJSON()))
		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("rejects invalid ID", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		stub := &stubEmploymentService{}
		app.service.Employment = stub

		req := httptest.NewRequest(http.MethodPut, "/v1/employments/abc", strings.NewReader(validEmploymentJSON()))
		req.Header.Set("Authorization", "Bearer "+tok)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}

		if stub.updateCalled {
			t.Fatal("service should not be called for invalid ID")
		}
	})

	t.Run("rejects invalid payload", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		stub := &stubEmploymentService{}
		app.service.Employment = stub

		req := httptest.NewRequest(http.MethodPut, "/v1/employments/15", strings.NewReader(`{"job_title":""}`))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}

		if stub.updateCalled {
			t.Fatal("service should not be called for invalid payload")
		}
	})

	t.Run("maps bad request to 400", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Employment = &stubEmploymentService{
			updateFn: func(context.Context, int64, int64, domain.CreateEmploymentPayload) (*domain.Employment, error) {
				return nil, domain.ErrBadRequest
			},
		}

		req := httptest.NewRequest(http.MethodPut, "/v1/employments/15", strings.NewReader(validEmploymentJSON()))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("maps not found to 404", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Employment = &stubEmploymentService{
			updateFn: func(context.Context, int64, int64, domain.CreateEmploymentPayload) (*domain.Employment, error) {
				return nil, domain.ErrNotFound
			},
		}

		req := httptest.NewRequest(http.MethodPut, "/v1/employments/15", strings.NewReader(validEmploymentJSON()))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("maps internal error to 500", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Employment = &stubEmploymentService{
			updateFn: func(context.Context, int64, int64, domain.CreateEmploymentPayload) (*domain.Employment, error) {
				return nil, errors.New("database unavailable")
			},
		}

		req := httptest.NewRequest(http.MethodPut, "/v1/employments/15", strings.NewReader(validEmploymentJSON()))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}

func TestDeleteEmploymentHandler(t *testing.T) {
	t.Run("deletes employment", func(t *testing.T) {
		stub := &stubEmploymentService{
			deleteFn: func(context.Context, int64, int64) error {
				return nil
			},
		}

		app, tok := newTestApp(t, nil)
		app.service.Employment = stub

		req := httptest.NewRequest(http.MethodDelete, "/v1/employments/15", nil)
		req.Header.Set("Authorization", "Bearer "+tok)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}

		if !stub.deleteCalled {
			t.Fatal("expected employment service to be called")
		}

		if stub.employmentID != 15 || stub.userID != 42 {
			t.Errorf("service args = (%d, %d), want (15, 42)", stub.employmentID, stub.userID)
		}
	})

	t.Run("requires authentication", func(t *testing.T) {
		app, _ := newTestApp(t, nil)
		stub := &stubEmploymentService{}
		app.service.Employment = stub

		req := httptest.NewRequest(http.MethodDelete, "/v1/employments/15", nil)
		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("rejects invalid ID", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		stub := &stubEmploymentService{}
		app.service.Employment = stub

		req := httptest.NewRequest(http.MethodDelete, "/v1/employments/0", nil)
		req.Header.Set("Authorization", "Bearer "+tok)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}

		if stub.deleteCalled {
			t.Fatal("service should not be called for invalid ID")
		}
	})

	t.Run("maps bad request to 400", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Employment = &stubEmploymentService{
			deleteFn: func(context.Context, int64, int64) error {
				return domain.ErrBadRequest
			},
		}

		req := httptest.NewRequest(http.MethodDelete, "/v1/employments/15", nil)
		req.Header.Set("Authorization", "Bearer "+tok)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("maps not found to 404", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Employment = &stubEmploymentService{
			deleteFn: func(context.Context, int64, int64) error {
				return domain.ErrNotFound
			},
		}

		req := httptest.NewRequest(http.MethodDelete, "/v1/employments/15", nil)
		req.Header.Set("Authorization", "Bearer "+tok)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("maps internal error to 500", func(t *testing.T) {
		app, tok := newTestApp(t, nil)
		app.service.Employment = &stubEmploymentService{
			deleteFn: func(context.Context, int64, int64) error {
				return errors.New("database unavailable")
			},
		}

		req := httptest.NewRequest(http.MethodDelete, "/v1/employments/15", nil)
		req.Header.Set("Authorization", "Bearer "+tok)

		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}

func TestListEmploymentsHandler(t *testing.T) {
	t.Run("returns employment history", func(t *testing.T) {
		stub := &stubEmploymentService{
			result: []domain.Employment{
				{
					ID:        1,
					UserID:    42,
					CompanyID: 10,
					JobTitle:  "Software Engineer",
					StartDate: "2024-01-01",
				},
			},
		}

		app, _ := newTestApp(t, nil)
		app.service.Employment = stub

		req := httptest.NewRequest(http.MethodGet, "/v1/users/tester/employments", nil)
		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}

		if !stub.listCalled {
			t.Fatal("expected employment service to be called")
		}

		if stub.userID != 42 {
			t.Errorf("userID = %d, want 42", stub.userID)
		}

		var body struct {
			Data struct {
				Employments []domain.Employment `json:"employments"`
			} `json:"data"`
		}

		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}

		if len(body.Data.Employments) != 1 {
			t.Fatalf("employment count = %d, want 1", len(body.Data.Employments))
		}

		if body.Data.Employments[0].JobTitle != "Software Engineer" {
			t.Errorf("job title = %q, want Software Engineer", body.Data.Employments[0].JobTitle)
		}
	})

	t.Run("returns 404 for unknown user", func(t *testing.T) {
		app, _ := newTestApp(t, nil)
		app.service.User = stubSearchUserService{
			getByHandleFn: func(context.Context, string) (*domain.User, error) {
				return nil, domain.ErrNotFound
			},
		}

		stub := &stubEmploymentService{}
		app.service.Employment = stub

		req := httptest.NewRequest(http.MethodGet, "/v1/users/unknown/employments", nil)
		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}

		if stub.listCalled {
			t.Fatal("employment service should not be called for unknown user")
		}
	})

	t.Run("maps user lookup error to 500", func(t *testing.T) {
		app, _ := newTestApp(t, nil)
		app.service.User = stubSearchUserService{
			getByHandleFn: func(context.Context, string) (*domain.User, error) {
				return nil, errors.New("database unavailable")
			},
		}

		app.service.Employment = &stubEmploymentService{}

		req := httptest.NewRequest(http.MethodGet, "/v1/users/tester/employments", nil)
		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("maps employment service error to 500", func(t *testing.T) {
		app, _ := newTestApp(t, nil)
		app.service.Employment = &stubEmploymentService{
			err: errors.New("database unavailable"),
		}

		req := httptest.NewRequest(http.MethodGet, "/v1/users/tester/employments", nil)
		rec := httptest.NewRecorder()
		app.mount().ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}
