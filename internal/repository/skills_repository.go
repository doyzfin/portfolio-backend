package repository

import (
	"database/sql"

	"portfolio-backend/internal/model"
)

type SkillsRepository struct {
	db *sql.DB
}

func NewSkillsRepository(db *sql.DB) *SkillsRepository {
	return &SkillsRepository{db: db}
}

func (r *SkillsRepository) GetSkills() ([]model.Skill, error) {
	rows, err := r.db.Query("SELECT name, level, code, description FROM skills")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var skills []model.Skill
	for rows.Next() {
		var skill model.Skill
		if err := rows.Scan(&skill.Name, &skill.Level, &skill.Code, &skill.Description); err != nil {
			return nil, err
		}
		skills = append(skills, skill)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return skills, nil
}

func (r *SkillsRepository) GetSkillByID(id int) (*model.Skill, error) {
	query := "SELECT name, level, code FROM skills WHERE id = ?"

	row := r.db.QueryRow(query, id)

	var skill model.Skill

	err := row.Scan(&skill.Name, &skill.Level, &skill.Code)

	if err != nil {
		return nil, err
	}

	return &skill, nil
}

func (r *SkillsRepository) CreateSkill(req model.CreateSkillRequest) error {
	query := "INSERT INTO skills (name, level, code) VALUES (?, ?, ?)"

	_, err := r.db.Exec(query,req.Name, req.Level, req.Code)

	return err
}

func (r *SkillsRepository) UpdateSkill(id int, req model.UpdateSkillRequest) error {
	query := "UPDATE skills SET name = ?, level = ?, code = ? WHERE id = ?"

	_, err := r.db.Exec(query, req.Name, req.Level, req.Code, id)

	return err
}

func (r *SkillsRepository) DeleteSkill(id int) error {
	query := "DELETE FROM skills WHERE id = ?"

	result, err := r.db.Exec(query, id)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}