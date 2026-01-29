package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"portfolio-backend/internal/model"
	"portfolio-backend/internal/repository"
	"portfolio-backend/internal/response"

	"github.com/go-chi/chi/v5"
)

type SkillsHandler struct {
	skillsRepo *repository.SkillsRepository
}

func NewSkillsHandler(skillsRepo *repository.SkillsRepository) *SkillsHandler {
	return &SkillsHandler{skillsRepo: skillsRepo}
}

func (h *SkillsHandler) GetSkills(w http.ResponseWriter, r *http.Request) {
	skills, err := h.skillsRepo.GetSkills()
	if err != nil {
		http.Error(w, "Failed to retrieve skills", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	response.JSON(w, http.StatusOK, "Success", skills, true )
}

func (h *SkillsHandler) GetSkillByID(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")

	id, err := strconv.Atoi(idParam)

	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid Id")
		return
	}

	skill, err := h.skillsRepo.GetSkillByID(id)

	if err == sql.ErrNoRows {
		response.Error(w, http.StatusNotFound, "Skill not found")
		return
	}

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to retrieve skill")
		return
	}
	
	response.JSON(w, http.StatusOK, "Success", skill, true)
}

func (h *SkillsHandler) CreateSkill(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSkillRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid Request Body")
		return
	}

	if req.Code == "" || req.Level == "" || req.Name == "" {
		response.Error(w, http.StatusBadRequest, "Name, Level, Code are required")
		return
	}

	err := h.skillsRepo.CreateSkill(req)

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create skills")
		return
	}

	response.JSON(w, http.StatusCreated, "Skill created succeessfully", nil, true)
}

func (h *SkillsHandler) UpdateSkill(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")

	id, err := strconv.Atoi(idParam)

	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid Id")
		return
	}

	var req model.UpdateSkillRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid Request Body")
		return
	}

	if req.Code == "" || req.Level == "" || req.Name == "" {
		response.Error(w, http.StatusBadRequest, "Name, Level, Code are required")
		return
	}

	err = h.skillsRepo.UpdateSkill(id, req)

	if err == sql.ErrNoRows {
		response.Error(w, http.StatusNotFound, "Skill not found")
		return
	}

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update skill")
		return
	}

	response.JSON(w, http.StatusOK, "Success Update Skill", nil, true)
}

func (h *SkillsHandler) DeleteSkill(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")

	id, err := strconv.Atoi(idParam)

	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}

	err = h.skillsRepo.DeleteSkill(id)

	if err == sql.ErrNoRows {
		response.Error(w, http.StatusBadRequest, "Skill Not Found")
		return
	}

	if err != nil {
		response.Error(w, http.StatusBadRequest, "Failed Delete Skills")
		return
	}

	response.JSON(w, http.StatusOK, "Success Delete Skill", nil, true)
}