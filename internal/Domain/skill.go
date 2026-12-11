package domain

type Skill struct {
	ID       int64    `json:"id"`
	UserID   int64    `json:"user_id"`
	Skills   []string `json:"skills"`
	Language []string `json:"language"`
}

type CreateSkillPayload struct {
	Skills   []string `json:"skills" validate:"max=100,dive,required,max=100"`
	Language []string `json:"language" validate:"max=100,dive,required,max=100"`
}
