package domain

import "time"

type Employment struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	CompanyID      int64     `json:"company_id"`
	JobTitle       string    `json:"job_title"`
	EmploymentType string    `json:"employment_type"`
	Location       string    `json:"location,omitempty"`
	StartDate      string    `json:"start_date"`
	EndDate        *string   `json:"end_date,omitempty"`
	Description    string    `json:"description,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Company Company `json:"company"`
}

type CreateEmploymentPayload struct {
	CompanyID      int64   `json:"company_id" validate:"required,gt=0"`
	JobTitle       string  `json:"job_title" validate:"required,max=255"`
	EmploymentType string  `json:"employment_type" validate:"required,oneof=full_time part_time self_employed freelance internship contract apprenticeship"`
	Location       string  `json:"location,omitempty" validate:"omitempty,max=255"`
	StartDate      string  `json:"start_date" validate:"required,datetime=2006-01-02"`
	EndDate        *string `json:"end_date,omitempty" validate:"omitempty,datetime=2006-01-02"`
	Description    string  `json:"description,omitempty"`
}
