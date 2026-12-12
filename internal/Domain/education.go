package domain

type Education struct {
	ID           int64   `json:"id"`
	UserID       int64   `json:"user_id"`
	Institution  string  `json:"institution"`
	Degree       string  `json:"degree"`
	FieldOfStudy string  `json:"field_of_study"`
	StartDate    string  `json:"start_date"`
	EndDate      *string `json:"end_date,omitempty"`
}

type CreateEducationPayload struct {
	Institution  string  `json:"institution" validate:"required,max=255"`
	Degree       string  `json:"degree" validate:"required,max=255"`
	FieldOfStudy string  `json:"field_of_study" validate:"required,max=255"`
	StartDate    string  `json:"start_date" validate:"required,datetime=2006-01-02"`
	EndDate      *string `json:"end_date,omitempty" validate:"omitempty,datetime=2006-01-02"`
}
