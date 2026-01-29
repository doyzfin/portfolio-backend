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

type ExperienceHandler struct {
	repo *repository.ExperienceRepository
}

func NewExperienceHandler(repo *repository.ExperienceRepository) *ExperienceHandler {
	return &ExperienceHandler{repo: repo}
}

func (h *ExperienceHandler) GetExperiences(w http.ResponseWriter, r *http.Request) {
	data, err := h.repo.GetExperienceSkills()

	if err != nil {
		http.Error(w, "Failed to retrieve experience skills", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	response.JSON(w, http.StatusOK, "Success", data, true)
}

func (h *ExperienceHandler) GetExperienceByID(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")

	id, err := strconv.Atoi(idParam)

	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid Id")
		return
	}

	experience, err := h.repo.GetExperienceSkillsByID(id)

	if err == sql.ErrNoRows {
		response.Error(w, http.StatusNotFound, "Experience not found")
		return
	}
	
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to retrieve experience")
		return
	}

	response.JSON(w, http.StatusOK, "Success", experience, true)
}

func (h *ExperienceHandler) CreateExperienceSkills(w http.ResponseWriter, r *http.Request) {
	var req model.CreateExperienceSkills

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid Body")
		return
	}

	if req.Company == "" || req.Position == "" || req.StartDate == "" {
		response.Error(w, http.StatusBadRequest, "Missing Required Fields")
		return
	}

	if req.EndDate != nil && *req.EndDate == "" {
		req.EndDate = nil
	}

	err := h.repo.CreateExperienceSkills(req)

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create experience skills")
		return
	}

	response.JSON(w, http.StatusCreated, "Experience skills created successfully", nil, true)
}

func (h *ExperienceHandler) UpdateExperienceSkills(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")

	id, err := strconv.Atoi(idParam)
	
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid Id")
		return
	}

	var req model.UpdateExperienceSkills
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid Body")
		return
	}

	if req.Company == "" || req.Position == "" || req.StartDate == "" {
		response.Error(w, http.StatusBadRequest, "Missing Required Fields")
		return
	}

	if len(req.SkillID) == 0 {
		response.Error(w, http.StatusBadRequest, "At least one skill ID is required")
		return
	}

	if req.EndDate != nil && *req.EndDate == "" {
		req.EndDate = nil
	}

	err = h.repo.UpdateExperienceSkills(id, req)

	if err == sql.ErrNoRows {
		response.Error(w, http.StatusNotFound, "Experience not found")
		return
	}

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update experience skills")
		return
	}

	response.JSON(w, http.StatusOK, "Experience skills updated successfully", nil, true)
}

func (h *ExperienceHandler) DeleteExperienceSkills(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")

	id, err := strconv.Atoi(idParam)

	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}

	err = h.repo.DeleteExperienceSkills(id)

	if err == sql.ErrNoRows {
		response.Error(w, http.StatusNotFound, "Experience not found")
		return
	}

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete experience")
		return
	}
	
	response.JSON(w, http.StatusOK, "Experience deleted successfully", nil, true)
}