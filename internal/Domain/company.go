package domain

import "time"

type Company struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Website      string    `json:"website,omitempty"`
	Industry     string    `json:"industry,omitempty"`
	CompanySize  string    `json:"company_size,omitempty"`
	Headquarters string    `json:"headquarters,omitempty"`
	Description  string    `json:"description,omitempty"`
	LogoURL      string    `json:"logo_url,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateCompanyPayload struct {
	Name         string `json:"name" validate:"required,max=255"`
	Website      string `json:"website,omitempty" validate:"omitempty,url,max=255"`
	Industry     string `json:"industry,omitempty" validate:"omitempty,max=100"`
	CompanySize  string `json:"company_size,omitempty" validate:"omitempty,max=50"`
	Headquarters string `json:"headquarters,omitempty" validate:"omitempty,max=255"`
	Description  string `json:"description,omitempty"`
	LogoURL      string `json:"logo_url,omitempty" validate:"omitempty,url"`
}
