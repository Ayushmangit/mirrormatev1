package service

import (
	"context"
	"errors"
	"testing"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
)

// Company store stub

type stubEmploymentCompanyStore struct {
	company   *domain.Company
	err       error
	called    bool
	companyID int64
}

func (s *stubEmploymentCompanyStore) Create(ctx context.Context, company *domain.Company) error {
	return nil
}

func (s *stubEmploymentCompanyStore) GetByID(ctx context.Context, companyID int64) (*domain.Company, error) {
	s.called = true
	s.companyID = companyID

	if s.err != nil {
		return nil, s.err
	}

	return s.company, nil
}

func (s *stubEmploymentCompanyStore) Search(ctx context.Context, query string, limit int) ([]domain.Company, error) {
	return nil, nil
}

// Employment store stub

type stubEmploymentRecordStore struct {
	// Create
	created      *domain.Employment
	createErr    error
	createCalled bool

	// List
	listResult []domain.Employment
	listErr    error
	listCalled bool
	listUserID int64

	// Get
	getResult       *domain.Employment
	getErr          error
	getCalled       bool
	getEmploymentID int64
	getUserID       int64

	// Update
	updated      *domain.Employment
	updateErr    error
	updateCalled bool

	// Delete
	deleteErr          error
	deleteCalled       bool
	deleteEmploymentID int64
	deleteUserID       int64
}

func (s *stubEmploymentRecordStore) Create(ctx context.Context, employment *domain.Employment) error {
	s.createCalled = true
	s.created = employment

	if s.createErr != nil {
		return s.createErr
	}

	employment.ID = 1
	return nil
}

func (s *stubEmploymentRecordStore) GetByID(
	ctx context.Context,
	employmentID int64,
	userID int64,
) (*domain.Employment, error) {
	s.getCalled = true
	s.getEmploymentID = employmentID
	s.getUserID = userID

	if s.getErr != nil {
		return nil, s.getErr
	}

	return s.getResult, nil
}

func (s *stubEmploymentRecordStore) ListByUserID(ctx context.Context, userID int64) ([]domain.Employment, error) {
	s.listCalled = true
	s.listUserID = userID

	if s.listErr != nil {
		return nil, s.listErr
	}

	return s.listResult, nil
}

func (s *stubEmploymentRecordStore) Update(ctx context.Context, employment *domain.Employment) error {
	s.updateCalled = true
	s.updated = employment
	return s.updateErr
}

func (s *stubEmploymentRecordStore) Delete(ctx context.Context, employmentID, userID int64) error {
	s.deleteCalled = true
	s.deleteEmploymentID = employmentID
	s.deleteUserID = userID
	return s.deleteErr
}

// Test helpers

func newEmploymentServiceTest(
	companyStore *stubEmploymentCompanyStore,
	employmentStore *stubEmploymentRecordStore,
) *EmploymentService {
	storage := store.Storage{
		Company:    companyStore,
		Employment: employmentStore,
	}

	return NewEmploymentService(storage)
}

func validEmploymentPayload() domain.CreateEmploymentPayload {
	return domain.CreateEmploymentPayload{
		CompanyID:      10,
		JobTitle:       "Software Engineer",
		EmploymentType: "full_time",
		Location:       "Bangalore",
		StartDate:      "2024-01-01",
		Description:    "Backend development",
	}
}

// Create tests

func TestEmploymentServiceCreate(t *testing.T) {
	company := &domain.Company{
		ID:   10,
		Name: "Acme Inc.",
	}

	companyStore := &stubEmploymentCompanyStore{
		company: company,
	}
	employmentStore := &stubEmploymentRecordStore{}

	svc := newEmploymentServiceTest(companyStore, employmentStore)

	payload := validEmploymentPayload()
	payload.JobTitle = "  Software Engineer  "
	payload.Location = "  Bangalore  "
	payload.Description = "  Backend development  "

	result, err := svc.Create(context.Background(), 42, payload)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !companyStore.called {
		t.Fatal("expected company store to be called")
	}

	if companyStore.companyID != 10 {
		t.Errorf("expected company ID 10, got %d", companyStore.companyID)
	}

	if !employmentStore.createCalled {
		t.Fatal("expected employment store to be called")
	}

	if result.ID != 1 {
		t.Errorf("expected employment ID 1, got %d", result.ID)
	}

	if result.UserID != 42 {
		t.Errorf("expected user ID 42, got %d", result.UserID)
	}

	if result.JobTitle != "Software Engineer" {
		t.Errorf("expected trimmed job title, got %q", result.JobTitle)
	}

	if result.Location != "Bangalore" {
		t.Errorf("expected trimmed location, got %q", result.Location)
	}

	if result.Description != "Backend development" {
		t.Errorf("expected trimmed description, got %q", result.Description)
	}

	if result.Company.ID != company.ID {
		t.Errorf("expected company ID %d, got %d", company.ID, result.Company.ID)
	}
}

func TestEmploymentServiceCreateValidation(t *testing.T) {
	tests := []struct {
		name    string
		userID  int64
		payload domain.CreateEmploymentPayload
	}{
		{
			name:   "invalid user ID",
			userID: 0,
		},
		{
			name:   "negative user ID",
			userID: -1,
		},
		{
			name:   "empty job title",
			userID: 42,
			payload: domain.CreateEmploymentPayload{
				JobTitle: "   ",
			},
		},
		{
			name:   "invalid start date",
			userID: 42,
			payload: domain.CreateEmploymentPayload{
				JobTitle:  "Engineer",
				StartDate: "invalid",
			},
		},
		{
			name:   "invalid end date",
			userID: 42,
			payload: domain.CreateEmploymentPayload{
				JobTitle:  "Engineer",
				StartDate: "2024-01-01",
				EndDate:   stringPointer("invalid"),
			},
		},
		{
			name:   "end date before start date",
			userID: 42,
			payload: domain.CreateEmploymentPayload{
				JobTitle:  "Engineer",
				StartDate: "2024-02-01",
				EndDate:   stringPointer("2024-01-01"),
			},
		},
		{
			name:   "invalid company ID",
			userID: 42,
			payload: domain.CreateEmploymentPayload{
				CompanyID:      0,
				JobTitle:       "Engineer",
				StartDate:      "2024-01-01",
				EmploymentType: "full_time",
			},
		},
		{
			name:   "invalid employment type",
			userID: 42,
			payload: domain.CreateEmploymentPayload{
				CompanyID:      10,
				JobTitle:       "Engineer",
				StartDate:      "2024-01-01",
				EmploymentType: "invalid",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			companyStore := &stubEmploymentCompanyStore{
				company: &domain.Company{ID: 10, Name: "Acme"},
			}
			employmentStore := &stubEmploymentRecordStore{}

			svc := newEmploymentServiceTest(companyStore, employmentStore)

			_, err := svc.Create(context.Background(), tt.userID, tt.payload)

			if !errors.Is(err, domain.ErrBadRequest) {
				t.Fatalf("expected ErrBadRequest, got %v", err)
			}

			if companyStore.called {
				t.Error("company store should not be called for invalid input")
			}

			if employmentStore.createCalled {
				t.Error("employment store should not be called for invalid input")
			}
		})
	}
}

func TestEmploymentServiceCreateStoreErrors(t *testing.T) {
	storeErr := errors.New("database error")

	tests := []struct {
		name          string
		companyErr    error
		employmentErr error
	}{
		{
			name:       "company lookup error",
			companyErr: storeErr,
		},
		{
			name:          "employment creation error",
			employmentErr: storeErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			companyStore := &stubEmploymentCompanyStore{
				company: &domain.Company{ID: 10, Name: "Acme"},
				err:     tt.companyErr,
			}

			employmentStore := &stubEmploymentRecordStore{
				createErr: tt.employmentErr,
			}

			svc := newEmploymentServiceTest(companyStore, employmentStore)

			_, err := svc.Create(context.Background(), 42, validEmploymentPayload())

			if !errors.Is(err, storeErr) {
				t.Fatalf("expected store error, got %v", err)
			}

			if tt.companyErr != nil && employmentStore.createCalled {
				t.Error("employment store should not be called after company lookup fails")
			}

			if tt.employmentErr != nil && !employmentStore.createCalled {
				t.Error("expected employment store to be called")
			}
		})
	}
}

// List tests

func TestEmploymentServiceList(t *testing.T) {
	employments := []domain.Employment{
		{ID: 1, UserID: 42, JobTitle: "Software Engineer"},
		{ID: 2, UserID: 42, JobTitle: "Senior Engineer"},
	}

	employmentStore := &stubEmploymentRecordStore{
		listResult: employments,
	}

	svc := newEmploymentServiceTest(
		&stubEmploymentCompanyStore{},
		employmentStore,
	)

	result, err := svc.List(context.Background(), 42)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !employmentStore.listCalled {
		t.Fatal("expected employment store to be called")
	}

	if employmentStore.listUserID != 42 {
		t.Errorf("expected user ID 42, got %d", employmentStore.listUserID)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 employments, got %d", len(result))
	}
}

func TestEmploymentServiceListInvalidUserID(t *testing.T) {
	for _, userID := range []int64{0, -1} {
		t.Run("invalid user ID", func(t *testing.T) {
			employmentStore := &stubEmploymentRecordStore{}

			svc := newEmploymentServiceTest(
				&stubEmploymentCompanyStore{},
				employmentStore,
			)

			_, err := svc.List(context.Background(), userID)

			if !errors.Is(err, domain.ErrBadRequest) {
				t.Fatalf("expected ErrBadRequest, got %v", err)
			}

			if employmentStore.listCalled {
				t.Error("employment store should not be called")
			}
		})
	}
}

func TestEmploymentServiceListStoreError(t *testing.T) {
	storeErr := errors.New("database error")

	employmentStore := &stubEmploymentRecordStore{
		listErr: storeErr,
	}

	svc := newEmploymentServiceTest(
		&stubEmploymentCompanyStore{},
		employmentStore,
	)

	_, err := svc.List(context.Background(), 42)

	if !errors.Is(err, storeErr) {
		t.Fatalf("expected store error, got %v", err)
	}

	if !employmentStore.listCalled {
		t.Error("expected employment store to be called")
	}
}

// Get tests

func TestEmploymentServiceGet(t *testing.T) {
	employment := &domain.Employment{
		ID:       10,
		UserID:   42,
		JobTitle: "Software Engineer",
	}

	employmentStore := &stubEmploymentRecordStore{
		getResult: employment,
	}

	svc := newEmploymentServiceTest(
		&stubEmploymentCompanyStore{},
		employmentStore,
	)

	result, err := svc.Get(context.Background(), 10, 42)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !employmentStore.getCalled {
		t.Fatal("expected employment store to be called")
	}

	if employmentStore.getEmploymentID != 10 {
		t.Errorf("expected employment ID 10, got %d", employmentStore.getEmploymentID)
	}

	if employmentStore.getUserID != 42 {
		t.Errorf("expected user ID 42, got %d", employmentStore.getUserID)
	}

	if result.ID != employment.ID {
		t.Errorf("expected employment ID %d, got %d", employment.ID, result.ID)
	}
}

func TestEmploymentServiceGetInvalidIDs(t *testing.T) {
	tests := []struct {
		name         string
		employmentID int64
		userID       int64
	}{
		{
			name:         "invalid employment ID",
			employmentID: 0,
			userID:       42,
		},
		{
			name:         "negative employment ID",
			employmentID: -1,
			userID:       42,
		},
		{
			name:         "invalid user ID",
			employmentID: 10,
			userID:       0,
		},
		{
			name:         "negative user ID",
			employmentID: 10,
			userID:       -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			employmentStore := &stubEmploymentRecordStore{}

			svc := newEmploymentServiceTest(
				&stubEmploymentCompanyStore{},
				employmentStore,
			)

			_, err := svc.Get(context.Background(), tt.employmentID, tt.userID)

			if !errors.Is(err, domain.ErrBadRequest) {
				t.Fatalf("expected ErrBadRequest, got %v", err)
			}

			if employmentStore.getCalled {
				t.Error("employment store should not be called for invalid IDs")
			}
		})
	}
}

func TestEmploymentServiceGetStoreError(t *testing.T) {
	storeErr := errors.New("employment not found")

	employmentStore := &stubEmploymentRecordStore{
		getErr: storeErr,
	}

	svc := newEmploymentServiceTest(
		&stubEmploymentCompanyStore{},
		employmentStore,
	)

	_, err := svc.Get(context.Background(), 10, 42)

	if !errors.Is(err, storeErr) {
		t.Fatalf("expected store error, got %v", err)
	}
}

// Update tests

func TestEmploymentServiceUpdate(t *testing.T) {
	company := &domain.Company{
		ID:   20,
		Name: "New Company",
	}

	updatedEmployment := &domain.Employment{
		ID:        10,
		UserID:    42,
		CompanyID: 20,
		JobTitle:  "Senior Engineer",
		Company:   *company,
	}

	companyStore := &stubEmploymentCompanyStore{
		company: company,
	}

	employmentStore := &stubEmploymentRecordStore{
		getResult: updatedEmployment,
	}

	svc := newEmploymentServiceTest(companyStore, employmentStore)

	payload := validEmploymentPayload()
	payload.CompanyID = 20
	payload.JobTitle = "  Senior Engineer  "
	payload.Location = "  Hyderabad  "
	payload.Description = "  Leading backend development  "

	result, err := svc.Update(context.Background(), 10, 42, payload)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !companyStore.called {
		t.Fatal("expected company store to be called")
	}

	if companyStore.companyID != 20 {
		t.Errorf("expected company ID 20, got %d", companyStore.companyID)
	}

	if !employmentStore.updateCalled {
		t.Fatal("expected employment store Update to be called")
	}

	if employmentStore.updated.ID != 10 {
		t.Errorf("expected updated employment ID 10, got %d", employmentStore.updated.ID)
	}

	if employmentStore.updated.UserID != 42 {
		t.Errorf("expected updated user ID 42, got %d", employmentStore.updated.UserID)
	}

	if employmentStore.updated.JobTitle != "Senior Engineer" {
		t.Errorf("expected trimmed job title, got %q", employmentStore.updated.JobTitle)
	}

	if employmentStore.updated.Location != "Hyderabad" {
		t.Errorf("expected trimmed location, got %q", employmentStore.updated.Location)
	}

	if !employmentStore.getCalled {
		t.Fatal("expected GetByID to be called after update")
	}

	if employmentStore.getEmploymentID != 10 || employmentStore.getUserID != 42 {
		t.Errorf("unexpected GetByID arguments: employmentID=%d userID=%d",
			employmentStore.getEmploymentID, employmentStore.getUserID)
	}

	if result.ID != 10 {
		t.Errorf("expected returned employment ID 10, got %d", result.ID)
	}
}

func TestEmploymentServiceUpdateInvalidInput(t *testing.T) {
	tests := []struct {
		name         string
		employmentID int64
		userID       int64
		payload      domain.CreateEmploymentPayload
	}{
		{
			name:         "invalid employment ID",
			employmentID: 0,
			userID:       42,
			payload:      validEmploymentPayload(),
		},
		{
			name:         "invalid user ID",
			employmentID: 10,
			userID:       0,
			payload:      validEmploymentPayload(),
		},
		{
			name:         "empty job title",
			employmentID: 10,
			userID:       42,
			payload: domain.CreateEmploymentPayload{
				JobTitle: "   ",
			},
		},
		{
			name:         "invalid start date",
			employmentID: 10,
			userID:       42,
			payload: domain.CreateEmploymentPayload{
				JobTitle:  "Engineer",
				StartDate: "invalid",
			},
		},
		{
			name:         "invalid end date",
			employmentID: 10,
			userID:       42,
			payload: domain.CreateEmploymentPayload{
				JobTitle:  "Engineer",
				StartDate: "2024-01-01",
				EndDate:   stringPointer("invalid"),
			},
		},
		{
			name:         "end date before start date",
			employmentID: 10,
			userID:       42,
			payload: domain.CreateEmploymentPayload{
				JobTitle:  "Engineer",
				StartDate: "2024-02-01",
				EndDate:   stringPointer("2024-01-01"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			companyStore := &stubEmploymentCompanyStore{
				company: &domain.Company{ID: 10, Name: "Acme"},
			}
			employmentStore := &stubEmploymentRecordStore{}

			svc := newEmploymentServiceTest(companyStore, employmentStore)

			_, err := svc.Update(
				context.Background(),
				tt.employmentID,
				tt.userID,
				tt.payload,
			)

			if !errors.Is(err, domain.ErrBadRequest) {
				t.Fatalf("expected ErrBadRequest, got %v", err)
			}

			if companyStore.called {
				t.Error("company store should not be called for invalid input")
			}

			if employmentStore.updateCalled {
				t.Error("employment store should not be called for invalid input")
			}
		})
	}
}

func TestEmploymentServiceUpdateStoreErrors(t *testing.T) {
	storeErr := errors.New("database error")

	tests := []struct {
		name       string
		companyErr error
		updateErr  error
		getErr     error
	}{
		{
			name:       "company lookup error",
			companyErr: storeErr,
		},
		{
			name:      "update error",
			updateErr: storeErr,
		},
		{
			name:   "get after update error",
			getErr: storeErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			companyStore := &stubEmploymentCompanyStore{
				company: &domain.Company{ID: 10, Name: "Acme"},
				err:     tt.companyErr,
			}

			employmentStore := &stubEmploymentRecordStore{
				updateErr: tt.updateErr,
				getErr:    tt.getErr,
			}

			svc := newEmploymentServiceTest(companyStore, employmentStore)

			_, err := svc.Update(
				context.Background(),
				10,
				42,
				validEmploymentPayload(),
			)

			if !errors.Is(err, storeErr) {
				t.Fatalf("expected store error, got %v", err)
			}

			if tt.companyErr != nil && employmentStore.updateCalled {
				t.Error("Update should not be called after company lookup fails")
			}

			if tt.updateErr != nil && employmentStore.getCalled {
				t.Error("GetByID should not be called after Update fails")
			}

			if tt.getErr != nil && !employmentStore.getCalled {
				t.Error("expected GetByID to be called after successful Update")
			}
		})
	}
}

// Delete tests

func TestEmploymentServiceDelete(t *testing.T) {
	employmentStore := &stubEmploymentRecordStore{}

	svc := newEmploymentServiceTest(
		&stubEmploymentCompanyStore{},
		employmentStore,
	)

	err := svc.Delete(context.Background(), 10, 42)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !employmentStore.deleteCalled {
		t.Fatal("expected employment store Delete to be called")
	}

	if employmentStore.deleteEmploymentID != 10 {
		t.Errorf("expected employment ID 10, got %d", employmentStore.deleteEmploymentID)
	}

	if employmentStore.deleteUserID != 42 {
		t.Errorf("expected user ID 42, got %d", employmentStore.deleteUserID)
	}
}

func TestEmploymentServiceDeleteInvalidIDs(t *testing.T) {
	tests := []struct {
		name         string
		employmentID int64
		userID       int64
	}{
		{
			name:         "invalid employment ID",
			employmentID: 0,
			userID:       42,
		},
		{
			name:         "negative employment ID",
			employmentID: -1,
			userID:       42,
		},
		{
			name:         "invalid user ID",
			employmentID: 10,
			userID:       0,
		},
		{
			name:         "negative user ID",
			employmentID: 10,
			userID:       -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			employmentStore := &stubEmploymentRecordStore{}

			svc := newEmploymentServiceTest(
				&stubEmploymentCompanyStore{},
				employmentStore,
			)

			err := svc.Delete(context.Background(), tt.employmentID, tt.userID)

			if !errors.Is(err, domain.ErrBadRequest) {
				t.Fatalf("expected ErrBadRequest, got %v", err)
			}

			if employmentStore.deleteCalled {
				t.Error("employment store should not be called for invalid IDs")
			}
		})
	}
}

func TestEmploymentServiceDeleteStoreError(t *testing.T) {
	storeErr := errors.New("database error")

	employmentStore := &stubEmploymentRecordStore{
		deleteErr: storeErr,
	}

	svc := newEmploymentServiceTest(
		&stubEmploymentCompanyStore{},
		employmentStore,
	)

	err := svc.Delete(context.Background(), 10, 42)

	if !errors.Is(err, storeErr) {
		t.Fatalf("expected store error, got %v", err)
	}

	if !employmentStore.deleteCalled {
		t.Error("expected employment store to be called")
	}
}
