package repository

import (
	"database/sql"
	"portfolio-backend/internal/model"
)

type ExperienceRepository struct {
	db *sql.DB
}

type tempRowExperienceSkills struct {
	ID			int
	Company     string
	Position    string
	SkillName   *string
	StartDate   string
	EndDate     sql.NullString
	Description sql.NullString
}

func NewExperienceRepository(db *sql.DB) *ExperienceRepository {
	return &ExperienceRepository{db: db}
}

func (r *ExperienceRepository) GetExperienceSkills() ([]model.ExperienceSkills, error){
	query := `
		SELECT e.id, e.company, e.position, s.name AS skill_name, e.start_date, e.end_date, e.description
		FROM experience e
		LEFT JOIN experience_skills es ON e.id = es.experience_id
		LEFT JOIN skills s ON s.id = es.skill_id
		ORDER BY e.start_date DESC, e.id DESC
	`

	rows, err := r.db.Query(query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	experienceSkillsMap := make(map[int]*model.ExperienceSkills)

	order := []int{}

	for rows.Next() {
		var r tempRowExperienceSkills

		if err := rows.Scan(&r.ID, &r.Company, &r.Position, &r.SkillName, &r.StartDate, &r.EndDate, &r.Description); err != nil {
			return nil, err
		}

		var endDate *string
		if r.EndDate.Valid {
			s := r.EndDate.String
			endDate = &s
		}

		if _, exist := experienceSkillsMap[r.ID]; !exist {
			experienceSkillsMap[r.ID] = &model.ExperienceSkills{
				ID: r.ID,
				Company: r.Company,
				Position: r.Position,
				StartDate: r.StartDate,
				EndDate: endDate,
				Description: r.Description.String,
				SkillName: []string{},
			}

			order = append(order, r.ID)

		}

		if r.SkillName != nil {
			experienceSkillsMap[r.ID].SkillName = append(experienceSkillsMap[r.ID].SkillName, *r.SkillName)
		}
	}

	result := make([]model.ExperienceSkills, 0, len(order))

	for _, id := range order {
		result = append(result, *experienceSkillsMap[id])
	}

	return result, nil
}

func (r *ExperienceRepository) GetExperienceSkillsByID(id int) (*model.ExperienceSkills, error) {
	query := "SELECT e.id, e.company, e.position, s.name AS skill_name, e.start_date, e.end_date, e.description FROM experience e LEFT JOIN experience_skills es ON e.id = es.experience_id LEFT JOIN skills s ON s.id = es.skill_id WHERE e.id = ?"

	rows, err := r.db.Query(query, id)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var experienceSkills *model.ExperienceSkills

	found := false
	
	for rows.Next() {
		found = true
		var r tempRowExperienceSkills
		if err := rows.Scan(&r.ID, &r.Company, &r.Position, &r.SkillName, &r.StartDate, &r.EndDate, &r.Description); err != nil {
			return nil, err
		}

		if experienceSkills == nil {
			var endDate *string
			if r.EndDate.Valid {
				s := r.EndDate.String
				endDate = &s
			}

			experienceSkills = &model.ExperienceSkills{
				ID: r.ID,
				Company: r.Company,
				Position: r.Position,
				StartDate: r.StartDate,
				EndDate: endDate,
				Description: r.Description.String,
				SkillName: []string{},
			}
		}

	

		if r.SkillName != nil {
			experienceSkills.SkillName = append(experienceSkills.SkillName, *r.SkillName)
		}
	}

	if !found {
		return nil, sql.ErrNoRows
	}

	return experienceSkills, nil
}

func (r *ExperienceRepository) CreateExperienceSkills(req model.CreateExperienceSkills) error {
	tx, err := r.db.Begin()

	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	result , err := tx.Exec("INSERT INTO experience (company, position, start_date, end_date, description) VALUES (?, ?, ?, ?, ?)", req.Company, req.Position, req.StartDate, *req.EndDate, req.Description)

	if err != nil {
		return err
	}

	expId, err := result.LastInsertId()

	if err != nil {
		return err
	}

	for _, skillID := range req.SkillID {
		_, err := tx.Exec("INSERT INTO experience_skills (experience_id, skill_id) VALUES (?, ?)", expId, skillID)

		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *ExperienceRepository) UpdateExperienceSkills(id int, req model.UpdateExperienceSkills) error {
	tx, err := r.db.Begin()

	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	res, err := tx.Exec("UPDATE experience SET company = ?, position = ?, start_date = ?, end_date = ?, description = ?, updated_at=NOW() WHERE id = ?", req.Company, req.Position, req.StartDate, req.EndDate, req.Description, id)

	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()

	if rows == 0 {
		return sql.ErrNoRows
	}

	rowsDb, err := tx.Query("SELECT skill_id FROM experience_skills WHERE experience_id = ?", id)

	if err != nil {
		return err
	}

	defer rowsDb.Close()

	oldSkills := map[int]bool{}

	for rowsDb.Next() {
		var sid int
		rowsDb.Scan(&sid)
		oldSkills[sid] = true
	}

	newSkills := map[int]bool{}

	for _, sid := range req.SkillID {
		newSkills[int(sid)] = true
	}

	for sid := range oldSkills {
		if !newSkills[sid] {
			_, err := tx.Exec("DELETE FROM experience_skills WHERE experience_id = ? AND skill_id = ?", id, sid)

			if err != nil {
				return err
			}
		}
	}

	for sid := range newSkills {
		if !oldSkills[sid] {
			_, err := tx.Exec("INSERT INTO experience_skills (experience_id, skill_id) VALUES (?, ?)", id, sid)

			if err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

func (r *ExperienceRepository) DeleteExperienceSkills(id int) error {
	query := "DELETE FROM experience WHERE id = ?"

	result, err := r.db.Exec(query, id)

	rows, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}