package repository

import (
	"database/sql"

	"portfolio-backend/internal/model"
)

type EducationRepository struct {
	db *sql.DB
}

func NewEducationRepository(db *sql.DB) *EducationRepository {
	return &EducationRepository{db: db}
}

func (r *EducationRepository) GetEducation() ([]model.Education, error) {
	rows, err := r.db.Query("SELECT institution, degree, field, start_year, end_year FROM education")
	
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var educations []model.Education
	for rows.Next() {
		var edu model.Education
		if err := rows.Scan(&edu.Institution, &edu.Degree, &edu.Field, &edu.StartYear, &edu.EndYear); err != nil {
			return nil, err
		}
		educations = append(educations, edu)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return educations, nil
}