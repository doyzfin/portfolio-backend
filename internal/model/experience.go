package model

type ExperienceSkills struct {
	ID int   `json:"id"`
	Company string `json:"company"`
	Position string `json:"position"`
	SkillName []string `json:"skill_name"`
	StartDate string `json:"start_date"`
	EndDate *string `json:"end_date"`
	Description string `json:"description"`
}

type CreateExperienceSkills struct {
	Company string `json:"company"`
	Position string `json:"position"`
	StartDate string `json:"start_date"`
	EndDate *string `json:"end_date"`
	Description string `json:"description"`
	SkillID []int64 `json:"skill_id"`
}

type UpdateExperienceSkills struct {
	Company string `json:"company"`
	Position string `json:"position"`
	StartDate string `json:"start_date"`
	EndDate *string `json:"end_date"`
	Description string `json:"description"`
	SkillID []int64 `json:"skill_id"`
}