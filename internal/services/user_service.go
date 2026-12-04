package services

import (
	"database/sql"
	"job_portal/internal/models"
	"job_portal/internal/repository"
)

func GetUserById(db *sql.DB, id int) (*models.User, error) {
	return repository.GetUserById(db, id)
}

func UpdateUserProfile(db *sql.DB, id int, username string, email string) (*models.User, error) {
	user := &models.User{ID: id, Username: username, Email: email}
	return repository.UpdateUserProfile(db, user)
}

func UpdateProfilePicture(db *sql.DB, id int, profilePicture string) error {
	return repository.UpdateProfilePicture(db, id, profilePicture)
}
