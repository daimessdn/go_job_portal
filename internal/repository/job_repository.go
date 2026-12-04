package repository

import (
	"database/sql"
	"job_portal/internal/models"
)

func CreateJob(db *sql.DB, job *models.Job) (*models.Job, error) {
	result, err := db.Exec("INSERT INTO jobs (title, description, company, location, min_salary, max_salary, type, experience_level, skills, user_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", job.Title,
		job.Description, job.Company, job.Location, job.MinSalary, job.MaxSalary, job.Type, job.ExperienceLevel, job.Skills, job.UserID)

	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()

	if err != nil {
		return nil, err
	}

	job.ID = int(id)
	return job, nil
}
