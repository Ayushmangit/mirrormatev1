package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"regexp"
	"testing"
	"time"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/DATA-DOG/go-sqlmock"
)

func newCompanyStoreTest(t *testing.T) (*CompanyStore, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return NewCompanyStore(db), mock
}

var companyTestColumns = []string{
	"id",
	"name",
	"website",
	"industry",
	"company_size",
	"headquarters",
	"description",
	"logo_url",
	"created_at",
	"updated_at",
}

func companyTestRow(id int64, name string) []driver.Value {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

	return []driver.Value{
		id,
		name,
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

func TestCompanyStoreCreate(t *testing.T) {
	s, mock := newCompanyStoreTest(t)

	company := &domain.Company{
		Name:         "Acme Inc.",
		Website:      "https://acme.com",
		Industry:     "Technology",
		CompanySize:  "100-500",
		Headquarters: "Bangalore",
		Description:  "Software company",
		LogoURL:      "https://acme.com/logo.png",
	}

	now := time.Now()

	mock.ExpectQuery(`INSERT INTO companies`).
		WithArgs(
			company.Name,
			company.Website,
			company.Industry,
			company.CompanySize,
			company.Headquarters,
			company.Description,
			company.LogoURL,
		).
		WillReturnRows(
			sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
				AddRow(1, now, now),
		)

	err := s.Create(context.Background(), company)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if company.ID != 1 {
		t.Errorf("expected ID 1, got %d", company.ID)
	}

	if !company.CreatedAt.Equal(now) {
		t.Errorf("unexpected CreatedAt: %v", company.CreatedAt)
	}

	if !company.UpdatedAt.Equal(now) {
		t.Errorf("unexpected UpdatedAt: %v", company.UpdatedAt)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestCompanyStoreCreateError(t *testing.T) {
	s, mock := newCompanyStoreTest(t)

	company := &domain.Company{Name: "Acme Inc."}
	storeErr := errors.New("database error")

	mock.ExpectQuery(`INSERT INTO companies`).
		WithArgs(
			company.Name,
			"",
			"",
			"",
			"",
			"",
			"",
		).
		WillReturnError(storeErr)

	err := s.Create(context.Background(), company)
	if !errors.Is(err, storeErr) {
		t.Fatalf("expected database error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestCompanyStoreGetByID(t *testing.T) {
	s, mock := newCompanyStoreTest(t)

	mock.ExpectQuery(`SELECT id, name`).
		WithArgs(int64(1)).
		WillReturnRows(
			sqlmock.NewRows(companyTestColumns).
				AddRow(companyTestRow(1, "Acme Inc.")...),
		)

	company, err := s.GetByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if company.ID != 1 {
		t.Errorf("expected ID 1, got %d", company.ID)
	}

	if company.Name != "Acme Inc." {
		t.Errorf("expected Acme Inc., got %q", company.Name)
	}

	if company.Website != "https://acme.com" {
		t.Errorf("unexpected website: %q", company.Website)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestCompanyStoreGetByIDNotFound(t *testing.T) {
	s, mock := newCompanyStoreTest(t)

	mock.ExpectQuery(`SELECT id, name`).
		WithArgs(int64(999)).
		WillReturnError(sql.ErrNoRows)

	_, err := s.GetByID(context.Background(), 999)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestCompanyStoreGetByIDDatabaseError(t *testing.T) {
	s, mock := newCompanyStoreTest(t)

	storeErr := errors.New("database error")

	mock.ExpectQuery(`SELECT id, name`).
		WithArgs(int64(1)).
		WillReturnError(storeErr)

	_, err := s.GetByID(context.Background(), 1)
	if !errors.Is(err, storeErr) {
		t.Fatalf("expected database error, got %v", err)
	}
}

func TestCompanyStoreSearch(t *testing.T) {
	s, mock := newCompanyStoreTest(t)

	mock.ExpectQuery(`SELECT id, name`).
		WithArgs("Acme", 10).
		WillReturnRows(
			sqlmock.NewRows(companyTestColumns).
				AddRow(companyTestRow(1, "Acme Inc.")...).
				AddRow(companyTestRow(2, "Acme Technologies")...),
		)

	companies, err := s.Search(context.Background(), "Acme", 10)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(companies) != 2 {
		t.Fatalf("expected 2 companies, got %d", len(companies))
	}

	if companies[0].Name != "Acme Inc." {
		t.Errorf("unexpected first company: %q", companies[0].Name)
	}

	if companies[1].Name != "Acme Technologies" {
		t.Errorf("unexpected second company: %q", companies[1].Name)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestCompanyStoreSearchQueryError(t *testing.T) {
	s, mock := newCompanyStoreTest(t)

	storeErr := errors.New("database error")

	mock.ExpectQuery(`SELECT id, name`).
		WithArgs("Acme", 10).
		WillReturnError(storeErr)

	_, err := s.Search(context.Background(), "Acme", 10)
	if !errors.Is(err, storeErr) {
		t.Fatalf("expected database error, got %v", err)
	}
}

func TestCompanyStoreSearchScanError(t *testing.T) {
	s, mock := newCompanyStoreTest(t)

	mock.ExpectQuery(`SELECT id, name`).
		WithArgs("Acme", 10).
		WillReturnRows(
			sqlmock.NewRows(companyTestColumns).
				AddRow(
					"not-an-integer",
					"Acme Inc.",
					"https://acme.com",
					"Technology",
					"100-500",
					"Bangalore",
					"Software company",
					"https://acme.com/logo.png",
					time.Now(),
					time.Now(),
				),
		)

	_, err := s.Search(context.Background(), "Acme", 10)
	if err == nil {
		t.Fatal("expected scan error")
	}
}

func TestCompanyStoreSearchIterationError(t *testing.T) {
	s, mock := newCompanyStoreTest(t)

	rows := sqlmock.NewRows(companyTestColumns).
		AddRow(companyTestRow(1, "Acme Inc.")...).
		RowError(0, errors.New("iteration error"))

	mock.ExpectQuery(`SELECT id, name`).
		WithArgs("Acme", 10).
		WillReturnRows(rows)

	_, err := s.Search(context.Background(), "Acme", 10)
	if err == nil {
		t.Fatal("expected iteration error")
	}

	if !regexp.MustCompile("iteration error").MatchString(err.Error()) {
		t.Fatalf("expected iteration error, got %v", err)
	}
}
