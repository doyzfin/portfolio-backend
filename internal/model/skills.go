package model

type Skill struct {
	Name  string `json:"name"`
	Level string `json:"level"`
	Code  string `json:"code"`
	Description *string `json:"description"`
}

type CreateSkillRequest struct {
	Name  string `json:"name" binding:"required"`
	Level string `json:"level" binding:"required"`
	Code  string `json:"code" binding:"required"`
}

type UpdateSkillRequest struct {
	Name  string `json:"name"`
	Level string `json:"level"`
	Code  string `json:"code"`
}