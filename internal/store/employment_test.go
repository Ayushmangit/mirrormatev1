package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
	"time"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/DATA-DOG/go-sqlmock"
)

func newEmploymentStoreTest(t *testing.T) (*EmploymentStore, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return NewEmploymentStore(db), mock
}

var employmentTestColumns = []string{
	"id",
	"user_id",
	"company_id",
	"job_title",
	"employment_type",
	"location",
	"start_date",
	"end_date",
	"description",
	"created_at",
	"updated_at",
	"company_id",
	"company_name",
	"website",
	"industry",
	"company_size",
	"headquarters",
	"company_description",
	"logo_url",
	"company_created_at",
	"company_updated_at",
}

func employmentTestRow(
	id, userID, companyID int64,
	jobTitle, startDate string,
	endDate any,
) []driver.Value {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

	return []driver.Value{
		id,
		userID,
		companyID,
		jobTitle,
		"full_time",
		"Bangalore",
		startDate,
		endDate,
		"Backend development",
		now,
		now,
		companyID,
		"Acme Inc.",
		"https://acme.com",
		"Technology",
		"100-500",
		"Bangalore",
		"Software company",
		"https://acme.com/logo.png",
		now,
		now,
	}
}

func TestEmploymentStoreCreate(t *testing.T) {
	s, mock := newEmploymentStoreTest(t)

	employment := &domain.Employment{
		UserID:         42,
		CompanyID:      10,
		JobTitle:       "Software Engineer",
		EmploymentType: "full_time",
		Location:       "Bangalore",
		StartDate:      "2024-01-01",
		Description:    "Backend development",
	}

	now := time.Now()

	mock.ExpectQuery(`INSERT INTO employments`).
		WithArgs(
			int64(42),
			int64(10),
			"Software Engineer",
			"full_time",
			"Bangalore",
			"2024-01-01",
			nil,
			"Backend development",
		).
		WillReturnRows(
			sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
				AddRow(1, now, now),
		)

	err := s.Create(context.Background(), employment)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if employment.ID != 1 {
		t.Errorf("expected ID 1, got %d", employment.ID)
	}

	if !employment.CreatedAt.Equal(now) {
		t.Errorf("unexpected CreatedAt: %v", employment.CreatedAt)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestEmploymentStoreCreateError(t *testing.T) {
	s, mock := newEmploymentStoreTest(t)

	employment := &domain.Employment{
		UserID:         42,
		CompanyID:      10,
		JobTitle:       "Software Engineer",
		EmploymentType: "full_time",
		StartDate:      "2024-01-01",
	}

	storeErr := errors.New("database error")

	mock.ExpectQuery(`INSERT INTO employments`).
		WithArgs(
			int64(42),
			int64(10),
			"Software Engineer",
			"full_time",
			"",
			"2024-01-01",
			nil,
			"",
		).
		WillReturnError(storeErr)

	err := s.Create(context.Background(), employment)
	if !errors.Is(err, storeErr) {
		t.Fatalf("expected database error, got %v", err)
	}
}

func TestEmploymentStoreGetByID(t *testing.T) {
	s, mock := newEmploymentStoreTest(t)

	mock.ExpectQuery(`SELECT`).
		WithArgs(int64(1), int64(42)).
		WillReturnRows(
			sqlmock.NewRows(employmentTestColumns).
				AddRow(employmentTestRow(
					1,
					42,
					10,
					"Software Engineer",
					"2024-01-01",
					"2025-01-01",
				)...),
		)

	employment, err := s.GetByID(context.Background(), 1, 42)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if employment.ID != 1 {
		t.Errorf("expected employment ID 1, got %d", employment.ID)
	}

	if employment.UserID != 42 {
		t.Errorf("expected user ID 42, got %d", employment.UserID)
	}

	if employment.Company.ID != 10 {
		t.Errorf("expected company ID 10, got %d", employment.Company.ID)
	}

	if employment.Company.Name != "Acme Inc." {
		t.Errorf("unexpected company name: %q", employment.Company.Name)
	}

	if employment.EndDate == nil || *employment.EndDate != "2025-01-01" {
		t.Errorf("unexpected end date: %v", employment.EndDate)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestEmploymentStoreGetByIDCurrentEmployment(t *testing.T) {
	s, mock := newEmploymentStoreTest(t)

	mock.ExpectQuery(`SELECT`).
		WithArgs(int64(1), int64(42)).
		WillReturnRows(
			sqlmock.NewRows(employmentTestColumns).
				AddRow(employmentTestRow(
					1,
					42,
					10,
					"Software Engineer",
					"2024-01-01",
					nil,
				)...),
		)

	employment, err := s.GetByID(context.Background(), 1, 42)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if employment.EndDate != nil {
		t.Errorf("expected nil end date, got %v", *employment.EndDate)
	}
}

func TestEmploymentStoreGetByIDNotFound(t *testing.T) {
	s, mock := newEmploymentStoreTest(t)

	mock.ExpectQuery(`SELECT`).
		WithArgs(int64(999), int64(42)).
		WillReturnError(sql.ErrNoRows)

	_, err := s.GetByID(context.Background(), 999, 42)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestEmploymentStoreGetByIDDatabaseError(t *testing.T) {
	s, mock := newEmploymentStoreTest(t)

	storeErr := errors.New("database error")

	mock.ExpectQuery(`SELECT`).
		WithArgs(int64(1), int64(42)).
		WillReturnError(storeErr)

	_, err := s.GetByID(context.Background(), 1, 42)
	if !errors.Is(err, storeErr) {
		t.Fatalf("expected database error, got %v", err)
	}
}

func TestEmploymentStoreListByUserID(t *testing.T) {
	s, mock := newEmploymentStoreTest(t)

	mock.ExpectQuery(`SELECT`).
		WithArgs(int64(42)).
		WillReturnRows(
			sqlmock.NewRows(employmentTestColumns).
				AddRow(employmentTestRow(
					1,
					42,
					10,
					"Software Engineer",
					"2024-01-01",
					nil,
				)...).
				AddRow(employmentTestRow(
					2,
					42,
					20,
					"Senior Engineer",
					"2025-01-01",
					nil,
				)...),
		)

	employments, err := s.ListByUserID(context.Background(), 42)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(employments) != 2 {
		t.Fatalf("expected 2 employments, got %d", len(employments))
	}

	if employments[0].UserID != 42 {
		t.Errorf("expected user ID 42, got %d", employments[0].UserID)
	}

	if employments[1].Company.ID != 20 {
		t.Errorf("expected second company ID 20, got %d", employments[1].Company.ID)
	}

	if employments[0].EndDate != nil {
		t.Errorf("expected current employment to have nil end date")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestEmploymentStoreListByUserIDEmpty(t *testing.T) {
	s, mock := newEmploymentStoreTest(t)

	mock.ExpectQuery(`SELECT`).
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows(employmentTestColumns))

	employments, err := s.ListByUserID(context.Background(), 42)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(employments) != 0 {
		t.Errorf("expected empty result, got %d employments", len(employments))
	}
}

func TestEmploymentStoreListByUserIDQueryError(t *testing.T) {
	s, mock := newEmploymentStoreTest(t)

	storeErr := errors.New("database error")

	mock.ExpectQuery(`SELECT`).
		WithArgs(int64(42)).
		WillReturnError(storeErr)

	_, err := s.ListByUserID(context.Background(), 42)
	if !errors.Is(err, storeErr) {
		t.Fatalf("expected database error, got %v", err)
	}
}

func TestEmploymentStoreUpdate(t *testing.T) {
	s, mock := newEmploymentStoreTest(t)

	employment := &domain.Employment{
		ID:             1,
		UserID:         42,
		CompanyID:      20,
		JobTitle:       "Senior Engineer",
		EmploymentType: "full_time",
		Location:       "Hyderabad",
		StartDate:      "2024-01-01",
		Description:    "Leading backend development",
	}

	mock.ExpectExec(`UPDATE employments`).
		WithArgs(
			int64(20),
			"Senior Engineer",
			"full_time",
			"Hyderabad",
			"2024-01-01",
			nil,
			"Leading backend development",
			int64(1),
			int64(42),
		).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := s.Update(context.Background(), employment)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestEmploymentStoreUpdateNotFound(t *testing.T) {
	s, mock := newEmploymentStoreTest(t)

	employment := &domain.Employment{
		ID:        999,
		UserID:    42,
		CompanyID: 10,
		StartDate: "2024-01-01",
	}

	mock.ExpectExec(`UPDATE employments`).
		WithArgs(
			int64(10),
			"",
			"",
			"",
			"2024-01-01",
			nil,
			"",
			int64(999),
			int64(42),
		).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := s.Update(context.Background(), employment)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestEmploymentStoreUpdateDatabaseError(t *testing.T) {
	s, mock := newEmploymentStoreTest(t)

	employment := &domain.Employment{
		ID:        1,
		UserID:    42,
		CompanyID: 10,
		StartDate: "2024-01-01",
	}

	storeErr := errors.New("database error")

	mock.ExpectExec(`UPDATE employments`).
		WithArgs(
			int64(10),
			"",
			"",
			"",
			"2024-01-01",
			nil,
			"",
			int64(1),
			int64(42),
		).
		WillReturnError(storeErr)

	err := s.Update(context.Background(), employment)
	if !errors.Is(err, storeErr) {
		t.Fatalf("expected database error, got %v", err)
	}
}

func TestEmploymentStoreDelete(t *testing.T) {
	s, mock := newEmploymentStoreTest(t)

	mock.ExpectExec(`DELETE FROM employments`).
		WithArgs(int64(1), int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := s.Delete(context.Background(), 1, 42)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestEmploymentStoreDeleteNotFound(t *testing.T) {
	s, mock := newEmploymentStoreTest(t)

	mock.ExpectExec(`DELETE FROM employments`).
		WithArgs(int64(999), int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := s.Delete(context.Background(), 999, 42)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestEmploymentStoreDeleteDatabaseError(t *testing.T) {
	s, mock := newEmploymentStoreTest(t)

	storeErr := errors.New("database error")

	mock.ExpectExec(`DELETE FROM employments`).
		WithArgs(int64(1), int64(42)).
		WillReturnError(storeErr)

	err := s.Delete(context.Background(), 1, 42)
	if !errors.Is(err, storeErr) {
		t.Fatalf("expected database error, got %v", err)
	}
}
