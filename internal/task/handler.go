package task

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/urrkee/android-app-backend/internal/auth"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) RegisterRoutes(router gin.IRouter) {
	tasks := router.Group("tasks")
	tasks.Use(auth.AuthMiddleware())
	tasks.POST("", h.CreateTask)
	tasks.GET("", h.GetTasks)
	tasks.GET("/:id", h.GetTask)
	tasks.PUT("/:id", h.UpdateTask)
	tasks.DELETE("/:id", h.DeleteTask)
	tasks.PUT("/:id/status", h.UpdateTaskStatus)
}

func (h *Handler) CreateTask(c *gin.Context) {
	var req CreateTaskDTO
	userIDValue, exists := c.Get(auth.UserIDContextKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user unauthorized"})
		return
	}

	userID, ok := userIDValue.(int)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user context"})
		return
	}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	id, err := h.service.CreateTask(&Task{
		ID:     req.ID,
		UserID: userID,
		Title:  req.Title,
		Text:   req.Text,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing required fields"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create task"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *Handler) GetTasks(c *gin.Context) {
	userIDValue, exists := c.Get(auth.UserIDContextKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user unauthorized"})
		return
	}

	userID, ok := userIDValue.(int)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user context"})
		return
	}

	tasks, err := h.service.GetTasks(userID)

	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing required fields"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not retrieve tasks"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"tasks": tasks})

}

func (h *Handler) GetTask(c *gin.Context) {
	userID, ok := authenticatedUserID(c)
	if !ok {
		return
	}

	taskID, ok := taskIDFromPath(c)
	if !ok {
		return
	}

	taskResponse, err := h.service.GetTask(taskID, userID)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task id"})
		case errors.Is(err, ErrTaskNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not retrieve task"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"task": taskResponse})
}

func (h *Handler) DeleteTask(c *gin.Context) {
	userID, ok := authenticatedUserID(c)
	if !ok {
		return
	}

	taskID, ok := taskIDFromPath(c)
	if !ok {
		return
	}

	deletedTaskID, err := h.service.DeleteTask(taskID, userID)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task id"})
		case errors.Is(err, ErrTaskNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete task"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"task_id": deletedTaskID})
}

func (h *Handler) UpdateTask(c *gin.Context) {
	var req UpdateTaskRequestDTO
	userID, ok := authenticatedUserID(c)
	if !ok {
		return
	}

	taskID, ok := taskIDFromPath(c)
	if !ok {
		return
	}

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}

	updatedTaskID, err := h.service.UpdateTask(taskID, &req, userID)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task payload"})
		case errors.Is(err, ErrTaskNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update task"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"task_id": updatedTaskID})
}

func authenticatedUserID(c *gin.Context) (int, bool) {
	userIDValue, exists := c.Get(auth.UserIDContextKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user unauthorized"})
		return 0, false
	}

	userID, ok := userIDValue.(int)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user context"})
		return 0, false
	}

	return userID, true
}

func (h *Handler) UpdateTaskStatus(c *gin.Context) {
	var req UpdateTaskStatusDTO
	userID, ok := authenticatedUserID(c)
	if !ok {
		return
	}
	taskID, ok := taskIDFromPath(c)
	if !ok {
		return
	}

	err := c.ShouldBindBodyWithJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}
	updatedTaskID, err := h.service.UpdateTaskCompleted(taskID, userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task payload"})
		case errors.Is(err, ErrTaskNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update task"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"task_id": updatedTaskID})

}

func taskIDFromPath(c *gin.Context) (int, bool) {
	taskID, err := strconv.Atoi(c.Param("id"))
	if err != nil || taskID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task id"})
		return 0, false
	}

	return taskID, true
}
