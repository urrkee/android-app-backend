package main

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/urrkee/android-app-backend/internal/task"
	"github.com/urrkee/android-app-backend/internal/user"
)

func NewRouter(db *sql.DB) *gin.Engine {
	r := gin.Default()

	taskRepo := task.NewRepository(db)
	taskService := task.NewService(taskRepo)
	taskHandler := task.NewHandler(taskService)

	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService)

	taskHandler.RegisterRoutes(r)
	userHandler.RegisterRoutes(r)

	return r
}
