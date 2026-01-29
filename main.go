package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"

	"portfolio-backend/internal/db"
	"portfolio-backend/internal/handler"
	"portfolio-backend/internal/repository"
)

func main() {
	godotenv.Load()
	
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", os.Getenv("DB_USER"), os.Getenv("DB_PASS"), os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv(("DB_NAME")))

	database := db.Connect(dsn)

	defer database.Close()

	expRepo := repository.NewExperienceRepository(database)
	expHandler := handler.NewExperienceHandler(expRepo)

	skillRepo := repository.NewSkillsRepository(database)
	skillHandler := handler.NewSkillsHandler(skillRepo)

	eduRepo := repository.NewEducationRepository(database)
	eduHandler := handler.NewEducationHandler(eduRepo)

	r := chi.NewRouter()

	r.Get("/experiences", expHandler.GetExperiences)
	r.Get("/experiences/{id}", expHandler.GetExperienceByID)
	r.Post("/experiences", expHandler.CreateExperienceSkills)
	r.Put("/experiences/{id}", expHandler.UpdateExperienceSkills)
	r.Delete("/experiences/{id}", expHandler.DeleteExperienceSkills)

	r.Get("/skills", skillHandler.GetSkills)
	r.Get("/skills/{id}", skillHandler.GetSkillByID)
	r.Post("/skills", skillHandler.CreateSkill)
	r.Put("/skills/{id}", skillHandler.UpdateSkill)
	r.Delete("/skills/{id}", skillHandler.DeleteSkill)

	r.Get("/education", eduHandler.GetEducation)

	log.Println("🚀 Server running on 8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}