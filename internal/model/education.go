package model

type Education struct {
	Institution string `json:"institution"`
	Degree      string `json:"degree"`
	Field       string `json:"field"`
	StartYear   string `json:"start_year"`
	EndYear     *string `json:"end_year"`
}