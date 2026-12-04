package routes

import (
	"database/sql"

	"job_portal/internal/auth"
	"job_portal/internal/handlers"

	"github.com/gin-gonic/gin"
)

func InitRoutes(r *gin.Engine, db *sql.DB) {
	// auth routes
	r.POST("/login", handlers.LoginHandler(db))
	r.POST("/register", handlers.RegisterHandler(db))

	// user routes / admin and employer
	authenticated := r.Group("/")
	authenticated.Use(auth.AuthMiddleware())
	authenticated.GET("/users/:id", handlers.GetUserByIdHandler(db))
	authenticated.PUT("/users/:id", handlers.UpdateUserProfileHandler(db))
	authenticated.POST("/users/:id/picture", handlers.UpdateUserProfilePictureHandler(db))

	authenticated.POST("/jobs", handlers.CreateJobHandler(db))
	authenticated.GET("/jobs", handlers.GetAllJobsHandler(db))
	authenticated.GET("/jobs-by-user", handlers.GetAllJobsByUserHandler(db))
	authenticated.GET("/jobs/:id", handlers.GetJobByIdHandler(db))
	authenticated.PUT("/jobs/:id", handlers.UpdateJobHandler(db))
	authenticated.DELETE("/jobs/:id", handlers.DeleteJobHandler(db))
}
