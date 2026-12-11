package domain

import "time"

type CareerPreference struct {
	ID                 int64     `json:"id"`
	UserID             int64     `json:"user_id"`
	LookingFor         []string  `json:"looking_for"`
	AvailabilityToWork string    `json:"availability_to_work"`
	PreferredLocation  []string  `json:"preferred_location"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type CreateCareerPreferencePayload struct {
	LookingFor         []string `json:"looking_for" validate:"required,min=1,dive,oneof=internships jobs"`
	AvailabilityToWork string   `json:"availability_to_work" validate:"required,oneof=1_month 2_months 3_months more_than_3_months"`
	PreferredLocation  []string `json:"preferred_location" validate:"required,dive,required,min=1"`
}
