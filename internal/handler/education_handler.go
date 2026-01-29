package handler

import (
	"net/http"

	"portfolio-backend/internal/repository"
	"portfolio-backend/internal/response"
)

type EducationHandler struct {
	educationRepo *repository.EducationRepository
}

func NewEducationHandler(educationRepo *repository.EducationRepository) *EducationHandler {
	return &EducationHandler{educationRepo: educationRepo}
}

func (h *EducationHandler) GetEducation(w http.ResponseWriter, r *http.Request) {
	education, err := h.educationRepo.GetEducation()
	if err != nil {
		http.Error(w, "Failed to retrieve education", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	response.JSON(w, http.StatusOK, "Success", education, true)
}