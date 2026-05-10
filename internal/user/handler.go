package user

import (
	"errors"
	"net/http"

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
	users := router.Group("users")
	users.POST("/login", h.FindUserEmailPass)
	users.POST("", h.CreateUser)

	userMe := users.Group("/me")
	userMe.Use(auth.AuthMiddleware())
	userMe.PUT("", h.UpdateUser)
	userMe.DELETE("", h.DeleteUser)
	userMe.PUT("/password", h.UpdateUserPassword)
	userMe.GET("", h.GetUserInfo)

}

func (h *Handler) FindUserEmailPass(c *gin.Context) {
	var req GetUserEmailPassRequest

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	user, err := h.service.FindUserEmailPass(req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidPassword):
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid email or password"})
		case errors.Is(err, ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user email or password"})
		case errors.Is(err, ErrAuthFailed):
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication failed"})
		case errors.Is(err, ErrUserNotFound):
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication failed"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not retrieve user"})
		}
		return
	}
	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	token, err := auth.GenerateToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not generate token"})
		return
	}
	safeUser := UserResponse{
		Name:     user.Name,
		LastName: user.LastName,
		Email:    user.Email,
	}
	c.JSON(http.StatusOK, gin.H{"user": safeUser, "token": token})
}

func (h *Handler) GetUserInfo(c *gin.Context) {
	userID, ok := authenticatedUserID(c)
	if !ok {
		return
	}

	userR, err := h.service.GetUserInfo(userID)
	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not retrieve user"})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": userR})
}

func (h *Handler) CreateUser(c *gin.Context) {
	var req CreateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	id, err := h.service.CreateUser(User{
		Name:     req.Name,
		LastName: req.LastName,
		Email:    req.Email,
		Password: req.Password,
	})

	if err != nil {
		switch {
		case errors.Is(err, ErrUserAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{"error": "a user with this email already exists"})
		case errors.Is(err, ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing required fields"})
		case errors.Is(err, ErrInvalidPassword):
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid password"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create user"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *Handler) DeleteUser(c *gin.Context) {
	userID, ok := authenticatedUserID(c)
	if !ok {
		return
	}

	err := h.service.DeleteUser(userID)
	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete user"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user deleted"})
}

func (h *Handler) UpdateUserPassword(c *gin.Context) {
	var req UpdateUserPasswordRequest
	userID, ok := authenticatedUserID(c)
	if !ok {
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	err := h.service.UpdateUserPassword(userID, req.Password)

	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing required fields"})
		case errors.Is(err, ErrInvalidPassword):
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid password"})
		case errors.Is(err, ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update user"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user updated"})

}

func (h *Handler) UpdateUser(c *gin.Context) {
	var req UpdateUserRequest
	userID, ok := authenticatedUserID(c)
	if !ok {
		return
	}

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	err = h.service.UpdateUser(User{
		ID:       userID,
		Name:     req.Name,
		LastName: req.LastName,
		Email:    req.Email,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing required fields"})
		case errors.Is(err, ErrInvalidPassword):
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid password"})
		case errors.Is(err, ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update user"})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "user updated"})
}

func authenticatedUserID(c *gin.Context) (int, bool) {
	userIDValue, exists := c.Get(auth.UserIDContextKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user unauthorized"})
		return 0, false
	}

	userID, ok := userIDValue.(int)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user ID in token"})
		return 0, false
	}

	return userID, true
}
